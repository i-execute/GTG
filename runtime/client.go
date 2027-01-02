package runtime

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/i-execute/GTG/botapi"
)

var ErrClient = errors.New("gtg runtime: client rejected")
var ErrTransport = errors.New("gtg runtime: unsupported transport")
var ErrWebhook = errors.New("gtg runtime: webhook rejected")

type ClientOption func(*clientConfig) error

type clientConfig struct {
	transport       Transport
	bot             *botapi.Client
	mtproto         MTProtoTransport
	router          *Router
	offset          int64
	offsetStore     OffsetStore
	pollTimeout     time.Duration
	allowedUpdates  []string
	listener        net.Listener
	webhookSecret   string
	webhookLimit    int64
	shutdownTimeout time.Duration
}

type Client struct {
	mu           sync.Mutex
	config       clientConfig
	running      bool
	pollOffsetAt time.Time
}

type InlineResult struct {
	ID          string
	Title       string
	Text        string
	Description string
	URL         string
}

func WithTransport(value Transport) ClientOption {
	return func(config *clientConfig) error {
		if value != TransportBotAPI && value != TransportMTProto {
			return ErrClient
		}
		config.transport = value
		return nil
	}
}

func WithBotAPI(value *botapi.Client) ClientOption {
	return func(config *clientConfig) error {
		if value == nil {
			return ErrClient
		}
		config.bot = value
		return nil
	}
}

func WithMTProto(value MTProtoTransport) ClientOption {
	return func(config *clientConfig) error {
		if value == nil {
			return ErrClient
		}
		config.mtproto = value
		return nil
	}
}

func WithRouter(value *Router) ClientOption {
	return func(config *clientConfig) error {
		if value == nil {
			return ErrClient
		}
		config.router = value
		return nil
	}
}

func WithPolling(offset int64, timeout time.Duration, allowedUpdates ...string) ClientOption {
	return func(config *clientConfig) error {
		if timeout < time.Second || timeout > 60*time.Second {
			return ErrClient
		}
		for _, value := range allowedUpdates {
			if value == "" {
				return ErrClient
			}
		}
		config.offset = offset
		config.pollTimeout = timeout
		config.allowedUpdates = slices.Clone(allowedUpdates)
		return nil
	}
}

func WithWebhook(listener net.Listener, secret string, limit int64) ClientOption {
	return func(config *clientConfig) error {
		if listener == nil || (secret != "" && !botapi.ValidWebhookSecret(secret)) || limit < 1024 || limit > 32<<20 {
			return ErrClient
		}
		config.listener = listener
		config.webhookSecret = secret
		config.webhookLimit = limit
		return nil
	}
}

func WithShutdownTimeout(value time.Duration) ClientOption {
	return func(config *clientConfig) error {
		if value <= 0 || value > time.Minute {
			return ErrClient
		}
		config.shutdownTimeout = value
		return nil
	}
}

func NewClient(options ...ClientOption) (*Client, error) {
	config := clientConfig{pollTimeout: 30 * time.Second, webhookLimit: 1 << 20, shutdownTimeout: 5 * time.Second}
	for _, option := range options {
		if option == nil {
			return nil, ErrClient
		}
		if err := option(&config); err != nil {
			return nil, err
		}
	}
	if config.transport == 0 || config.router == nil {
		return nil, ErrClient
	}
	if config.transport == TransportBotAPI && config.bot == nil {
		return nil, ErrClient
	}
	if config.offsetStore != nil && (config.transport != TransportBotAPI || config.listener != nil) {
		return nil, ErrClient
	}
	if config.transport == TransportMTProto && config.mtproto == nil {
		return nil, ErrClient
	}
	return &Client{config: config}, nil
}

func (x *Client) begin() error {
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.running {
		return ErrClient
	}
	x.running = true
	return nil
}

func (x *Client) end() {
	x.mu.Lock()
	x.running = false
	x.mu.Unlock()
}

func (x *Client) Router() *Router {
	if x == nil {
		return nil
	}
	return x.config.router
}

func (x *Client) Transport() Transport {
	if x == nil {
		return 0
	}
	return x.config.transport
}

func (x *Client) Offset() int64 {
	if x == nil {
		return 0
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.config.offset
}

func (x *Client) Run(ctx context.Context) error {
	if x == nil || ctx == nil {
		return ErrClient
	}
	if err := x.begin(); err != nil {
		return err
	}
	defer x.end()
	switch x.config.transport {
	case TransportBotAPI:
		if x.config.listener != nil {
			return x.runWebhook(ctx, x.config.listener)
		}
		return x.runPolling(ctx)
	case TransportMTProto:
		return x.config.mtproto.Run(ctx, x.config.router.Dispatch)
	default:
		return ErrTransport
	}
}

func (x *Client) RunWebhook(ctx context.Context, listener net.Listener) error {
	if x == nil || ctx == nil || listener == nil {
		return ErrClient
	}
	if err := x.begin(); err != nil {
		return err
	}
	defer x.end()
	if x.config.transport != TransportBotAPI {
		return ErrTransport
	}
	return x.runWebhook(ctx, listener)
}

func (x *Client) WebhookHandler() (http.Handler, error) {
	if x == nil || x.config.transport != TransportBotAPI || x.config.bot == nil || x.config.router == nil {
		return nil, ErrClient
	}
	secret := []byte(x.config.webhookSecret)
	limit := x.config.webhookLimit
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost {
			writer.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		provided := []byte(request.Header.Get("X-Telegram-Bot-Api-Secret-Token"))
		if len(secret) != 0 && (len(provided) != len(secret) || subtle.ConstantTimeCompare(provided, secret) != 1) {
			writer.WriteHeader(http.StatusUnauthorized)
			return
		}
		body, err := io.ReadAll(io.LimitReader(request.Body, limit+1))
		if err != nil || int64(len(body)) > limit {
			clear(body)
			writer.WriteHeader(http.StatusRequestEntityTooLarge)
			return
		}
		defer clear(body)
		update, err := DecodeBotUpdate(body)
		if err != nil {
			writer.WriteHeader(http.StatusBadRequest)
			return
		}
		defer update.Release()
		if err := x.config.router.Dispatch(request.Context(), update); err != nil {
			writer.WriteHeader(http.StatusInternalServerError)
			return
		}
		writer.WriteHeader(http.StatusNoContent)
	}), nil
}

func (x *Client) Command(group, priority int, name string, handler Handler, filters ...Filter) (uint64, error) {
	if x == nil || x.config.router == nil {
		return 0, ErrClient
	}
	filters = append([]Filter{Type(KindMessage), Command(name)}, filters...)
	return x.config.router.Handle(group, priority, handler, filters...)
}

func (x *Client) OnCallback(group, priority int, handler Handler, filters ...Filter) (uint64, error) {
	if x == nil || x.config.router == nil {
		return 0, ErrClient
	}
	filters = append([]Filter{Type(KindCallbackQuery)}, filters...)
	return x.config.router.Handle(group, priority, handler, filters...)
}

func (x *Client) OnInlineQuery(group, priority int, handler Handler, filters ...Filter) (uint64, error) {
	if x == nil || x.config.router == nil {
		return 0, ErrClient
	}
	filters = append([]Filter{Type(KindInlineQuery)}, filters...)
	return x.config.router.Handle(group, priority, handler, filters...)
}

func (x *Client) Send(ctx context.Context, chatID int64, text FormattedText) (botapi.Result, error) {
	return x.sendText(ctx, ReplyTarget{ChatID: chatID}, text)
}

func (x *Client) sendText(ctx context.Context, target ReplyTarget, text FormattedText) (botapi.Result, error) {
	chatID := target.ChatID
	if x == nil || ctx == nil || chatID == 0 || text.Text == "" {
		return botapi.Result{}, ErrClient
	}
	if !utf8.ValidString(text.Text) {
		return botapi.Result{}, ErrFormat
	}
	switch x.config.transport {
	case TransportBotAPI:
		if x.config.bot == nil {
			return botapi.Result{}, ErrClient
		}
		params := botapi.Params{"chat_id": chatID, "text": text.Text}
		target.applyBot(params)
		if len(text.Entities) != 0 {
			items, err := text.entityParams()
			if err != nil {
				return botapi.Result{}, err
			}
			params["entities"] = items
		}
		return x.config.bot.Call(ctx, "sendMessage", params)
	case TransportMTProto:
		if x.config.mtproto == nil {
			return botapi.Result{}, ErrClient
		}
		if target.MessageID > 0 {
			r, ok := x.config.mtproto.(interface {
				ReplyToMessage(context.Context, ReplyTarget, FormattedText) error
			})
			if !ok {
				return botapi.Result{}, ErrTransport
			}
			return botapi.Result{}, r.ReplyToMessage(ctx, target, text)
		}
		if target.TopicID > 0 {
			r, ok := x.config.mtproto.(interface {
				SendToTopic(context.Context, int64, int64, FormattedText) error
			})
			if !ok {
				return botapi.Result{}, ErrTransport
			}
			return botapi.Result{}, r.SendToTopic(ctx, chatID, target.TopicID, text)
		}
		return botapi.Result{}, x.config.mtproto.Send(ctx, chatID, text)
	default:
		return botapi.Result{}, ErrTransport
	}
}

func botBool(ok bool, err error) (botapi.Result, error) {
	if err != nil {
		return botapi.Result{}, err
	}
	if ok {
		return botapi.Result{Raw: json.RawMessage("true")}, nil
	}
	return botapi.Result{Raw: json.RawMessage("false")}, nil
}

func validCallbackText(text string) bool {
	return utf8.ValidString(text) && utf8.RuneCountInString(text) <= 200
}

func validInlineAnswer(values []InlineResult, cache time.Duration) bool {
	if len(values) > 50 || cache < 0 || cache > 24*time.Hour {
		return false
	}
	var seen map[string]struct{}
	if len(values) > 1 {
		seen = make(map[string]struct{}, len(values))
	}
	for _, r := range values {
		if r.ID == "" || len(r.ID) > 64 || r.Title == "" || r.Text == "" ||
			!utf8.ValidString(r.ID) || !utf8.ValidString(r.Title) || !utf8.ValidString(r.Text) ||
			!utf8.ValidString(r.Description) || !utf8.ValidString(r.URL) {
			return false
		}
		if seen != nil {
			if _, duplicate := seen[r.ID]; duplicate {
				return false
			}
			seen[r.ID] = struct{}{}
		}
	}
	return true
}

// Bot API query IDs are opaque: preserve valid strings, never send a lossy
// substitution for malformed UTF-8 or for an unpaired JSON UTF-16 surrogate.
func answerQueryID(raw Bytes) (string, bool) {
	if len(raw) == 0 || !utf8.Valid(raw) {
		return "", false
	}
	s := raw.String()
	if s == "" {
		return "", false
	}
	if !strings.ContainsRune(s, utf8.RuneError) {
		return s, true
	}
	for i := 0; i+1 < len(raw); i++ {
		if raw[i] != '\\' {
			continue
		}
		i++
		if raw[i] != 'u' {
			continue
		}
		if len(raw)-i < 5 {
			return "", false
		}
		word, err := strconv.ParseUint(string(raw[i+1:i+5]), 16, 16)
		if err != nil {
			return "", false
		}
		i += 4
		if word < 0xd800 || word > 0xdfff {
			continue
		}
		if word >= 0xdc00 || i+6 >= len(raw) || raw[i+1] != '\\' || raw[i+2] != 'u' {
			return "", false
		}
		lo, err := strconv.ParseUint(string(raw[i+3:i+7]), 16, 16)
		if err != nil || lo < 0xdc00 || lo > 0xdfff {
			return "", false
		}
		i += 6
	}
	return s, true
}

func (x *Client) AnswerCallback(ctx context.Context, identifier Bytes, text string, alert bool) (botapi.Result, error) {
	if x == nil || ctx == nil || len(identifier) == 0 || !validCallbackText(text) {
		return botapi.Result{}, ErrClient
	}
	if x.config.transport == TransportMTProto {
		responder, ok := x.config.mtproto.(interface {
			AnswerCallback(context.Context, Bytes, string, bool) (bool, error)
		})
		if !ok {
			return botapi.Result{}, ErrTransport
		}
		return botBool(responder.AnswerCallback(ctx, identifier, text, alert))
	}
	if x.config.transport != TransportBotAPI {
		return botapi.Result{}, ErrTransport
	}
	if x.config.bot == nil {
		return botapi.Result{}, ErrClient
	}
	id, ok := answerQueryID(identifier)
	if !ok {
		return botapi.Result{}, ErrClient
	}
	params := botapi.Params{"callback_query_id": id}
	if text != "" {
		params["text"] = text
	}
	if alert {
		params["show_alert"] = true
	}
	return x.config.bot.Call(ctx, "answerCallbackQuery", params)
}

func (x *Client) AnswerInline(ctx context.Context, identifier Bytes, results []InlineResult, cache time.Duration) (botapi.Result, error) {
	return x.answerInline(ctx, identifier, results, InlinePageOptions{CacheTime: cache, Scope: InlineCacheShared}, false)
}

func (x *Client) answerInline(ctx context.Context, identifier Bytes, results []InlineResult, options InlinePageOptions, paged bool) (botapi.Result, error) {
	if x == nil || ctx == nil || len(identifier) == 0 || !options.valid(results) {
		return botapi.Result{}, ErrClient
	}
	if x.config.transport == TransportMTProto {
		if paged {
			responder, ok := x.config.mtproto.(interface {
				AnswerInlinePage(context.Context, Bytes, []InlineResult, InlinePageOptions) (bool, error)
			})
			if !ok {
				return botapi.Result{}, ErrTransport
			}
			return botBool(responder.AnswerInlinePage(ctx, identifier, results, options))
		}
		responder, ok := x.config.mtproto.(interface {
			AnswerInline(context.Context, Bytes, []InlineResult, time.Duration) (bool, error)
		})
		if !ok {
			return botapi.Result{}, ErrTransport
		}
		return botBool(responder.AnswerInline(ctx, identifier, results, options.CacheTime))
	}
	if x.config.transport != TransportBotAPI {
		return botapi.Result{}, ErrTransport
	}
	if x.config.bot == nil {
		return botapi.Result{}, ErrClient
	}
	id, ok := answerQueryID(identifier)
	if !ok {
		return botapi.Result{}, ErrClient
	}
	values := make([]any, 0, len(results))
	for _, result := range results {
		value := map[string]any{"type": "article", "id": result.ID, "title": result.Title, "input_message_content": map[string]any{"message_text": result.Text}}
		if result.Description != "" {
			value["description"] = result.Description
		}
		if result.URL != "" {
			value["url"] = result.URL
		}
		values = append(values, value)
	}
	params := botapi.Params{"inline_query_id": id, "results": values, "cache_time": int64(options.CacheTime / time.Second)}
	if options.Scope == InlineCachePersonal {
		params["is_personal"] = true
	}
	if options.NextOffset != "" {
		params["next_offset"] = options.NextOffset
	}
	return x.config.bot.Call(ctx, "answerInlineQuery", params)
}

func (x *Client) runPolling(ctx context.Context) error {
	return x.runPollingWithClock(ctx, time.Now)
}

const obsoletePollingOffset = 48 * time.Hour

func (x *Client) runPollingWithClock(ctx context.Context, now func() time.Time) error {
	started := now()
	x.mu.Lock()
	if x.pollOffsetAt.IsZero() || x.pollOffsetAt.After(started) {
		x.pollOffsetAt = started
	}
	x.mu.Unlock()
	if store := x.config.offsetStore; store != nil {
		var saved int64
		var savedAt time.Time
		var exists bool
		var err error
		if timed, ok := store.(TimedOffsetStore); ok {
			saved, savedAt, exists, err = timed.LoadOffsetWithTime(ctx)
		} else {
			saved, exists, err = store.LoadOffset(ctx)
		}
		if err != nil {
			return err
		}
		if exists {
			if saved < 0 {
				return ErrClient
			}
			x.mu.Lock()
			if !savedAt.IsZero() && !savedAt.After(started) {
				x.pollOffsetAt = savedAt
			} else if x.config.offset != saved {
				x.pollOffsetAt = started
			}
			x.config.offset = saved
			x.mu.Unlock()
		}
	}
	var updates []Update
	for {
		if cap(updates) > 1024 {
			updates = nil // Release unusually large batches before the next long poll.
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		x.mu.Lock()
		offset := x.config.offset
		savedAt := x.pollOffsetAt
		timeout := x.config.pollTimeout
		allowed := x.config.allowedUpdates
		x.mu.Unlock()
		if offset > 0 && now().Sub(savedAt) >= obsoletePollingOffset {
			if store := x.config.offsetStore; store != nil {
				if err := store.SaveOffset(ctx, 0); err != nil {
					return err
				}
			}
			x.mu.Lock()
			x.config.offset = 0
			x.pollOffsetAt = now()
			x.mu.Unlock()
			offset = 0
		}
		params := botapi.Params{"timeout": int64(timeout / time.Second)}
		if offset != 0 {
			params["offset"] = offset
		}
		if allowed != nil {
			params["allowed_updates"] = allowed
		}
		result, err := x.config.bot.Call(ctx, "getUpdates", params)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return err
		}
		updates, err = decodeBotUpdates(updates[:0], result.Raw)
		if err != nil {
			return err
		}
		if offset < 0 {
			if store := x.config.offsetStore; store != nil {
				if err := store.SaveOffset(ctx, 0); err != nil {
					return err
				}
			}
			x.mu.Lock()
			x.config.offset = 0
			x.mu.Unlock()
			offset = 0
		}
		for index := range updates {
			update := updates[index]
			updates[index].Release()
			identifier := update.ID
			if identifier < offset {
				continue
			}
			if identifier == 1<<63-1 {
				return ErrUpdate
			}
			err := x.config.router.Dispatch(ctx, update)
			if err != nil {
				return err
			}
			offset = identifier + 1
			if store := x.config.offsetStore; store != nil {
				if err := store.SaveOffset(ctx, offset); err != nil {
					return err
				}
			}
			x.mu.Lock()
			if offset > x.config.offset {
				x.config.offset = offset
				x.pollOffsetAt = now()
			}
			x.mu.Unlock()
		}
	}
}

func (x *Client) runWebhook(ctx context.Context, listener net.Listener) error {
	handler, err := x.WebhookHandler()
	if err != nil {
		return err
	}
	server := &http.Server{Handler: handler, BaseContext: func(net.Listener) context.Context { return ctx }}
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	select {
	case err := <-done:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), x.config.shutdownTimeout)
		err := server.Shutdown(shutdown)
		cancel()
		if err != nil {
			_ = server.Close()
		}
		<-done
		if err != nil {
			return err
		}
		return ctx.Err()
	}
}

func decodeBotUpdates(dst []Update, data []byte) ([]Update, error) {
	if !json.Valid(data) {
		return nil, ErrUpdate
	}
	index := skipSpace(data, 0)
	if data[index] != '[' {
		return nil, ErrUpdate
	}
	for index = skipSpace(data, index+1); data[index] != ']'; {
		end, ok := scanValue(data, index)
		if !ok {
			return nil, ErrUpdate
		}
		update, err := decodeValidBotUpdate(data[index:end:end])
		if err != nil {
			return nil, err
		}
		dst = append(dst, update)
		index = skipSpace(data, end)
		if data[index] == ',' {
			index = skipSpace(data, index+1)
		}
	}
	return dst, nil
}

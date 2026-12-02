package runtime

import (
	"context"
	"crypto/subtle"
	"errors"
	"io"
	"net"
	"net/http"
	"sync"
	"time"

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
	pollTimeout     time.Duration
	allowedUpdates  []string
	listener        net.Listener
	webhookSecret   string
	webhookLimit    int64
	shutdownTimeout time.Duration
}

type Client struct {
	mu      sync.Mutex
	config  clientConfig
	running bool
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
		if offset < 0 || timeout < time.Second || timeout > 60*time.Second {
			return ErrClient
		}
		for _, value := range allowedUpdates {
			if value == "" {
				return ErrClient
			}
		}
		config.offset = offset
		config.pollTimeout = timeout
		config.allowedUpdates = append([]string(nil), allowedUpdates...)
		return nil
	}
}

func WithWebhook(listener net.Listener, secret string, limit int64) ClientOption {
	return func(config *clientConfig) error {
		if listener == nil || len(secret) > 256 || limit < 1024 || limit > 32<<20 {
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
	if x == nil || ctx == nil || chatID == 0 || text.Text == "" {
		return botapi.Result{}, ErrClient
	}
	switch x.config.transport {
	case TransportBotAPI:
		if x.config.bot == nil {
			return botapi.Result{}, ErrClient
		}
		params := botapi.Params{"chat_id": chatID, "text": text.Text}
		if len(text.Entities) != 0 {
			params["entities"] = text.entityParams()
		}
		return x.config.bot.Call(ctx, "sendMessage", params)
	case TransportMTProto:
		if x.config.mtproto == nil {
			return botapi.Result{}, ErrClient
		}
		return botapi.Result{}, x.config.mtproto.Send(ctx, chatID, text)
	default:
		return botapi.Result{}, ErrTransport
	}
}

func (x *Client) AnswerCallback(ctx context.Context, identifier Bytes, text string, alert bool) (botapi.Result, error) {
	if x == nil || ctx == nil || len(identifier) == 0 || len(text) > 200 {
		return botapi.Result{}, ErrClient
	}
	if x.config.transport != TransportBotAPI {
		return botapi.Result{}, ErrTransport
	}
	if x.config.bot == nil {
		return botapi.Result{}, ErrClient
	}
	params := botapi.Params{"callback_query_id": identifier.String()}
	if text != "" {
		params["text"] = text
	}
	if alert {
		params["show_alert"] = true
	}
	return x.config.bot.Call(ctx, "answerCallbackQuery", params)
}

func (x *Client) AnswerInline(ctx context.Context, identifier Bytes, results []InlineResult, cache time.Duration) (botapi.Result, error) {
	if x == nil || ctx == nil || len(identifier) == 0 || len(results) == 0 || len(results) > 50 || cache < 0 || cache > 24*time.Hour {
		return botapi.Result{}, ErrClient
	}
	if x.config.transport != TransportBotAPI {
		return botapi.Result{}, ErrTransport
	}
	if x.config.bot == nil {
		return botapi.Result{}, ErrClient
	}
	values := make([]any, 0, len(results))
	for _, result := range results {
		if result.ID == "" || result.Title == "" || result.Text == "" {
			return botapi.Result{}, ErrClient
		}
		value := map[string]any{"type": "article", "id": result.ID, "title": result.Title, "input_message_content": map[string]any{"message_text": result.Text}}
		if result.Description != "" {
			value["description"] = result.Description
		}
		if result.URL != "" {
			value["url"] = result.URL
		}
		values = append(values, value)
	}
	params := botapi.Params{"inline_query_id": identifier.String(), "results": values}
	if cache != 0 {
		params["cache_time"] = int64(cache / time.Second)
	}
	return x.config.bot.Call(ctx, "answerInlineQuery", params)
}

func (x *Client) runPolling(ctx context.Context) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		x.mu.Lock()
		offset := x.config.offset
		timeout := x.config.pollTimeout
		allowed := append([]string(nil), x.config.allowedUpdates...)
		x.mu.Unlock()
		params := botapi.Params{"timeout": int64(timeout / time.Second)}
		if offset != 0 {
			params["offset"] = offset
		}
		if len(allowed) != 0 {
			params["allowed_updates"] = allowed
		}
		result, err := x.config.bot.Call(ctx, "getUpdates", params)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return err
		}
		updates, err := decodeBotUpdates(result.Raw)
		if err != nil {
			return err
		}
		for index := range updates {
			update := updates[index]
			identifier := update.ID
			if identifier < offset {
				update.Release()
				continue
			}
			err := x.config.router.Dispatch(ctx, update)
			update.Release()
			if err != nil {
				return err
			}
			if identifier == 1<<63-1 {
				return ErrUpdate
			}
			offset = identifier + 1
			x.mu.Lock()
			if offset > x.config.offset {
				x.config.offset = offset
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
	server := &http.Server{Handler: handler}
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

func decodeBotUpdates(data []byte) ([]Update, error) {
	values, ok := arrayValues(data)
	if !ok {
		return nil, ErrUpdate
	}
	updates := make([]Update, 0, len(values))
	for _, value := range values {
		update, err := DecodeBotUpdate(value)
		if err != nil {
			for index := range updates {
				updates[index].Release()
			}
			return nil, err
		}
		updates = append(updates, update)
	}
	return updates, nil
}

func arrayValues(data []byte) ([][]byte, bool) {
	index := skipSpace(data, 0)
	if index >= len(data) || data[index] != '[' {
		return nil, false
	}
	index++
	var result [][]byte
	for {
		index = skipSpace(data, index)
		if index >= len(data) {
			return nil, false
		}
		if data[index] == ']' {
			return result, true
		}
		start := index
		end, ok := scanValue(data, index)
		if !ok {
			return nil, false
		}
		result = append(result, data[start:end])
		index = skipSpace(data, end)
		if index >= len(data) {
			return nil, false
		}
		if data[index] == ']' {
			return result, true
		}
		if data[index] != ',' {
			return nil, false
		}
		index++
	}
}

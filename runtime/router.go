package runtime

import (
	"bytes"
	"context"
	"errors"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"
)

var ErrRouter = errors.New("gtg runtime: router rejected")
var ErrClosed = errors.New("gtg runtime: router closed")
var ErrPanic = errors.New("gtg runtime: handler panic")

type Kind uint32

const (
	KindMessage Kind = 1 << iota
	KindEditedMessage
	KindChannelPost
	KindEditedChannelPost
	KindCallbackQuery
	KindInlineQuery
	KindChosenInlineResult
	KindChatMember
	KindMyChatMember
	KindDeleted
	KindReactions
)

type Handler func(context.Context, Update) error
type Filter func(Update) bool
type Middleware func(Handler) Handler

type LogRecord struct {
	Kind     Kind
	UpdateID int64
	Duration time.Duration
	Error    error
}

type PanicRecord struct {
	Kind     Kind
	UpdateID int64
	Value    any
}

type route struct {
	id       uint64
	group    int
	priority int
	order    uint64
	filters  []Filter
	handler  Handler
	dispatch Handler
}

type Router struct {
	mu          sync.RWMutex
	routes      []route
	middlewares []Middleware
	closed      bool
	next        atomic.Uint64
}

type Limiter struct {
	tokens chan struct{}
}

func NewRouter() *Router {
	return &Router{}
}

func NewLimiter(limit int) (*Limiter, error) {
	if limit < 1 {
		return nil, ErrRouter
	}
	return &Limiter{tokens: make(chan struct{}, limit)}, nil
}

func prepareRoute(handler Handler, stack []Middleware) Handler {
	if len(stack) == 0 {
		return handler
	}
	once := sync.OnceValue(func() Handler {
		wrapped := handler
		for i := len(stack) - 1; i >= 0; i-- {
			wrapped = stack[i](wrapped)
			if wrapped == nil {
				return nil
			}
		}
		return wrapped
	})
	return func(ctx context.Context, u Update) error {
		h := once()
		if h == nil {
			return ErrRouter
		}
		return h(ctx, u)
	}
}

func (x *Router) Use(middleware Middleware) error {
	if x == nil || middleware == nil {
		return ErrRouter
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.closed {
		return ErrClosed
	}
	x.middlewares = append(x.middlewares[:len(x.middlewares):len(x.middlewares)], middleware)
	if len(x.routes) > 0 {
		routes := append([]route(nil), x.routes...)
		for i := range routes {
			routes[i].dispatch = prepareRoute(routes[i].handler, x.middlewares)
		}
		x.routes = routes
	}
	return nil
}

func (x *Router) Handle(group, priority int, handler Handler, filters ...Filter) (uint64, error) {
	if x == nil || handler == nil {
		return 0, ErrRouter
	}
	for _, filter := range filters {
		if filter == nil {
			return 0, ErrRouter
		}
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.closed {
		return 0, ErrClosed
	}
	identifier := x.next.Add(1)
	// Dispatch keeps the old slice after unlocking. Publish a new array before sorting.
	x.routes = append(x.routes[:len(x.routes):len(x.routes)], route{id: identifier, group: group, priority: priority, order: identifier, filters: append([]Filter(nil), filters...), handler: handler, dispatch: prepareRoute(handler, x.middlewares)})
	sort.SliceStable(x.routes, func(i, j int) bool {
		if x.routes[i].group != x.routes[j].group {
			return x.routes[i].group < x.routes[j].group
		}
		if x.routes[i].priority != x.routes[j].priority {
			return x.routes[i].priority > x.routes[j].priority
		}
		return x.routes[i].order < x.routes[j].order
	})
	return identifier, nil
}

func (x *Router) Remove(identifier uint64) bool {
	if x == nil || identifier == 0 {
		return false
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	for index := range x.routes {
		if x.routes[index].id != identifier {
			continue
		}
		routes := make([]route, len(x.routes)-1)
		copy(routes, x.routes[:index])
		copy(routes[index:], x.routes[index+1:])
		x.routes = routes
		return true
	}
	return false
}

func (x *Router) Close() {
	if x == nil {
		return
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	x.closed = true
	x.routes = nil
	x.middlewares = nil
}

func (x *Router) Dispatch(ctx context.Context, update Update) error {
	if x == nil || ctx == nil {
		return ErrRouter
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	x.mu.RLock()
	if x.closed {
		x.mu.RUnlock()
		return ErrClosed
	}
	routes := x.routes
	x.mu.RUnlock()
	for i := range routes {
		if err := ctx.Err(); err != nil {
			return err
		}
		r := &routes[i]
		if !matches(r.filters, update) {
			continue
		}
		if err := r.dispatch(ctx, update); err != nil {
			return err
		}
	}
	return nil
}

func Type(kinds ...Kind) Filter {
	var accepted Kind
	for _, kind := range kinds {
		accepted |= kind
	}
	return func(update Update) bool {
		return accepted != 0 && update.Kind()&accepted != 0
	}
}

func Text(value string) Filter {
	return func(update Update) bool {
		message := update.PrimaryMessage()
		return message != nil && message.Text.Equal(value)
	}
}

func Command(value string) Filter {
	value = strings.TrimSpace(strings.TrimPrefix(value, "/"))
	if value == "" || strings.ContainsRune(value, '@') || strings.IndexFunc(value, unicode.IsSpace) >= 0 {
		return func(Update) bool { return false }
	}
	prefix := []byte("/" + value)
	plain := !strings.ContainsAny(value, `"\`)
	return func(update Update) bool {
		message := update.PrimaryMessage()
		if message == nil || len(message.Text) == 0 {
			return false
		}
		raw := message.Text
		if plain && bytes.HasPrefix(raw, prefix) {
			rest := raw[len(prefix):]
			if len(rest) == 0 || rest[0] == '@' {
				return true
			}
			if rest[0] != '\\' {
				r, _ := utf8.DecodeRune(rest)
				return unicode.IsSpace(r)
			}
		} else if plain && ((raw[0] != '/' && raw[0] != '\\') || bytes.IndexByte(raw[:min(len(raw), len(prefix))], '\\') < 0) {
			return false
		}
		text := raw.String()
		if !strings.HasPrefix(text, string(prefix)) {
			return false
		}
		remaining := text[len(prefix):]
		if len(remaining) == 0 || remaining[0] == '@' {
			return true
		}
		r, _ := utf8.DecodeRuneInString(remaining)
		return unicode.IsSpace(r)
	}
}

func Regex(expression *regexp.Regexp) Filter {
	return func(update Update) bool {
		message := update.PrimaryMessage()
		return expression != nil && message != nil && expression.MatchString(message.Text.String())
	}
}

func ChatID(identifiers ...int64) Filter {
	accepted := make(map[int64]struct{}, len(identifiers))
	for _, identifier := range identifiers {
		accepted[identifier] = struct{}{}
	}
	return func(update Update) bool {
		var id int64
		switch {
		case update.PrimaryMessage() != nil:
			id = update.PrimaryMessage().Chat.ID
		case update.ChatMember != nil:
			id = update.ChatMember.Chat.ID
		case update.MyChatMember != nil:
			id = update.MyChatMember.Chat.ID
		case update.Reactions != nil:
			id = update.Reactions.Chat.ID
		case len(update.DeletedMessages) > 0:
			id = update.DeletedChatID
		}
		_, ok := accepted[id]
		return id != 0 && ok
	}
}

func UserID(identifiers ...int64) Filter {
	accepted := make(map[int64]struct{}, len(identifiers))
	for _, identifier := range identifiers {
		accepted[identifier] = struct{}{}
	}
	return func(update Update) bool {
		identifier := update.UserID()
		_, ok := accepted[identifier]
		return identifier != 0 && ok
	}
}

func All(filters ...Filter) Filter {
	return func(update Update) bool {
		return matches(filters, update)
	}
}

func Any(filters ...Filter) Filter {
	return func(update Update) bool {
		for _, filter := range filters {
			if filter != nil && filter(update) {
				return true
			}
		}
		return false
	}
}

func Logging(sink func(LogRecord)) Middleware {
	return func(next Handler) Handler {
		return func(ctx context.Context, update Update) error {
			started := time.Now()
			err := next(ctx, update)
			if sink != nil {
				sink(LogRecord{Kind: update.Kind(), UpdateID: update.ID, Duration: time.Since(started), Error: err})
			}
			return err
		}
	}
}

func Recover(sink func(PanicRecord)) Middleware {
	return func(next Handler) Handler {
		return func(ctx context.Context, update Update) (err error) {
			defer func() {
				if value := recover(); value != nil {
					if sink != nil {
						sink(PanicRecord{Kind: update.Kind(), UpdateID: update.ID, Value: value})
					}
					err = ErrPanic
				}
			}()
			return next(ctx, update)
		}
	}
}

func Timeout(limit time.Duration) Middleware {
	return func(next Handler) Handler {
		return func(ctx context.Context, update Update) error {
			if limit <= 0 {
				return next(ctx, update)
			}
			bounded, cancel := context.WithTimeout(ctx, limit)
			defer cancel()
			return next(bounded, update)
		}
	}
}

func Limit(limiter *Limiter) Middleware {
	return func(next Handler) Handler {
		return func(ctx context.Context, update Update) error {
			if limiter == nil {
				return ErrRouter
			}
			select {
			case limiter.tokens <- struct{}{}:
				defer func() { <-limiter.tokens }()
			case <-ctx.Done():
				return ctx.Err()
			}
			return next(ctx, update)
		}
	}
}

func (x Update) Kind() Kind {
	var result Kind
	if x.Message != nil {
		result |= KindMessage
	}
	if x.EditedMessage != nil {
		result |= KindEditedMessage
	}
	if x.ChannelPost != nil {
		result |= KindChannelPost
	}
	if x.EditedChannelPost != nil {
		result |= KindEditedChannelPost
	}
	if x.CallbackQuery != nil {
		result |= KindCallbackQuery
	}
	if x.InlineQuery != nil {
		result |= KindInlineQuery
	}
	if x.ChosenInlineResult != nil {
		result |= KindChosenInlineResult
	}
	if x.ChatMember != nil {
		result |= KindChatMember
	}
	if x.MyChatMember != nil {
		result |= KindMyChatMember
	}
	if len(x.DeletedMessages) > 0 {
		result |= KindDeleted
	}
	if x.Reactions != nil {
		result |= KindReactions
	}
	return result
}

func (x Update) UserID() int64 {
	if x.CallbackQuery != nil {
		return x.CallbackQuery.From.ID
	}
	if message := x.PrimaryMessage(); message != nil {
		if message.SenderChat != nil {
			return 0
		}
		if message.From != nil {
			return message.From.ID
		}
	}
	if x.InlineQuery != nil {
		return x.InlineQuery.From.ID
	}
	if x.ChosenInlineResult != nil {
		return x.ChosenInlineResult.From.ID
	}
	if x.ChatMember != nil {
		return x.ChatMember.From.ID
	}
	if x.MyChatMember != nil {
		return x.MyChatMember.From.ID
	}
	if x.Reactions != nil {
		return x.Reactions.ActorUserID
	}
	return 0
}

func matches(filters []Filter, update Update) bool {
	for _, filter := range filters {
		if filter == nil || !filter(update) {
			return false
		}
	}
	return true
}

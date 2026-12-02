package runtime

import (
	"context"
	"errors"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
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

func (x *Router) Use(middleware Middleware) error {
	if x == nil || middleware == nil {
		return ErrRouter
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.closed {
		return ErrClosed
	}
	x.middlewares = append(x.middlewares, middleware)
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
	x.routes = append(x.routes, route{id: identifier, group: group, priority: priority, order: identifier, filters: append([]Filter(nil), filters...), handler: handler})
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
		x.routes = append(x.routes[:index], x.routes[index+1:]...)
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
	routes := append([]route(nil), x.routes...)
	middlewares := append([]Middleware(nil), x.middlewares...)
	x.mu.RUnlock()
	for _, route := range routes {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !matches(route.filters, update) {
			continue
		}
		handler := route.handler
		for index := len(middlewares) - 1; index >= 0; index-- {
			handler = middlewares[index](handler)
			if handler == nil {
				return ErrRouter
			}
		}
		if err := handler(ctx, update); err != nil {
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
	return func(update Update) bool {
		if value == "" {
			return false
		}
		message := update.PrimaryMessage()
		if message == nil {
			return false
		}
		text := message.Text.String()
		if !strings.HasPrefix(text, "/") {
			return false
		}
		part := strings.Fields(text)
		if len(part) == 0 {
			return false
		}
		name := strings.TrimPrefix(part[0], "/")
		if at := strings.IndexByte(name, '@'); at >= 0 {
			name = name[:at]
		}
		return name == value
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
		message := update.PrimaryMessage()
		if message == nil {
			return false
		}
		_, ok := accepted[message.Chat.ID]
		return ok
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
		return ok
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
	return result
}

func (x Update) UserID() int64 {
	if message := x.PrimaryMessage(); message != nil && message.From != nil {
		return message.From.ID
	}
	if x.CallbackQuery != nil {
		return x.CallbackQuery.From.ID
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

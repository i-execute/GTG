package runtime

import (
	"context"
	"errors"
	"regexp"
	"sync"
	"testing"
	"time"

	"go.uber.org/goleak"
)

func routerUpdate(t *testing.T) Update {
	t.Helper()
	update, err := DecodeBotUpdate([]byte(`{"update_id":1,"message":{"message_id":2,"date":3,"from":{"id":4,"is_bot":false,"first_name":"Ada"},"chat":{"id":5,"type":"private"},"text":"/start now"}}`))
	if err != nil {
		t.Fatal(err)
	}
	return update
}

func TestRouterFiltersGroupsAndPriority(t *testing.T) {
	router := NewRouter()
	update := routerUpdate(t)
	var mu sync.Mutex
	var order []string
	add := func(value string) Handler {
		return func(context.Context, Update) error {
			mu.Lock()
			order = append(order, value)
			mu.Unlock()
			return nil
		}
	}
	if _, err := router.Handle(0, 1, add("one"), Type(KindMessage), Command("start"), Regex(regexp.MustCompile(`now$`)), ChatID(5), UserID(4)); err != nil {
		t.Fatal(err)
	}
	if _, err := router.Handle(0, 2, add("two"), Text("/start now")); err != nil {
		t.Fatal(err)
	}
	removed, err := router.Handle(0, 3, add("removed"))
	if err != nil || !router.Remove(removed) {
		t.Fatal("remove failed")
	}
	if _, err := router.Handle(1, 99, add("three"), Any(Type(KindInlineQuery), Type(KindMessage))); err != nil {
		t.Fatal(err)
	}
	if err := router.Dispatch(context.Background(), update); err != nil {
		t.Fatal(err)
	}
	if got := len(order); got != 3 || order[0] != "two" || order[1] != "one" || order[2] != "three" {
		t.Fatalf("order = %#v", order)
	}
}

func TestRouterMiddlewareCancellationAndClose(t *testing.T) {
	router := NewRouter()
	update := routerUpdate(t)
	limiter, err := NewLimiter(1)
	if err != nil {
		t.Fatal(err)
	}
	var records []LogRecord
	var panics []PanicRecord
	if err := router.Use(Logging(func(value LogRecord) { records = append(records, value) })); err != nil {
		t.Fatal(err)
	}
	if err := router.Use(Recover(func(value PanicRecord) { panics = append(panics, value) })); err != nil {
		t.Fatal(err)
	}
	if err := router.Use(Timeout(time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := router.Use(Limit(limiter)); err != nil {
		t.Fatal(err)
	}
	if _, err := router.Handle(0, 0, func(context.Context, Update) error { panic("fail") }); err != nil {
		t.Fatal(err)
	}
	if err := router.Dispatch(context.Background(), update); !errors.Is(err, ErrPanic) {
		t.Fatalf("panic error = %v", err)
	}
	if len(records) != 1 || len(panics) != 1 || records[0].UpdateID != 1 {
		t.Fatalf("middleware output = %#v %#v", records, panics)
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if err := router.Dispatch(cancelled, update); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation = %v", err)
	}
	router.Close()
	if err := router.Dispatch(context.Background(), update); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed = %v", err)
	}
	if _, err := router.Handle(0, 0, func(context.Context, Update) error { return nil }); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed registration = %v", err)
	}
}

func TestRouterNoGoroutineLeak(t *testing.T) {
	defer goleak.VerifyNone(t)
	router := NewRouter()
	if _, err := router.Handle(0, 0, func(ctx context.Context, update Update) error {
		<-ctx.Done()
		return ctx.Err()
	}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	update := routerUpdate(t)
	done := make(chan error, 1)
	go func() { done <- router.Dispatch(ctx, update) }()
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("dispatch = %v", err)
	}
	router.Close()
}

package botapi

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestCatalogScheduledDefaultBurstIsOneLookup(t *testing.T) {
	var group catalogRefreshGroup
	var count atomic.Int32
	const callers = 64
	start := make(chan struct{})
	result := make(chan error, callers)
	var w sync.WaitGroup
	for range callers {
		w.Go(func() {
			<-start
			result <- group.run(context.Background(), nil, func(ctx context.Context, c *http.Client) error {
				count.Add(1)
				end, ok := ctx.Deadline()
				if !ok || time.Until(end) <= 0 || time.Until(end) > 45*time.Second || c != http.DefaultClient {
					return errors.New("unbounded/incorrect scheduled client")
				}
				return nil
			})
		})
	}
	close(start)
	w.Wait()
	close(result)
	for err := range result {
		if err != nil {
			t.Fatal(err)
		}
	}
	if count.Load() != 1 || len(group.active) != 0 {
		t.Fatalf("requests=%d active=%d", count.Load(), len(group.active))
	}
}
func TestCatalogScheduledCustomClientsNotSharedOrRetained(t *testing.T) {
	var group catalogRefreshGroup
	first, second := &http.Client{}, &http.Client{}
	entered := make(chan struct{})
	resume := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- group.run(context.Background(), first, func(context.Context, *http.Client) error { close(entered); <-resume; return nil })
	}()
	<-entered
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	var calls int
	err := group.run(ctx, second, func(context.Context, *http.Client) error { calls++; return nil })
	close(resume)
	firstErr := <-done
	if err != nil || firstErr != nil || calls != 1 || len(group.active) != 0 {
		t.Fatalf("%v/%v calls=%d active=%d", err, firstErr, calls, len(group.active))
	}
}
func TestCatalogScheduledCancellationDoesNotPoisonOtherClients(t *testing.T) {
	var group catalogRefreshGroup
	client := &http.Client{}
	leader, cancelLeader := context.WithCancel(context.Background())
	entered := make(chan struct{})
	leaderDone := make(chan error, 1)
	go func() {
		leaderDone <- group.run(leader, client, func(ctx context.Context, _ *http.Client) error { close(entered); <-ctx.Done(); return ctx.Err() })
	}()
	<-entered
	waiter, cancelWaiter := context.WithCancel(context.Background())
	cancelWaiter()
	if err := group.run(waiter, client, func(context.Context, *http.Client) error { return errors.New("canceled waiter started request") }); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	var loops atomic.Int32
	survivor := make(chan error, 1)
	go func() {
		survivor <- group.run(context.Background(), client, func(context.Context, *http.Client) error { loops.Add(1); return nil })
	}()
	cancelLeader()
	if err := <-leaderDone; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if err := <-survivor; err != nil || loops.Load() != 1 || len(group.active) != 0 {
		t.Fatalf("survivor=%v calls=%d", err, loops.Load())
	}
}
func TestCatalogScheduledFailuresAreNotCached(t *testing.T) {
	var group catalogRefreshGroup
	fail := errors.New("upstream unavailable")
	var calls int
	check := func(context.Context, *http.Client) error {
		calls++
		if calls == 1 {
			return fail
		}
		return ErrCatalogSuperseded
	}
	if err := group.run(context.Background(), nil, check); !errors.Is(err, fail) {
		t.Fatal(err)
	}
	if err := group.run(context.Background(), nil, check); err != nil {
		t.Fatal(err)
	}
	if err := group.run(context.Background(), nil, check); err != nil || calls != 2 {
		t.Fatalf("err=%v calls=%d", err, calls)
	}
}

func TestCatalogScheduledBurstReadsOneCompletePage(t *testing.T) {
	previous := catalog.Load()
	defer catalog.Store(previous)
	full := loadSourcePage(t)
	var requests atomic.Int32
	client := &http.Client{Transport: albumRoundTrip(func(r *http.Request) (*http.Response, error) {
		requests.Add(1)
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(full)), Header: make(http.Header), Request: r}, nil
	})}
	var group catalogRefreshGroup
	start := make(chan struct{})
	done := make(chan error, 16)
	for range 16 {
		go func() {
			<-start
			done <- group.run(context.Background(), nil, func(ctx context.Context, _ *http.Client) error { return RefreshCatalog(ctx, client) })
		}()
	}
	close(start)
	for range 16 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	_, present := Method("getGameHighScores")
	if requests.Load() != 1 || !present {
		t.Fatalf("HTTP requests=%d last method=%t", requests.Load(), present)
	}
}

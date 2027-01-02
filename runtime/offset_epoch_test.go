package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/i-execute/GTG/botapi"
)

func TestOldFileOffsetDoesNotSuppressANewTelegramEpoch(t *testing.T) {
	for _, tc := range []struct {
		name  string
		age   time.Duration
		first int64
		ids   string
		want  int64
	}{{"inactive", 8 * 24 * time.Hour, 0, "9", 9}, {"current", time.Hour, 1005, "1005", 1005}} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "poll.offset")
			store, e := NewFileOffsetStore(path)
			if e != nil {
				t.Fatal(e)
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			if e = store.SaveOffset(ctx, 1005); e != nil {
				t.Fatal(e)
			}
			ago := time.Now().Add(-tc.age)
			if e = os.Chtimes(path, ago, ago); e != nil {
				t.Fatal(e)
			}
			n, exists, e := store.LoadOffset(ctx)
			if e != nil || !exists || n != 1005 {
				t.Fatal("raw stored cursor changed", n, exists, e)
			}
			calls := 0
			var got []int64
			api, e := botapi.New("test", botapi.WithHTTPClient(&http.Client{Transport: captureBotRequest(func(req *http.Request) (*http.Response, error) {
				var q struct{ Offset int64 }
				if e := json.NewDecoder(req.Body).Decode(&q); e != nil {
					t.Fatal(e)
				}
				calls++
				if calls == 1 {
					if q.Offset != tc.first {
						t.Errorf("first request would acknowledge/drop wrong epoch: got %d, want %d", q.Offset, tc.first)
					}
					return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(fmt.Sprintf(`{"ok":true,"result":[{"update_id":%s}]}`, tc.ids))), Header: make(http.Header), Request: req}, nil
				}
				if q.Offset != tc.want+1 {
					t.Errorf("unexpected acknowledged new cursor %d", q.Offset)
				}
				cancel()
				return nil, context.Canceled
			})}))
			if e != nil {
				t.Fatal(e)
			}
			defer api.Close()
			router := NewRouter()
			router.Handle(0, 0, func(_ context.Context, u Update) error { got = append(got, u.ID); return nil })
			c, e := NewClient(WithTransport(TransportBotAPI), WithBotAPI(api), WithRouter(router), WithPolling(-1, time.Second), WithOffsetStore(store))
			if e != nil {
				t.Fatal(e)
			}
			if e = c.Run(ctx); !errors.Is(e, context.Canceled) || calls != 2 || len(got) != 1 || got[0] != tc.want {
				t.Fatal("wrong epoch dispatch", e, calls, got)
			}
			n, ok, e := store.LoadOffset(context.Background())
			if e != nil || !ok || n != tc.want+1 {
				t.Fatal("new durable cursor", n, ok, e)
			}
		})
	}
}

func TestPollingLiveIdleResetsBeforeRequest(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	stamp := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	calls := 0
	var got []int64
	api, e := botapi.New("test", botapi.WithHTTPClient(&http.Client{Transport: captureBotRequest(func(req *http.Request) (*http.Response, error) {
		var q struct{ Offset int64 }
		if e := json.NewDecoder(req.Body).Decode(&q); e != nil {
			t.Fatal(e)
		}
		calls++
		body := "[]"
		switch calls {
		case 1:
			if q.Offset != 700 {
				t.Fatal("explicit fresh cursor lost", q.Offset)
			}
			stamp = stamp.Add(8 * 24 * time.Hour)
		case 2:
			if q.Offset != 0 {
				t.Fatal("obsolete cursor reached server", q.Offset)
			}
			body = `[{"update_id":17},{"update_id":17}]`
		case 3:
			if q.Offset != 18 {
				t.Fatal("new offset not acknowledged", q.Offset)
			}
			cancel()
			return nil, context.Canceled
		default:
			t.Fatal("unexpected extra request")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"ok":true,"result":` + body + `}`)), Header: make(http.Header), Request: req}, nil
	})}))
	if e != nil {
		t.Fatal(e)
	}
	defer api.Close()
	router := NewRouter()
	router.Handle(0, 0, func(_ context.Context, u Update) error { got = append(got, u.ID); return nil })
	c, e := NewClient(WithTransport(TransportBotAPI), WithBotAPI(api), WithRouter(router), WithPolling(700, time.Second))
	if e != nil {
		t.Fatal(e)
	}
	if e = c.runPollingWithClock(ctx, func() time.Time { return stamp }); !errors.Is(e, context.Canceled) || calls != 3 || len(got) != 1 || got[0] != 17 {
		t.Fatal(e, calls, got)
	}
}

func TestResetOfExpiredOffsetMustCommitBeforePolling(t *testing.T) {
	store, _ := NewFileOffsetStore(filepath.Join(t.TempDir(), "offset"))
	ctx := context.Background()
	if err := store.SaveOffset(ctx, 99); err != nil {
		t.Fatal(err)
	}
	ago := time.Now().Add(-8 * 24 * time.Hour)
	if err := os.Chtimes(store.path, ago, ago); err != nil {
		t.Fatal(err)
	}
	failed := errors.New("synthetic checkpoint unavailable")
	api, e := botapi.New("test", botapi.WithHTTPClient(&http.Client{Transport: captureBotRequest(func(*http.Request) (*http.Response, error) {
		t.Fatal("called network adapter before committing reset")
		return nil, failed
	})}))
	if e != nil {
		t.Fatal(e)
	}
	defer api.Close()
	c, e := NewClient(WithTransport(TransportBotAPI), WithBotAPI(api), WithRouter(NewRouter()), WithPolling(-1, time.Second), WithOffsetStore(rejectOffset{store, failed}))
	if e != nil {
		t.Fatal(e)
	}
	if e = c.Run(ctx); !errors.Is(e, failed) || c.Offset() != 99 {
		t.Fatal(e, c.Offset())
	}
	n, ok, e := store.LoadOffset(ctx)
	if e != nil || !ok || n != 99 {
		t.Fatal("failed commit altered previous cursor", n, ok, e)
	}
}

func TestPollingUncommittableUpdateSkipsSideEffects(t *testing.T) {
	store, err := NewFileOffsetStore(filepath.Join(t.TempDir(), "offset"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err = store.SaveOffset(ctx, 77); err != nil {
		t.Fatal(err)
	}
	api, err := botapi.New("test", botapi.WithHTTPClient(&http.Client{Transport: captureBotRequest(func(req *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"ok":true,"result":[{"update_id":9223372036854775807}]}`)), Header: make(http.Header), Request: req}, nil
	})}))
	if err != nil {
		t.Fatal(err)
	}
	defer api.Close()
	router := NewRouter()
	seen := 0
	router.Handle(0, 0, func(context.Context, Update) error { seen++; return nil })
	c, err := NewClient(WithTransport(TransportBotAPI), WithBotAPI(api), WithRouter(router), WithPolling(77, time.Second), WithOffsetStore(store))
	if err != nil {
		t.Fatal(err)
	}
	if err = c.Run(ctx); !errors.Is(err, ErrUpdate) || seen != 0 || c.Offset() != 77 {
		t.Fatalf("uncommittable update dispatched: err=%v seen=%d offset=%d", err, seen, c.Offset())
	}
	n, ok, err := store.LoadOffset(ctx)
	if err != nil || !ok || n != 77 {
		t.Fatal(n, ok, err)
	}
}

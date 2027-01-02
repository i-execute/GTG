package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/i-execute/GTG/botapi"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestFileOffsetStoreReopensAndRejectsDamage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "offset")
	s, e := NewFileOffsetStore(path)
	if e != nil {
		t.Fatal(e)
	}
	ctx := context.Background()
	if _, ok, e := s.LoadOffset(ctx); ok || e != nil {
		t.Fatal(ok, e)
	}
	if e = s.SaveOffset(ctx, 9223372036854775807); e != nil {
		t.Fatal(e)
	}
	reopen, _ := NewFileOffsetStore(path)
	if n, ok, e := reopen.LoadOffset(ctx); e != nil || !ok || n != 9223372036854775807 {
		t.Fatal(n, e)
	}
	if e = os.WriteFile(path, []byte("14\ngarbage"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, _, e = s.LoadOffset(ctx); e == nil {
		t.Fatal("corrupt store accepted")
	}
}

type rejectOffset struct {
	*FileOffsetStore
	failure error
}

func (s rejectOffset) SaveOffset(ctx context.Context, n int64) error { return s.failure }
func TestPollingRestartResumesOnlySuccessfullyCommitted(t *testing.T) {
	store, _ := NewFileOffsetStore(filepath.Join(t.TempDir(), "offset"))
	errHandler := errors.New("handler stopped")
	errDisk := errors.New("storage unavailable")
	newRun := func(store OffsetStore, offset int64, expect int64, body string, onUpdate func(Update) error) (int64, error) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		calls := 0
		b, e := botapi.New("test", botapi.WithHTTPClient(&http.Client{Transport: captureBotRequest(func(req *http.Request) (*http.Response, error) {
			var p struct{ Offset int64 }
			if e := json.NewDecoder(req.Body).Decode(&p); e != nil {
				t.Fatal(e)
			}
			calls++
			if calls > 1 {
				cancel()
				return nil, context.Canceled
			}
			if p.Offset != expect {
				t.Fatalf("expected request offset %d, saw %d", expect, p.Offset)
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"ok":true,"result":` + body + `}`)), Request: req, Header: make(http.Header)}, nil
		})}))
		if e != nil {
			t.Fatal(e)
		}
		defer b.Close()
		router := NewRouter()
		router.Handle(0, 0, func(_ context.Context, u Update) error { return onUpdate(u) })
		c, e := NewClient(WithTransport(TransportBotAPI), WithBotAPI(b), WithRouter(router), WithPolling(offset, time.Second), WithOffsetStore(store))
		if e != nil {
			t.Fatal(e)
		}
		e = c.Run(ctx)
		return c.Offset(), e
	}
	const all = `[{"update_id":5},{"update_id":6}]`
	var handled []int64
	n, e := newRun(store, -1, -1, all, func(u Update) error {
		handled = append(handled, u.ID)
		if u.ID == 6 {
			return errHandler
		}
		return nil
	})
	if !errors.Is(e, errHandler) || n != 6 || !reflect.DeepEqual(handled, []int64{5, 6}) {
		t.Fatal(n, e, handled)
	}
	n, e = newRun(rejectOffset{store, errDisk}, -1, 6, all, func(u Update) error { handled = append(handled, u.ID); return nil })
	if !errors.Is(e, errDisk) || n != 6 {
		t.Fatal(n, e)
	}
	n, e = newRun(store, -1, 6, all, func(u Update) error { handled = append(handled, u.ID); return nil })
	if !errors.Is(e, context.Canceled) || n != 7 || !reflect.DeepEqual(handled, []int64{5, 6, 6, 6}) {
		t.Fatal(n, e, handled)
	}
}

package botapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestObjectReadersDoNotConvertNullToFalseOrZero(t *testing.T) {
	raw := json.RawMessage("  null ")
	o := Object{"n": raw, "false": json.RawMessage("false"), "zero": json.RawMessage("0"), "empty": json.RawMessage(`""`), "list": json.RawMessage("[]"), "object": json.RawMessage("{}")}
	if _, ok := o.String("n"); ok {
		t.Fatal("null string")
	}
	if _, ok := o.Bool("n"); ok {
		t.Fatal("null bool")
	}
	if _, ok := o.Int64("n"); ok {
		t.Fatal("null int")
	}
	if _, ok := o.Object("n"); ok {
		t.Fatal("null object")
	}
	if _, ok := o.Array("n"); ok {
		t.Fatal("null array")
	}
	if _, ok := o.Bool("false"); !ok {
		t.Fatal("lost false")
	}
	if _, ok := o.Int64("zero"); !ok {
		t.Fatal("lost zero")
	}
	if _, ok := o.String("empty"); !ok {
		t.Fatal("lost empty")
	}
	if _, ok := o.Array("list"); !ok {
		t.Fatal("lost list")
	}
	if _, ok := o.Object("object"); !ok {
		t.Fatal("lost object")
	}
	r := Result{Raw: raw}
	if _, e := r.Bool(); e == nil {
		t.Fatal("null bool result")
	}
	if _, e := r.Int64(); e == nil {
		t.Fatal("null int result")
	}
	if _, e := r.Object(); e == nil {
		t.Fatal("null object result")
	}
	if _, e := r.String(); e == nil {
		t.Fatal("null string result")
	}
}
func TestWebhookRejectsMissingUpdateIDBeforeHandler(t *testing.T) {
	var seen int
	handler, e := Webhook(func(context.Context, Object) error { seen++; return nil })
	if e != nil {
		t.Fatal(e)
	}
	for _, raw := range []string{"null", "{}", `{"update_id":null}`, `{"update_id":-1}`, `{"update_id":"1"}`} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(raw)))
		if w.Code != http.StatusBadRequest {
			t.Fatalf("%s status=%d", raw, w.Code)
		}
	}
	if seen != 0 {
		t.Fatal(seen)
	}
}
func TestCloseStopsActiveBotCallsAndRejectsFutureWork(t *testing.T) {
	for _, download := range []bool{false, true} {
		active := make(chan struct{})
		fin := make(chan struct{})
		var calls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			close(active)
			select {
			case <-r.Context().Done():
			case <-fin:
			}
			io.WriteString(w, `{"ok":true,"result":true}`)
		}))
		c, _ := New("test", WithBaseURL(srv.URL))
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		done := make(chan error, 1)
		go func() {
			if download {
				_, e := c.Download(ctx, "a/b")
				done <- e
			} else {
				_, e := c.Call(ctx, "getUpdates", nil)
				done <- e
			}
		}()
		<-active
		c.Close()
		select {
		case e := <-done:
			if e == nil {
				t.Fatal("closed call succeeded")
			}
		case <-time.After(150 * time.Millisecond):
			close(fin)
			cancel()
			srv.Close()
			t.Fatal("Close left request running")
		}
		close(fin)
		cancel()
		srv.Close()
		if _, e := c.Call(context.Background(), "getMe", nil); e == nil {
			t.Fatal("closed client accepted a new request")
		}
		if calls.Load() != 1 {
			t.Fatal(calls.Load())
		}
	}
}
func TestRetryAfterOnServerErrorDoesNotRepeatAmbiguousSend(t *testing.T) {
	var n atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if n.Add(1) == 1 {
			w.WriteHeader(500)
			io.WriteString(w, `{"ok":false,"error_code":500,"parameters":{"retry_after":1}}`)
			return
		}
		io.WriteString(w, `{"ok":true,"result":true}`)
	}))
	defer s.Close()
	c, _ := New("test", WithBaseURL(s.URL))
	defer c.Close()
	_, e := c.Call(context.Background(), "sendMessage", Params{"chat_id": 3, "text": "x"})
	if !errors.Is(e, ErrResponse) || n.Load() != 1 {
		t.Fatal(e, n.Load())
	}
}
func TestResponseParametersAndWebhookSecretAlphabet(t *testing.T) {
	c, e := New("test")
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	_, api, e := c.decodeResponse(&http.Response{StatusCode: 400, Body: io.NopCloser(strings.NewReader(`{"ok":false,"error_code":400,"description":"migrated","parameters":{"migrate_to_chat_id":-1000000000913}}`))})
	if !errors.Is(e, ErrResponse) || api.MigrateToChatID != -1000000000913 {
		t.Fatal(api, e)
	}
	for _, bad := range []string{"", "has space", "🦊", "x/y", strings.Repeat("x", 257)} {
		if ValidWebhookSecret(bad) {
			t.Fatal(bad)
		}
	}
	if !ValidWebhookSecret("R-x_826") {
		t.Fatal("valid token rejected")
	}
}

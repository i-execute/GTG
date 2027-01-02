package botapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/i-execute/GTG/botapi"
)

func TestTypedTablelessGetMe(t *testing.T) {
	t.Setenv("GTG_SCHEMA_REFRESH_DISABLE", "1")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/botlocal/getMe" {
			t.Errorf("unexpected route: %s %s", r.Method, r.URL.Path)
		}
		var p map[string]any
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil || len(p) != 0 {
			t.Errorf("parameters: %#v %v", p, err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"result":{"id":59}}`))
	}))
	defer server.Close()
	c, err := botapi.New("local", botapi.WithBaseURL(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	r, err := c.Typed().GetMe(t.Context())
	if err != nil || len(r.Raw) == 0 {
		t.Fatal(err)
	}
}

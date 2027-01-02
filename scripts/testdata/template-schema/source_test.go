package schemasource

import (
	"context"
	"errors"
	"github.com/i-execute/GTG/schema"
	"net/http"
	"os"
	"strings"
	"testing"
)

type localSourceProbe func(*http.Request) (*http.Response, error)

func (f localSourceProbe) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestTemplateSelectsExpectedOriginForInstalledGTG(t *testing.T) {
	var requests []string
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	client := &http.Client{Transport: localSourceProbe(func(r *http.Request) (*http.Response, error) {
		requests = append(requests, r.URL.Host+r.URL.Path)
		cancel()
		return nil, errors.New("offline origin probe")
	})}
	store, err := open(schema.DesktopOptions{Dir: t.TempDir(), Client: client})
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.Fetch(ctx)
	if err == nil || len(requests) == 0 {
		t.Fatalf("no local request: %v", err)
	}
	origin := os.Getenv("GTG_TEST_SCHEMA_ORIGIN")
	if origin == "" {
		t.Fatal("set GTG_TEST_SCHEMA_ORIGIN")
	}
	for _, u := range requests {
		switch origin {
		case "tdlib":
			if !strings.HasPrefix(u, "api.github.com/repos/tdlib/td/") && !strings.HasPrefix(u, "raw.githubusercontent.com/tdlib/td/") {
				t.Fatalf("not TDLib: %s", u)
			}
		case "desktop":
			if !strings.HasPrefix(u, "api.github.com/repos/telegramdesktop/tdesktop/") && !strings.HasPrefix(u, "raw.githubusercontent.com/telegramdesktop/tdesktop/") && !strings.HasPrefix(u, "cdn.jsdelivr.net/gh/telegramdesktop/tdesktop@") {
				t.Fatalf("not Desktop: %s", u)
			}
		default:
			t.Fatal("unknown expected schema origin")
		}
	}
}

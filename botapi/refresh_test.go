package botapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"go.uber.org/goleak"

	"github.com/i-execute/GTG/internal/botdocs"
)

const docsV1 = `<html><body>
<h4><a name="november-22-2026"></a>November 22, 2026</h4>
<h4><a name="Message"></a>Message</h4>
<table><tr><th>Field</th><th>Type</th><th>Description</th></tr>
<tr><td>message_id</td><td>Integer</td><td>Unique</td></tr></table>
<h4><a name="sendMessage"></a>sendMessage</h4>
<table><tr><th>Parameter</th><th>Type</th><th>Required</th><th>Description</th></tr>
<tr><td>chat_id</td><td>Integer</td><td>Yes</td><td>Target</td></tr>
<tr><td>text</td><td>String</td><td>Yes</td><td>Text</td></tr></table>
</body></html>`

const docsV2 = `<html><body>
<h4><a name="january-5-2027"></a>January 5, 2027</h4>
<h4><a name="Message"></a>Message</h4>
<table><tr><th>Field</th><th>Type</th><th>Description</th></tr>
<tr><td>message_id</td><td>Integer</td><td>Unique</td></tr>
<tr><td>views</td><td>Integer</td><td>Optional</td></tr></table>
<h4><a name="sendMessage"></a>sendMessage</h4>
<table><tr><th>Parameter</th><th>Type</th><th>Required</th><th>Description</th></tr>
<tr><td>chat_id</td><td>Integer</td><td>Yes</td><td>Target</td></tr>
<tr><td>text</td><td>String</td><td>Yes</td><td>Text</td></tr></table>
<h4><a name="editMessageText"></a>editMessageText</h4>
<table><tr><th>Parameter</th><th>Type</th><th>Required</th><th>Description</th></tr>
<tr><td>chat_id</td><td>Integer</td><td>Yes</td><td>Target</td></tr>
<tr><td>message_id</td><td>Integer</td><td>Yes</td><td>Id</td></tr>
<tr><td>text</td><td>String</td><td>Yes</td><td>Text</td></tr></table>
</body></html>`

const docsInvalid = `<html><body><p>maintenance</p></body></html>`

func catalogCount() (types, methods int) {
	return len(Types()), len(Methods())
}

func TestRefreshCatalogSwapsWithoutRestart(t *testing.T) {
	t.Cleanup(func() { goleak.VerifyNone(t, goleak.IgnoreCurrent()) })
	var body string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()
	restore := catalogSource
	catalogSource = server.URL
	t.Cleanup(func() { catalogSource = restore })
	body = docsV1
	if err := RefreshCatalog(context.Background(), server.Client()); err != nil {
		t.Fatal(err)
	}
	types, methods := catalogCount()
	if types != 1 || methods != 1 {
		t.Fatalf("v1 catalog %d/%d", types, methods)
	}
	body = docsV2
	if err := RefreshCatalog(context.Background(), server.Client()); err != nil {
		t.Fatal(err)
	}
	types, methods = catalogCount()
	if types != 1 || methods != 2 {
		t.Fatalf("v2 catalog %d/%d", types, methods)
	}
	if _, ok := Method("editMessageText"); !ok {
		t.Fatal("new method missing after refresh")
	}
	if value, ok := Type("Message"); !ok || len(value.Fields) != 2 {
		t.Fatalf("message type not updated: %+v", value)
	}
}

func TestRefreshCatalogInvalidKeepsPrevious(t *testing.T) {
	var body string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()
	restore := catalogSource
	catalogSource = server.URL
	t.Cleanup(func() { catalogSource = restore })
	body = docsV2
	if err := RefreshCatalog(context.Background(), server.Client()); err != nil {
		t.Fatal(err)
	}
	body = docsInvalid
	if err := RefreshCatalog(context.Background(), server.Client()); err == nil {
		t.Fatal("invalid docs accepted")
	}
	if _, methods := catalogCount(); methods != 2 {
		t.Fatalf("catalog rolled back: %d", methods)
	}
	if _, ok := Method("editMessageText"); !ok {
		t.Fatal("previous catalog lost")
	}
}

func TestCatalogAtomicUnderReaders(t *testing.T) {
	t.Cleanup(func() { goleak.VerifyNone(t, goleak.IgnoreCurrent()) })
	specV1, err := botdocs.Parse([]byte(docsV1))
	if err != nil {
		t.Fatal(err)
	}
	specV2, err := botdocs.Parse([]byte(docsV2))
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	stop := make(chan struct{})
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				if _, ok := Method("sendMessage"); !ok {
					t.Error("sendMessage vanished")
					return
				}
				_, _ = Methods(), Types()
			}
		}()
	}
	for i := 0; i < 200; i++ {
		if err := ApplySpec(specV1); err != nil {
			t.Fatal(err)
		}
		if err := ApplySpec(specV2); err != nil {
			t.Fatal(err)
		}
	}
	close(stop)
	wg.Wait()
}

func TestStartCatalogRefreshStopsOnCancel(t *testing.T) {
	t.Cleanup(func() { goleak.VerifyNone(t, goleak.IgnoreCurrent()) })
	t.Setenv("GTG_SCHEMA_REFRESH_DISABLE", "")
	t.Setenv("GTG_SCHEMA_REFRESH_BOTAPI_CRON", "* * * * *")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(docsV1))
	}))
	defer server.Close()
	restore := catalogSource
	catalogSource = server.URL
	t.Cleanup(func() { catalogSource = restore })
	ctx, cancel := context.WithCancel(context.Background())
	StartCatalogRefresh(ctx, server.Client())
	time.Sleep(20 * time.Millisecond)
	cancel()
	time.Sleep(20 * time.Millisecond)
}

func TestRefreshCatalogMissingMethodKeepsPrevious(t *testing.T) {
	spec := botdocs.Spec{SourceURL: botdocs.SourceURL, Digest: "a", Revision: "x"}
	if err := ApplySpec(spec); err == nil {
		t.Fatal("empty spec accepted")
	}
}

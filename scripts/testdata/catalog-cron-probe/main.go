package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/i-execute/GTG/botapi"
)

type transport struct {
	raw        []byte
	method     string
	used       [16]atomic.Int32
	calls      atomic.Int32
	unexpected atomic.Int32
}

func (s *transport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Method == "POST" && req.URL.Scheme == "https" && req.URL.Host == "catalog-probe.invalid" {
		var arg struct {
			Note string `json:"note"`
		}
		err := json.NewDecoder(req.Body).Decode(&arg)
		i, indexErr := strconv.Atoi(arg.Note)
		if err == nil && indexErr == nil && i >= 0 && i < len(s.used) && req.URL.Path == fmt.Sprintf("/botsynthetic-worker-%d/%s", i, s.method) {
			s.used[i].Add(1)
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"ok":true,"result":true}`)), Header: make(http.Header), Request: req}, nil
		}
	}
	if req.Method != "GET" || req.URL.String() != "https://core.telegram.org/bots/api" || req.Header.Get("Authorization") != "" {
		s.unexpected.Add(1)
		return nil, fmt.Errorf("unexpected request")
	}
	s.calls.Add(1)
	select {
	case <-req.Context().Done():
		return nil, req.Context().Err()
	case <-time.After(160 * time.Millisecond):
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(s.raw)), Header: make(http.Header), Request: req}, nil
}
func main() {
	if len(os.Args) != 3 {
		panic("usage: probe snapshot.gz expected")
	}
	expected, err := strconv.Atoi(os.Args[2])
	if err != nil {
		panic(err)
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		panic(err)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		panic(err)
	}
	raw, err := io.ReadAll(zr)
	if err != nil {
		panic(err)
	}
	zr.Close()
	os.Setenv("GTG_SCHEMA_REFRESH_DISABLE", "0")
	os.Setenv("GTG_SCHEMA_REFRESH_BOTAPI_CRON", "* * * * *")
	method := "getClockProbe" + strconv.FormatInt(time.Now().UnixNano(), 10)
	if _, exists := botapi.Method(method); exists {
		panic("probe method was already present")
	}
	if bytes.Count(raw, []byte("</body>")) != 1 {
		panic("unsupported HTML fixture")
	}
	entry := fmt.Sprintf(`<h4><a name="%s"></a>%s</h4><table><tr><th>Parameter</th><th>Type</th><th>Required</th><th>Description</th></tr><tr><td>note</td><td>String</td><td>Yes</td><td>Value</td></tr></table></body>`, strings.ToLower(method), method)
	h := &transport{raw: bytes.Replace(raw, []byte("</body>"), []byte(entry), 1), method: method}
	c := &http.Client{Transport: h}
	clients := make([]*botapi.Client, 16)
	next := time.Now().Truncate(time.Minute).Add(time.Minute)
	if time.Until(next) < 2*time.Second {
		time.Sleep(time.Until(next) + 50*time.Millisecond)
		next = next.Add(time.Minute)
	}
	for i := range clients {
		clients[i], err = botapi.New(fmt.Sprintf("synthetic-worker-%d", i), botapi.WithHTTPClient(c), botapi.WithBaseURL("https://catalog-probe.invalid"))
		if err != nil {
			panic(err)
		}
	}
	ctx, cancel := context.WithDeadline(context.Background(), next.Add(4*time.Second))
	defer cancel()
	<-ctx.Done()
	descriptor, ok := botapi.Method(method)
	if !ok || len(descriptor.Parameters) != 1 || descriptor.Parameters[0] != (botapi.FieldInfo{Name: "note", Type: "String"}) {
		panic("scheduled refresh did not supply the new method descriptor")
	}
	calls, done := context.WithTimeout(context.Background(), 4*time.Second)
	defer done()
	for i, b := range clients {
		result, err := b.Call(calls, descriptor.Name, botapi.Params{"note": strconv.Itoa(i)})
		if err != nil {
			panic(err)
		}
		yes, err := result.Bool()
		if err != nil || !yes || h.used[i].Load() != 1 {
			panic("post-tick dynamic call failed")
		}
		b.Close()
	}
	if h.calls.Load() != int32(expected) || h.unexpected.Load() != 0 {
		fmt.Fprintf(os.Stderr, "calls=%d want=%d unexpected=%d\n", h.calls.Load(), expected, h.unexpected.Load())
		os.Exit(1)
	}
	fmt.Printf("scheduled-at=%s independent bot clients=%d HTTP documentation fetches=%d post-build-discovered-method=%s post-tick-calls=%d unexpected-hosts=%d all-clients-closed\n", next.UTC().Format(time.RFC3339), len(clients), h.calls.Load(), method, len(clients), h.unexpected.Load())
}

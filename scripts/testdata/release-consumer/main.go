package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/i-execute/GTG/botapi"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

type scenario struct {
	TL, Constructor, Method, Value, Wire, MethodWire, BotMethod, SourcePage string
	Catalog                                                                 json.RawMessage
}

type localTransport func(*http.Request) (*http.Response, error)

func (f localTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func response(s string) *http.Response {
	return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(s))}
}

func run() error {
	if len(os.Args) != 3 {
		return fmt.Errorf("two fixtures required")
	}
	var current scenario
	calls := 0
	bot, err := botapi.New("fixture", botapi.WithHTTPClient(&http.Client{Transport: localTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.Host != "api.telegram.org" || req.URL.Path != "/botfixture/"+current.BotMethod || req.Method != "POST" {
			return nil, fmt.Errorf("unexpected fake route")
		}
		var data map[string]string
		if err := json.NewDecoder(req.Body).Decode(&data); err != nil || len(data) != 1 || data["note"] != current.Value {
			return nil, fmt.Errorf("unexpected JSON payload")
		}
		calls++
		return response(`{"ok":true,"result":{"future_field":"preserved"}}`), nil
	})}))
	if err != nil {
		return err
	}
	defer bot.Close()
	runtime := schema.NewBuiltinRuntime(schema.ModeTrack, false)
	var old *schema.Accepted
	var oldCase scenario
	for i, path := range os.Args[1:] {
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var s scenario
		if err = json.Unmarshal(raw, &s); err != nil {
			return err
		}
		current = s
		if _, err = runtime.Current().Schema.BuildMethod(s.Method, map[string]any{"value": s.Value}); err == nil {
			return fmt.Errorf("future TL method already present")
		}
		if _, present := botapi.Method(s.BotMethod); present {
			return fmt.Errorf("future Bot API method already present")
		}
		next, err := schema.BuildSchema([]byte(s.TL))
		if err != nil {
			return err
		}
		if err = runtime.Adopt(&schema.Accepted{Schema: next, Layer: schema.BuiltinLayer() + 1 + i}); err != nil {
			return err
		}
		active := runtime.Current()
		v := tl.Dynamic{Name: s.Constructor, Fields: map[string]any{"value": s.Value}}
		packed, err := active.Schema.Encode(v)
		if err != nil || hex.EncodeToString(packed) != s.Wire {
			return fmt.Errorf("TL constructor bytes differ: %x %v", packed, err)
		}
		decoded, unknown, err := active.Schema.Decode(packed)
		if err != nil || unknown != nil || decoded.Name != s.Constructor || decoded.Fields["value"] != s.Value {
			return fmt.Errorf("TL decode differs")
		}
		method, err := active.Schema.BuildMethod(s.Method, v.Fields)
		if err != nil {
			return err
		}
		call, err := active.Schema.Encode(method)
		if err != nil || hex.EncodeToString(call) != s.MethodWire {
			return fmt.Errorf("TL method bytes differ")
		}
		if i == 0 {
			err = botapi.ApplyCatalogJSON(bytes.NewReader(s.Catalog))
		} else {
			fake := &http.Client{Transport: localTransport(func(r *http.Request) (*http.Response, error) {
				if r.URL.String() != "https://core.telegram.org/bots/api" {
					return nil, fmt.Errorf("unexpected fake schema origin")
				}
				return response(s.SourcePage), nil
			})}
			err = botapi.RefreshCatalog(context.Background(), fake)
		}
		if err != nil {
			return err
		}
		m, present := botapi.Method(s.BotMethod)
		if !present || len(m.Parameters) != 1 || m.Parameters[0].Name != "note" {
			return fmt.Errorf("descriptor not rebound")
		}
		res, err := bot.Call(context.Background(), s.BotMethod, botapi.Params{"note": s.Value})
		if err != nil {
			return err
		}
		var reply map[string]string
		if json.Unmarshal(res.Raw, &reply) != nil || reply["future_field"] != "preserved" {
			return fmt.Errorf("unknown result fields changed")
		}
		meta := botapi.CatalogInfo()
		if err := botapi.ApplyCatalogJSON(strings.NewReader(`{"broken":`)); err == nil || botapi.CatalogInfo() != meta {
			return fmt.Errorf("failed load replaced active catalog")
		}
		if old != nil {
			oldV, _, err := old.Schema.Decode(mustWire(oldCase.Wire))
			if err != nil || oldV.Name != oldCase.Constructor {
				return fmt.Errorf("existing TL snapshot changed")
			}
		}
		old = active
		oldCase = s
		fmt.Printf("phase=%d layer=%d tl=%s bot=%s generic-call=ok\n", i+1, active.Layer, s.Method, s.BotMethod)
	}
	if calls != 2 {
		return fmt.Errorf("unexpected number of fake requests")
	}
	return nil
}
func mustWire(s string) []byte { v, _ := hex.DecodeString(s); return v }
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

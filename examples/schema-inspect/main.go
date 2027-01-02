package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/i-execute/GTG/botapi"
	"github.com/i-execute/GTG/schema"
)

type request struct {
	Op      string          `json:"op"`
	Layer   int             `json:"layer"`
	TL      string          `json:"tl"`
	Catalog json.RawMessage `json:"catalog"`
	Name    string          `json:"name"`
}

func handle(r *schema.Runtime, req request) (any, error) {
	switch req.Op {
	case "status":
		s := r.Current()
		b := botapi.CatalogInfo()
		return map[string]any{"layer": s.Layer, "tl_declarations": s.Schema.Len(), "bot_methods": b.Methods, "bot_revision": b.Revision}, nil
	case "load-tl":
		if req.Layer <= 0 || req.TL == "" {
			return nil, fmt.Errorf("positive layer and complete TL text required")
		}
		s, err := schema.BuildSchema([]byte(req.TL))
		if err != nil {
			return nil, err
		}
		if err = r.Adopt(&schema.Accepted{Schema: s, Layer: req.Layer}); err != nil {
			return nil, err
		}
		return map[string]any{"layer": req.Layer, "tl_declarations": s.Len()}, nil
	case "load-bot":
		if err := botapi.ApplyCatalogJSON(bytes.NewReader(req.Catalog)); err != nil {
			return nil, err
		}
		return map[string]any{"bot_methods": botapi.CatalogInfo().Methods}, nil
	case "find-tl":
		d, ok := r.Current().Schema.Declaration(req.Name)
		if !ok {
			return map[string]any{"found": false}, nil
		}
		return map[string]any{"found": true, "name": d.Name, "id": fmt.Sprintf("%08x", d.Constructor), "result": d.Result, "function": d.Function}, nil
	case "find-bot":
		m, ok := botapi.Method(req.Name)
		if !ok {
			return map[string]any{"found": false}, nil
		}
		return map[string]any{"found": true, "name": m.Name, "parameters": m.Parameters}, nil
	default:
		return nil, fmt.Errorf("unknown operation %q", req.Op)
	}
}

func run(in io.Reader, out io.Writer) error {
	r := schema.NewBuiltinRuntime(schema.ModeTrack, false)
	scan := bufio.NewScanner(in)
	scan.Buffer(make([]byte, 4096), 8<<20)
	enc := json.NewEncoder(out)
	for scan.Scan() {
		var req request
		var result any
		err := json.Unmarshal(scan.Bytes(), &req)
		if err == nil {
			result, err = handle(r, req)
		}
		if err != nil {
			result = map[string]string{"error": err.Error()}
		}
		if err = enc.Encode(result); err != nil {
			return err
		}
	}
	return scan.Err()
}

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

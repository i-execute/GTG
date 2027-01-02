package runtime

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"

	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

func TestTelethonRuntimeWireMediaOracle(t *testing.T) {
	path := os.Getenv("GTG_RUNTIME_MEDIA_ORACLE")
	if path == "" {
		path = "testdata/telethon-media.jsonl"
	}
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	c := entities.New()
	c.Put(entities.Entity{Kind: entities.Channel, ID: 83, AccessHash: 77})
	dest := tl.Dynamic{Name: "inputPeerChannel", Fields: map[string]any{"channel_id": int64(85), "access_hash": int64(1234)}}
	sch := schema.Builtin()
	scan := bufio.NewScanner(f)
	n := 0
	for scan.Scan() {
		var v struct {
			Case, Input, Output string
			I                   int
			RandomID            int64 `json:"random_id"`
		}
		if e := json.Unmarshal(scan.Bytes(), &v); e != nil {
			t.Fatal(e)
		}
		wire, e := hex.DecodeString(v.Input)
		if e != nil {
			t.Fatal(e)
		}
		msg, u, e := sch.Decode(wire)
		if e != nil || u != nil {
			t.Fatalf("%s[%d] decode: %v %v", v.Case, v.I, u, e)
		}
		typed := DecodeMTProtoMessageValue(msg)
		if typed == nil {
			t.Fatalf("%s[%d] no projection", v.Case, v.I)
		}
		media, e := InputMediaFromMessageWithSchema(typed, sch)
		if e != nil {
			t.Fatal(v.Case, v.I, e)
		}
		out, e := BuildSendMediaRequestWithCache(dest, typed, media, v.RandomID, c)
		if e != nil {
			t.Fatal(v.Case, v.I, e)
		}
		actual, e := sch.Encode(out)
		if e != nil {
			t.Fatal(v.Case, v.I, e)
		}
		checked, e := BuildSendMediaRequestWithSchema(dest, typed, v.RandomID, c, sch)
		if e != nil {
			t.Fatalf("%s[%d] checked: %v", v.Case, v.I, e)
		}
		activeBytes, e := sch.Encode(checked)
		if e != nil || !bytes.Equal(activeBytes, actual) {
			t.Fatalf("%s[%d] checked / legacy differ: %v", v.Case, v.I, e)
		}
		expected, e := hex.DecodeString(v.Output)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(actual, expected) {
			want, _, _ := sch.Decode(expected)
			got, _, _ := sch.Decode(actual)
			t.Fatalf("%s[%d] not byte-exact: got %+v; want %+v", v.Case, v.I, got, want)
		}
		n++
	}
	if e = scan.Err(); e != nil {
		t.Fatal(e)
	}
	if n < 12 {
		t.Fatalf("incomplete oracle: %d", n)
	}
	t.Logf("%d independent Telethon 1.46.0 media input / expected send request pairs", n)
}

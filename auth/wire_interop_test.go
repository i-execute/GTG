package auth

import (
	"context"
	"encoding/hex"
	"testing"

	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

func TestFlowWireMatchesTelethon146(t *testing.T) {
	ctx := context.Background()
	const phone = "+19995550123"
	for _, tc := range []struct {
		label string
		wire  string
		run   func(*Flow) (tl.Dynamic, error)
	}{
		{"send-code", "4f2477a60c2b31393939353535303132330000007b0000000b666978747572652d617069783d25ad00000000", func(f *Flow) (tl.Dynamic, error) { return f.SendCode(ctx, phone) }},
		{"sign-in", "51a9528d010000000c2b31393939353535303132330000000c666978747572652d636f64650000000531323334350000", func(f *Flow) (tl.Dynamic, error) { return f.SignIn(ctx, phone, "fixture-code", []byte("12345")) }},
		{"sign-up", "17b7c7aa000000000c2b31393939353535303132330000000c666978747572652d636f646500000006d098d0bcd18f0000000000", func(f *Flow) (tl.Dynamic, error) { return f.SignUp(ctx, phone, "fixture-code", "Имя", "") }},
		{"export-empty", "fe85e0b77b0000000b666978747572652d61706915c4b51c00000000", func(f *Flow) (tl.Dynamic, error) { return f.ExportLoginToken(ctx, nil) }},
		{"export-except", "fe85e0b77b0000000b666978747572652d61706915c4b51c0200000007000000000000000400000000100000", func(f *Flow) (tl.Dynamic, error) { return f.ExportLoginToken(ctx, []int64{7, 1<<44 + 4}) }},
		{"import-fixture", "e45cac9503001fff", func(f *Flow) (tl.Dynamic, error) { return f.ImportLoginToken(ctx, []byte{0, 31, 255}) }},
		{"accept-fixture", "4dad94e803001fff", func(f *Flow) (tl.Dynamic, error) { return f.AcceptLoginToken(ctx, []byte{0, 31, 255}) }},
		{"logout", "19ba723e", func(f *Flow) (tl.Dynamic, error) { return f.LogOut(ctx) }},
	} {
		t.Run(tc.label, func(t *testing.T) {
			caller := &flowCaller{}
			f, err := NewFlow(caller, 123, []byte("fixture-api"))
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			if _, err := tc.run(f); err != nil {
				t.Fatal(err)
			}
			if len(caller.requests) != 1 {
				t.Fatalf("requests: %d", len(caller.requests))
			}
			got, err := schema.Builtin().Encode(caller.requests[0])
			if err != nil {
				t.Fatal(err)
			}
			if hex.EncodeToString(got) != tc.wire {
				t.Fatalf("unexpected serialized %s request", tc.label)
			}
		})
	}
}

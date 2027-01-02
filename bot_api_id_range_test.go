package gtg

import (
	"context"
	"errors"
	"math"
	"strconv"
	"testing"
)

func TestBotAPIIDKeptInTLIntRange(t *testing.T) {
	caller := &fakeCaller{}
	testOpts := func(id int) (*Bot, error) {
		return NewBot(WithTransport(MTProto), WithMTProto(caller), WithBotToken("fixture"), WithAPI(id, "fixture"))
	}
	valid, e := testOpts(math.MaxInt32)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = valid.Authorize(context.Background()); e != nil {
		t.Fatal(e)
	}
	val, _ := caller.objects[0].Field("api_id")
	id, ok := val.Int32()
	if !ok || id != math.MaxInt32 {
		t.Fatal("valid positive 32-bit boundary not preserved")
	}
	if strconv.IntSize > 32 {
		alias := int64(1)<<32 | 7
		b, e := testOpts(int(alias))
		if b != nil || !errors.Is(e, ErrConfig) {
			if b != nil {
				_, _ = b.Authorize(context.Background())
				val, _ = caller.objects[len(caller.objects)-1].Field("api_id")
				wrapped, _ := val.Int32()
				t.Fatalf("out-of-range ID reached caller as %d", wrapped)
			}
			t.Fatal("out-of-range ID was accepted")
		}
	}
	var zero Bot
	if _, e = zero.Authorize(context.Background()); !errors.Is(e, ErrConfig) {
		t.Fatal("unconfigured bot was accepted", e)
	}
}

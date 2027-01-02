package client

import (
	"context"
	"errors"
	"math"
	"testing"

	"github.com/i-execute/GTG/tl"
)

func TestLongParametersPreservePrecision(t *testing.T) {
	for text, want := range map[string]int64{"9007199254740993": 9007199254740993, "9223372036854775807": math.MaxInt64, "-9223372036854775808": math.MinInt64} {
		if n, err := coerceInt64(text); err != nil || n != want {
			t.Fatal("decimal long changed", err)
		}
	}
	server, x, _ := startFakeClient(t, nil)
	before := server.Requests.Load()
	for _, value := range []any{float64(1 << 53), float64(math.MaxInt64), math.NaN(), math.Inf(1), "9223372036854775808"} {
		_, err := x.Invoke(context.Background(), "messages.sendMessage", Params{"peer": tl.Dynamic{Name: "inputPeerSelf"}, "message": "synthetic", "random_id": value})
		if !errors.Is(err, ErrParam) {
			t.Fatal("unsafe long accepted", err)
		}
	}
	if server.Requests.Load() != before {
		t.Fatal("invalid parameter reached Telegram transport")
	}
}

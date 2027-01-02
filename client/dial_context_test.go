package client

import (
	"context"
	"errors"
	"testing"
)

func TestDialRejectsMissingOrCancelledContext(t *testing.T) {
	if _, err := Dial(nil, Config{}); !errors.Is(err, ErrParam) {
		t.Fatal("nil context was accepted", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Dial(ctx, Config{}); !errors.Is(err, context.Canceled) {
		t.Fatal("cancelled context was not preserved", err)
	}
}

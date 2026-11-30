package bootstrap

import (
	"testing"

	"go.uber.org/goleak"
)

func TestNoGoroutineLeak(t *testing.T) {
	defer goleak.VerifyNone(t)
}

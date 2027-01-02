package config

import (
	"math"
	"strconv"
	"strings"
	"testing"
)

func TestAPIIDDoesNotOverflowSessionFormat(t *testing.T) {
	if strconv.IntSize <= 32 {
		return
	}
	large := int64(math.MaxUint32) + 2
	cfg := Config{APIID: int(large), APIHash: "synthetic", BotToken: "synthetic"}
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "TG_API_ID") {
		t.Fatal("accepted out-of-range application ID", err)
	}
}

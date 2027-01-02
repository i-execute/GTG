package botapi

import (
	"io"
	"math"
	"net/http"
	"strings"
	"testing"
)

func TestResponseLimitMaxInt64(t *testing.T) {
	c, err := New("test", WithLimits(math.MaxInt64, math.MaxInt64, 1024))
	if err != nil {
		t.Fatal(err)
	}
	raw := `{"ok":true,"result":7}` + strings.Repeat(" ", 8192)
	result, _, err := c.decodeResponse(&http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(raw))})
	if err != nil || string(result.Raw) != "7" {
		t.Fatalf("result=%s err=%v", result.Raw, err)
	}
}

func TestEnvelopeDepthIncludesOuterObject(t *testing.T) {
	c, err := New("test")
	if err != nil {
		t.Fatal(err)
	}
	for _, depth := range []int{9999, 10000} {
		raw := `{"ok":true,"result":` + strings.Repeat("[", depth) + "0" + strings.Repeat("]", depth) + "}"
		_, _, err := c.decodeResponse(&http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(raw))})
		if (err == nil) != (depth == 9999) {
			t.Fatalf("depth %d: %v", depth, err)
		}
	}
}

func TestRetryAfterSaturates(t *testing.T) {
	c, err := New("test")
	if err != nil {
		t.Fatal(err)
	}
	raw := `{"ok":false,"error_code":429,"parameters":{"retry_after":9223372036854775807}}`
	_, apiErr, err := c.decodeResponse(&http.Response{StatusCode: 429, Body: io.NopCloser(strings.NewReader(raw))})
	if err == nil || apiErr == nil || apiErr.RetryAfter != math.MaxInt64 {
		t.Fatalf("retry duration: %#v %v", apiErr, err)
	}
}

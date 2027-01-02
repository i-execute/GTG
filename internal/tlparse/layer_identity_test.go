package tlparse

import "testing"

func TestLayerIgnoresInactiveExamplesAndRejectsAmbiguousValues(t *testing.T) {
	for _, src := range []string{
		"int n; // MTPROTO_LAYER = 18;\nconstexpr int32 MTPROTO_LAYER = 238;",
		"/* A historical example\nconstexpr int32 MTPROTO_LAYER = 18;\n*/\nconstexpr int32 MTPROTO_LAYER = 238;",
		"const char *name = \"MTPROTO_LAYER = 18;\";\n#define MTPROTO_LAYER 238",
		"constexpr int32\nMTPROTO_LAYER\n = 238;"} {
		if n, e := Layer([]byte(src)); n != 238 || e != nil {
			t.Fatalf("wrong active header layer in %q: %d %v", src, n, e)
		}
	}
	for _, bad := range []string{"constexpr int32 MTPROTO_LAYER = 237;\n#define MTPROTO_LAYER 238", "#define MTPROTO_LAYER 23+8", "#define MTPROTO_LAYER 0237", "constexpr int32 MTPROTO_LAYER = 0007;", "constexpr int32 MTPROTO_LAYER = 2147483648;"} {
		if _, e := Layer([]byte(bad)); e == nil {
			t.Fatalf("accepted ambiguous or unsupported layer: %q", bad)
		}
	}
}

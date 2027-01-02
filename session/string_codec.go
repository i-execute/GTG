package session

import "encoding/base64"

func decodeStringSession[T ~string | ~[]byte](value T) ([]byte, bool) {
	var compact [368]byte
	n := 0
	defer clear(compact[:])
	for i := range len(value) {
		c := value[i]
		if c == '\n' || c == '\r' {
			continue
		}
		if n == len(compact) {
			return nil, false
		}
		compact[n] = c
		n++
	}
	if n == 0 {
		return nil, false
	}
	enc := base64.RawURLEncoding
	if compact[n-1] == '=' {
		enc = base64.URLEncoding
	}
	raw := make([]byte, enc.DecodedLen(n))
	size, err := enc.Decode(raw, compact[:n])
	if err != nil {
		clear(raw)
		return nil, false
	}
	return raw[:size], true
}

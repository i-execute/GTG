package bootstrap

import "testing"

func FuzzStreamEnvelope(f *testing.F) {
	f.Add([]byte{1, 2, 3, 4})
	f.Add([]byte{0xdc, 0xf8, 0xf1, 0x73, 0, 0, 0, 0})
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 1<<20 {
			return
		}
		messages, err := splitStreamMessages(data, ^uint64(0), 1, 0)
		if err == nil {
			clearIncoming(messages)
		}
	})
}

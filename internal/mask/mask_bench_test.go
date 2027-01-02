package mask

import "testing"

func BenchmarkStringWarm(b *testing.B) {
	name := MessagesSendMessage.String()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if MessagesSendMessage.String() != name {
			b.Fatal("mismatch")
		}
	}
}

func BenchmarkSealReveal(b *testing.B) {
	for i := 0; i < b.N; i++ {
		entry := &S{data: Seal("messages.sendMessage", []byte("0123456789abcdef"))}
		if entry.String() != "messages.sendMessage" {
			b.Fatal("mismatch")
		}
	}
}

func BenchmarkLiteralCompare(b *testing.B) {
	for i := 0; i < b.N; i++ {
		if "messages.sendMessage" == "" {
			b.Fatal("impossible")
		}
	}
}

package typed_test

import (
	"testing"

	"github.com/i-execute/GTG/internal/tlgen"
	"github.com/i-execute/GTG/telegram/typed"
	"github.com/i-execute/GTG/telegram/typed/base00"
	"github.com/i-execute/GTG/telegram/typed/hot"
	"github.com/i-execute/GTG/telegram/typed/updates"
)

func benchmarkPayloads(b *testing.B) (*typed.Registry, map[string][]byte) {
	b.Helper()
	registry, err := typed.NewRegistry(typed.Limits{})
	if err != nil {
		b.Fatal(err)
	}
	values := map[string]typed.Value{
		"Message":           &hot.ConstructorMessage_7600B9D3{FId18: 7, FPeerId22: &base00.ConstructorPeerUser_59511722{FUserId1: 9}, FDate29: 11, FMessage30: []byte("benchmark")},
		"Updates":           &hot.ConstructorUpdates_74AE4240{FUpdates1: []typed.Value{}, FUsers2: []typed.Value{}, FChats3: []typed.Value{}, FDate4: 13, FSeq5: 17},
		"UpdatesDifference": &hot.ConstructorUpdatesDifference_00F49CA0{FNewMessages1: []typed.Value{}, FNewEncryptedMessages2: []typed.Value{}, FOtherUpdates3: []typed.Value{}, FChats4: []typed.Value{}, FUsers5: []typed.Value{}, FState6: &updates.ConstructorUpdatesState_A56C2A3E{}},
		"MessagesHistory":   &hot.ConstructorMessagesMessages_1D73E7EA{FMessages1: []typed.Value{}, FTopics2: []typed.Value{}, FChats3: []typed.Value{}, FUsers4: []typed.Value{}},
	}
	result := make(map[string][]byte, len(values))
	for name, value := range values {
		data, err := registry.EncodeAppend(make([]byte, 0, 256), value)
		if err != nil {
			b.Fatal(err)
		}
		result[name] = data
	}
	return registry, result
}

func BenchmarkCodecBorrowed(b *testing.B) {
	registry, payloads := benchmarkPayloads(b)
	for name, data := range payloads {
		b.Run(name+"/typed", func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(data)))
			for index := 0; index < b.N; index++ {
				if _, err := registry.DecodeBorrowed(data); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkCodecDynamicBorrowed(b *testing.B) {
	schema := tlgen.Schema()
	_, payloads := benchmarkPayloads(b)
	for name, data := range payloads {
		b.Run(name+"/dynamic", func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(data)))
			for index := 0; index < b.N; index++ {
				if _, unknown, err := schema.DecodeZeroCopy(data); err != nil || unknown != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

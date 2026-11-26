package core

import (
	"fmt"
	"testing"
)

func BenchmarkIGEVariedKernelDispatch(b *testing.B) {
	for _, size := range []int{4096, 65536} {
		for _, count := range []int{2, 4, 6, 8} {
			for _, decrypt := range []bool{false, true} {
				operation := "Encrypt"
				if decrypt {
					operation = "Decrypt"
				}
				b.Run(fmt.Sprintf("%s/%s/x%d/%dB", operation, Kernel(), count, size), func(b *testing.B) {
					streams := benchmarkIGEVariedStreams(b, count, size, decrypt)
					b.SetBytes(int64(count * size))
					b.ReportAllocs()
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						var err error
						if decrypt {
							err = DecryptBatchVaried(streams)
						} else {
							err = EncryptBatchVaried(streams)
						}
						if err != nil {
							b.Fatal(err)
						}
					}
				})
			}
		}
	}
}

func benchmarkIGEVariedStreams(b *testing.B, count, size int, decrypt bool) []IGEKeyStream {
	b.Helper()
	streams := make([]IGEKeyStream, count)
	for i := range streams {
		key := makePattern(32, byte(17+i))
		iv := makePattern(32, byte(37+i))
		engine, err := NewIGE(key)
		if err != nil {
			b.Fatal(err)
		}
		plain := makePattern(size, byte(57+i))
		src := plain
		if decrypt {
			src = make([]byte, size)
			if err := engine.Encrypt(src, plain, iv); err != nil {
				b.Fatal(err)
			}
		}
		streams[i] = IGEKeyStream{IGE: engine, Src: src, Dst: make([]byte, size), IV: iv}
	}
	return streams
}

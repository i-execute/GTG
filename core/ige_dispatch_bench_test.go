package core

import (
	"fmt"
	"testing"
)

func BenchmarkIGEKernelDispatch(b *testing.B) {
	for _, size := range []int{16, 4096, 65536, 1024 * 1024} {
		for _, decrypt := range []bool{false, true} {
			name := "Encrypt"
			if decrypt {
				name = "Decrypt"
			}
			b.Run(fmt.Sprintf("%s/%s/%dB", name, Kernel(), size), func(b *testing.B) {
				key := makePattern(32, 7)
				iv := makePattern(32, 13)
				plain := makePattern(size, 23)
				engine, err := NewIGE(key)
				if err != nil {
					b.Fatal(err)
				}
				defer engine.Destroy()
				input := plain
				if decrypt {
					input = make([]byte, size)
					if err := engine.Encrypt(input, plain, iv); err != nil {
						b.Fatal(err)
					}
				}
				output := make([]byte, size)
				b.SetBytes(int64(size))
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					var err error
					if decrypt {
						err = engine.Decrypt(output, input, iv)
					} else {
						err = engine.Encrypt(output, input, iv)
					}
					if err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}

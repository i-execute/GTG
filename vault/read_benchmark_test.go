package vault_test

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/i-execute/GTG/vault"
)

func BenchmarkOwnedGet(b *testing.B) {
	for _, n := range []int{32, 256, 16384} {
		b.Run(fmt.Sprintf("%d", n), func(b *testing.B) {
			v := vault.New()
			defer v.Destroy()
			if err := v.Put("fixture", make([]byte, n)); err != nil {
				b.Fatal(err)
			}
			b.SetBytes(int64(n))
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				s, err := v.Get("fixture")
				if err != nil {
					b.Fatal(err)
				}
				s.Destroy()
			}
		})
	}
}
func TestGetOwnsItsCopyAfterVaultChanges(t *testing.T) {
	v := vault.New()
	defer v.Destroy()
	if err := v.Put("example", []byte("original fixture")); err != nil {
		t.Fatal(err)
	}
	first, err := v.Get("example")
	if err != nil {
		t.Fatal(err)
	}
	defer first.Destroy()
	if err := v.Put("example", []byte("different fixture")); err != nil {
		t.Fatal(err)
	}
	second, err := v.Get("example")
	if err != nil {
		t.Fatal(err)
	}
	defer second.Destroy()
	if err := v.Delete("example"); err != nil {
		t.Fatal(err)
	}
	v.Destroy()
	s1, err := first.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	defer clear(s1)
	s2, err := second.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	defer clear(s2)
	if !bytes.Equal(s1, []byte("original fixture")) || !bytes.Equal(s2, []byte("different fixture")) {
		t.Fatal("retrieved secret was invalidated when the vault changed")
	}
}

package botapi

import (
	"bytes"
	"errors"
	"testing"
)

func TestNestedUploadReserveBoundaries(t *testing.T) {
	data := make([]byte, 1<<20)
	upload := func(n int) namedUpload {
		return namedUpload{"0", Upload{Name: "a.bin", ContentType: "application/octet-stream", Data: data[:n]}}
	}
	repeated := make([]namedUpload, 33)
	for i := range repeated {
		repeated[i] = upload(2048)
	}
	invalidName := upload(32768)
	invalidName.file.Name = "bad\nname"
	invalidType := upload(32768)
	invalidType.file.ContentType = "bad\r\ntype"
	for _, tc := range []struct {
		name           string
		files          []namedUpload
		written, limit int
		reserved       bool
	}{
		{"one", []namedUpload{upload(65536)}, 0, 1 << 20, false}, {"small", []namedUpload{upload(3), upload(4)}, 0, 1 << 20, false},
		{"two", []namedUpload{upload(32768), upload(32768)}, 42, 1 << 20, true},
		{"total-over-cap", []namedUpload{upload(1 << 20), upload(1)}, 0, 2 << 20, false},
		{"metadata-too-large", []namedUpload{upload(32768), upload(32768)}, 9 << 10, 1 << 20, false},
		{"allowance-smaller-than-hint", []namedUpload{upload(32768), upload(32768)}, 500, 65536, false},
		{"too-many-parts", repeated, 0, 1 << 20, false},
		{"invalid-name", []namedUpload{upload(32768), invalidName}, 0, 1 << 20, false},
		{"invalid-type", []namedUpload{upload(32768), invalidType}, 0, 1 << 20, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := &boundedFormBuffer{limit: int64(tc.limit)}
			original := bytes.Repeat([]byte{0x41}, tc.written)
			_, _ = b.Write(original)
			oldCap := b.data.Cap()
			b.reserveFiles(tc.files)
			if (oldCap != b.data.Cap()) != tc.reserved || b.data.Len() != tc.written || !bytes.Equal(b.data.Bytes(), original) {
				t.Fatal("reserve changed body or unexpected allocation")
			}
		})
	}
}
func TestAlbumFinalLimitIncludesMetadataAfterReserve(t *testing.T) {
	data := make([]byte, 40<<10)
	f := Upload{Name: "a.txt", ContentType: "text/plain", Data: data}
	p := Params{"media": []Params{{"type": "document", "media": f}, {"type": "document", "media": f}}}
	c, e := New("test")
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	body, _, e := c.encode(p)
	if e != nil {
		t.Fatal(e)
	}
	for _, d := range []int{-1, 0, 1} {
		c, e := New("test", WithLimits(4096, 4096, int64(len(body)+d)))
		if e != nil {
			t.Fatal(e)
		}
		got, _, e := c.encode(p)
		_ = c.Close()
		if d < 0 {
			if !errors.Is(e, ErrLimit) || got != nil {
				t.Fatal("last-byte limit", e)
			}
		} else if e != nil || len(got) != len(body) {
			t.Fatal("wrong size", len(got), len(body), e)
		}
	}
}

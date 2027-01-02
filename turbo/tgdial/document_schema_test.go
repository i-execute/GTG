package tgdial

import (
	"bytes"
	"encoding/binary"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
	"testing"
)

func locationRegistry(t *testing.T, decl string) *tlpack.Registry {
	t.Helper()
	d, e := tl.ParseDeclarations(decl)
	if e != nil {
		t.Fatal(e)
	}
	r, e := tlpack.Compile(d)
	if e != nil {
		t.Fatal(e)
	}
	return r
}
func TestDocumentReferenceUsesSelectedRegistry(t *testing.T) {
	const fields = " id:long access_hash:long file_reference:bytes thumb_size:string = InputFileLocation;"
	a := locationRegistry(t, "inputDocumentFileLocation#12340001"+fields)
	b := locationRegistry(t, "inputDocumentFileLocation#12340002"+fields)
	ref := []byte{9, 8}
	for _, tc := range []struct {
		r  *tlpack.Registry
		id uint32
	}{{a, 0x12340001}, {b, 0x12340002}} {
		raw, e := DocumentRefWithRegistry(tc.r, 540, 31337, ref)
		if e != nil {
			t.Fatal(e)
		}
		if got := binary.LittleEndian.Uint32(raw); got != tc.id {
			t.Fatalf("id %x expected %x", got, tc.id)
		}
		obj, unknown, e := tlpack.DecodeWith(tc.r, raw, tlpack.DefaultLimits())
		if e != nil || obj == nil || unknown != nil {
			t.Fatal(obj, unknown, e)
		}
		f, _ := obj.Field("file_reference")
		got, ok := f.Bytes()
		if !ok || !bytes.Equal(got, ref) {
			t.Fatal(got)
		}
	}
}
func TestDocumentReferenceRefusesChangedContract(t *testing.T) {
	for _, decl := range []string{"inputDocumentFileLocation#12340003 id:long access_hash:long thumb_size:string = InputFileLocation;", "inputDocumentFileLocation#12340004 id:long access_hash:long file_reference:bytes thumb_size:string required:string = InputFileLocation;", "inputDocumentFileLocation#12340005 id:long access_hash:long file_reference:bytes thumb_size:string = OtherResult;"} {
		reg := locationRegistry(t, decl)
		if ref, e := DocumentRefWithRegistry(reg, 1, 2, []byte{3}); e == nil || ref != nil {
			t.Fatalf("%s produced %v", decl, ref)
		}
	}
}

func TestMediaObjectUsesSelectedNestedPlans(t *testing.T) {
	a := locationRegistry(t, "mediaLeaf#12341111 id:long = Leaf;\ninputMediaSample#12342222 child:Leaf = InputMedia;")
	dynamic := tl.Dynamic{Name: "inputMediaSample", Fields: map[string]any{"child": tl.Dynamic{Name: "mediaLeaf", Fields: map[string]any{"id": int64(7)}}}}
	obj, e := MediaObjectWithRegistry(a, dynamic)
	if e != nil {
		t.Fatal(e)
	}
	out, e := tlpack.Encode(obj)
	if e != nil {
		t.Fatal(e)
	}
	if binary.LittleEndian.Uint32(out) != 0x12342222 || binary.LittleEndian.Uint32(out[4:]) != 0x12341111 {
		t.Fatalf("wrong plan: %x", out)
	}
	builtin, e := MediaObject(UploadedFileFields(120, 1, "file.bin", "application/octet-stream", false))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = tlpack.Encode(builtin); e != nil {
		t.Fatalf("default media regression: %v", e)
	}
}

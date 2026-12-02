package typed

import "github.com/i-execute/GTG/tl"

func EncodeDynamicCall(schema *tl.Schema, name string, fields map[string]any) ([]byte, error) {
	return schema.Encode(tl.Dynamic{Name: name, Fields: fields})
}

func DecodeDynamicCall(schema *tl.Schema, data []byte, borrowed bool) (tl.Dynamic, *tl.Unknown, error) {
	if borrowed {
		return schema.DecodeZeroCopy(data)
	}
	return schema.Decode(data)
}

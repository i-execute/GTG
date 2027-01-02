package main

import (
	"fmt"
	"strings"
)

func writeObjectUnionDecoder(b *strings.Builder, value typeSpec, unions map[string]struct{}) {
	type column struct{ field, tag, union, fn string }
	var columns []column
	for _, f := range value.Fields {
		n := unionName(f.Type, unions)
		if n == "" {
			continue
		}
		fn := "decodeObjectUnion"
		if strings.HasPrefix(n, "[]") {
			fn = "decodeObjectUnions"
			n = strings.TrimPrefix(n, "[]")
		}
		columns = append(columns, column{goFieldName(f.Name), f.Name, n, fn})
	}
	if len(columns) == 0 {
		return
	}
	name := goName(value.Name)
	fmt.Fprintf(b, "func (v *%s) UnmarshalJSON(data []byte) error {\ntype plain %s\nin:=struct{ *plain\n", name, name)
	for _, f := range columns {
		fmt.Fprintf(b, "%s json.RawMessage `json:%q`\n", f.field, f.tag)
	}
	fmt.Fprintln(b, "}{plain:(*plain)(v)}; if err:=json.Unmarshal(data,&in);err!=nil{return err}")
	for _, f := range columns {
		expr := fmt.Sprintf("%s(in.%s,Decode%s)", f.fn, f.field, f.union)
		if f.union == "RichText" {
			decoder := "DecodeRichTextJSON"
			if f.fn == "decodeObjectUnions" {
				decoder = "decodeRichTextSequence"
			}
			expr = fmt.Sprintf("%s(in.%s)", decoder, f.field)
		}
		fmt.Fprintf(b, "if len(in.%s)>0 { decoded,err:=%s; if err!=nil{return err}; v.%s=decoded }\n", f.field, expr, f.field)
	}
	fmt.Fprint(b, "return nil\n}\n")
}

package tlpack

import "fmt"

type vectorRecord struct {
	object Object
	fields fieldMask
}

func newWireObject(plan *Plan) *Object {
	n := len(plan.ops)
	var rec *vectorRecord
	var fields []Value
	switch {
	case n == 0:
		rec = new(vectorRecord)
	case n <= 2:
		node := new(struct {
			rec    vectorRecord
			fields [2]Value
		})
		rec = &node.rec
		fields = node.fields[:n:n]
	case n <= 4:
		node := new(struct {
			rec    vectorRecord
			fields [4]Value
		})
		rec = &node.rec
		fields = node.fields[:n:n]
	case n <= 8:
		node := new(struct {
			rec    vectorRecord
			fields [8]Value
		})
		rec = &node.rec
		fields = node.fields[:n:n]
	case n <= 16:
		node := new(struct {
			rec    vectorRecord
			fields [16]Value
		})
		rec = &node.rec
		fields = node.fields[:n:n]
	case n <= 24:
		node := new(struct {
			rec    vectorRecord
			fields [24]Value
		})
		rec = &node.rec
		fields = node.fields[:n:n]
	default:
		rec = new(vectorRecord)
		fields = make([]Value, n)
	}
	rec.fields.values = fields
	rec.object = Object{plan: plan, fieldMask: &rec.fields}
	return &rec.object
}

// Native vectors often consist of many instances of the same constructor.
// Their transient handles and slots can share bounded slabs during encoding.
// A different member, scalar, or prepared object still takes its normal path.
func (b *anyBuilder) coerceMapVector(item *op, items []any, out []Value, depth int) (Value, error) {
	var known *Plan
	var rows []vectorRecord
	var slots []Value
	for i, raw := range items {
		row, isMap := raw.(map[string]any)
		if isMap {
			name, _ := row["_"].(string)
			if known == nil || known.Name != name {
				known, _ = b.reg.PlanByName(name)
			}
			if known != nil && item.acceptsBoxed(known) && len(known.ops) <= 32 {
				if len(rows) == 0 {
					n := min(len(items)-i, 256)
					rows = make([]vectorRecord, n)
				}
				n := len(known.ops)
				if len(slots) < n {
					slots = make([]Value, n*min(len(rows), 256))
				}
				r := &rows[0]
				rows = rows[1:]
				r.fields.values = slots[:n:n]
				slots = slots[n:]
				r.object = Object{plan: known, fieldMask: &r.fields}
				obj, e := b.buildPlanInto(known, row, depth+1, &r.object)
				if e != nil {
					return Value{}, fmt.Errorf("item %d: %w", i, e)
				}
				out[i] = VObject(obj)
				continue
			}
		}
		v, e := b.coerceOp(item, raw, depth+1)
		if e != nil {
			return Value{}, fmt.Errorf("item %d: %w", i, e)
		}
		out[i] = v
	}
	return VList(out), nil
}

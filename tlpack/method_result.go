package tlpack

import (
	"github.com/i-execute/GTG/tl"
)

// ResultType resolves generic query wrappers to the nested method's result.
// It rejects missing queries, constructors used as methods and cyclic objects.
func (o *Object) ResultType() (string, error) { return o.resultType(0) }

func (o *Object) resultType(depth int) (string, error) {
	if depth >= 64 {
		return "", ErrLimit
	}
	if o == nil || o.plan == nil || !o.plan.Function {
		return "", ErrCodec
	}
	result := o.plan.Result
	if len(o.plan.resultBindings) == 0 {
		return result, nil
	}
	var bindings map[string]string
	if len(o.plan.resultBindings) > 1 {
		bindings = make(map[string]string)
	}
	for _, i := range o.plan.resultBindings {
		op := &o.plan.ops[i]
		query, ok := o.slot(i).Object()
		if !ok {
			return "", ErrCodec
		}
		binding, err := query.resultType(depth + 1)
		if err != nil {
			return "", err
		}
		if prior, exists := bindings[op.typeExpr]; exists && prior != binding {
			return "", ErrCodec
		}
		if bindings != nil {
			bindings[op.typeExpr] = binding
		}
		result = tl.BindResult(result, op.typeExpr[1:], binding)
	}
	return result, nil
}

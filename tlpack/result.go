package tlpack

import "encoding/binary"

func DecodeResult(reg *Registry, data []byte, limits Limits, resultExpr string) (Value, *Unknown, error) {
	if reg == nil {
		return Value{}, nil, ErrRegistry
	}
	resultOp, err := parseTypeOp(reg, resultExpr)
	if err != nil {
		return Value{}, nil, err
	}
	// RPC errors replace any declared vector/object result. Only match when the
	// payload is at least 12 bytes so a 4-byte scalar int equal to rpc_error's
	// constructor ID is still decoded as an int.
	if resultOp.kind != opBoxed && len(data) >= 12 {
		if rpcErrPlan, ok := reg.PlanByName("rpc_error"); ok && binary.LittleEndian.Uint32(data[:4]) == rpcErrPlan.Constructor {
			if obj, unknown, decErr := DecodeWith(reg, data, limits); decErr == nil && unknown == nil {
				return VObject(obj), nil, nil
			}
		}
	}
	if resultOp.kind == opBoxed {
		obj, unknown, err := DecodeWith(reg, data, limits)
		if err != nil {
			return Value{}, nil, err
		}
		if unknown != nil {
			return Value{}, unknown, nil
		}
		plan := obj.Plan()
		if plan == nil || (resultExpr != "" && !resultOp.acceptsBoxed(plan) && plan.Name != "rpc_error") {
			return Value{}, nil, ErrCodec
		}
		return VObject(obj), nil, nil
	}
	limits, normalized := limits.normalized()
	if !normalized || len(data) > limits.MaxInput {
		return Value{}, nil, ErrLimit
	}
	in := decoder{data: data, limits: limits, reg: reg, root: data}
	value, err := in.decodeValue(&resultOp)
	if err != nil {
		return Value{}, nil, err
	}
	if in.remaining() != 0 {
		return Value{}, nil, ErrCodec
	}
	return value, nil, nil
}

package runtime

func entityAttributes(data []byte) (any, bool) {
	out := make([]any, 0, 2)
	for index := 1; index < len(data); {
		index = skipSpace(data, index)
		if index >= len(data) {
			return nil, false
		}
		if data[index] == ']' {
			return out, true
		}
		end, ok := scanValue(data, index)
		if !ok {
			return nil, false
		}
		raw := data[index:end]
		if raw[0] == '{' {
			v := make(map[string]any)
			visitObjectFields(raw, func(key, p []byte) {
				if v == nil {
					return
				}
				k, ok := attributeName(key)
				if !ok {
					v = nil
					return
				}
				value, ok := attributeValue(p, k, nil)
				if !ok {
					v = nil
					return
				}
				v[k] = value
			})
			if v == nil {
				return nil, false
			}
			out = append(out, v)
		} else {
			v, ok := attributeValue(raw, "", nil)
			if !ok {
				return nil, false
			}
			out = append(out, v)
		}
		index = skipSpace(data, end)
		if index < len(data) && data[index] == ',' {
			index++
		}
	}
	return nil, false
}

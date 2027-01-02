package tl

import "strings"

// BindResult replaces a generic variable in a TL result expression. Result
// expressions and bindings come from the accepted schema, never a method list.
func BindResult(expr, variable, binding string) string {
	if expr == variable {
		return binding
	}
	// Iterative parsing avoids recursion for untrusted schema expressions.
	start, end := 0, len(expr)
	for end-start >= 8 && (strings.HasPrefix(expr[start:end], "Vector<") || strings.HasPrefix(expr[start:end], "vector<")) && expr[end-1] == '>' {
		start += 7
		end--
	}
	if expr[start:end] == variable {
		return expr[:start] + binding + expr[end:]
	}
	return expr
}

// MethodResult resolves generic wrappers using the nested method's declared
// result. Cycles, missing query values and conflicting bindings are rejected.
func (s *Schema) MethodResult(request Dynamic) (string, error) {
	return s.methodResult(request, 0)
}

func (s *Schema) methodResult(request Dynamic, depth int) (string, error) {
	if depth >= 64 {
		return "", ErrLimit
	}
	decl, ok := s.declaration(request.Name)
	if !ok || !decl.Function {
		return "", ErrMethod
	}
	result := decl.Result
	bindings := make(map[string]string)
	for _, field := range decl.Fields {
		expr := field.Type
		if i := strings.IndexByte(expr, '?'); i >= 0 {
			expr = expr[i+1:]
		}
		if !strings.HasPrefix(expr, "!") || BindResult(decl.Result, expr[1:], "*") == decl.Result {
			continue
		}
		query, ok := request.Fields[field.Name].(Dynamic)
		if !ok {
			return "", ErrMethod
		}
		binding, err := s.methodResult(query, depth+1)
		if err != nil {
			return "", err
		}
		if prior, exists := bindings[expr]; exists && prior != binding {
			return "", ErrMethod
		}
		bindings[expr] = binding
		result = BindResult(result, expr[1:], binding)
	}
	return result, nil
}

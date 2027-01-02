package tltext

import "strings"

func vectorWord(text string) bool {
	return strings.HasPrefix(text, "Vector") || strings.HasPrefix(text, "vector")
}

func vectorApplication(text string) bool {
	return len(text) > 6 && vectorWord(text) && tlSpace(text[6])
}

func vectorCall(text string) bool {
	return len(text) > 6 && vectorWord(text) && (tlSpace(text[6]) || text[6] == '<')
}

func spaceIndex(s string, i int) int {
	for i < len(s) && tlSpace(s[i]) {
		i++
	}
	return i
}

func vectorTypeTerm(s string, i, depth int) (string, int, bool) {
	i = spaceIndex(s, i)
	if i >= len(s) || depth >= 64 {
		return "", i, false
	}
	if s[i] == '(' {
		t, end, ok := vectorTypeTerm(s, i+1, depth+1)
		end = spaceIndex(s, end)
		if !ok || end >= len(s) || s[end] != ')' {
			return "", end, false
		}
		return t, end + 1, true
	}
	start := i
	if s[i] == '%' || s[i] == '!' {
		i++
	}
	name := i
	for i < len(s) {
		c := s[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '.') {
			break
		}
		i++
	}
	if name == i {
		return "", i, false
	}
	t := s[start:i]
	if t != "Vector" && t != "vector" {
		return t, i, true
	}
	pos := spaceIndex(s, i)
	angle := pos < len(s) && s[pos] == '<'
	if !angle && pos == i {
		return "", i, false
	}
	if angle {
		pos++
	}
	sub, end, ok := vectorTypeTerm(s, pos, depth+1)
	if !ok {
		return "", end, false
	}
	if angle {
		end = spaceIndex(s, end)
		if end >= len(s) || s[end] != '>' {
			return "", end, false
		}
		end++
	}
	return t + "<" + sub + ">", end, true
}

func vectorForms(line string, eq, open int) (string, error) {
	right := strings.TrimSpace(strings.TrimSuffix(line[eq+1:], ";"))
	left := line[:eq]
	intrinsic := strings.HasPrefix(left, "vector#") || strings.HasPrefix(left, "vector ")
	result := !intrinsic && (vectorApplication(right) && right[spaceIndex(right, 6)] != '<' || strings.HasPrefix(right, "(") && vectorCall(strings.TrimSpace(right[1:])))
	if !result && (open < 0 || open >= eq) {
		return line, nil
	}
	var b strings.Builder
	from := 0
	for i := open; i >= 0 && i < eq; {
		j := i - 1
		for j >= 0 && tlSpace(left[j]) {
			j--
		}
		inner := spaceIndex(left, i+1)
		if j >= 0 && (left[j] == ':' || left[j] == '?') && vectorCall(left[inner:]) {
			typ, end, ok := vectorTypeTerm(left, i, 0)
			if !ok {
				return "", errFieldGroup
			}
			b.WriteString(left[from:i])
			b.WriteString(typ)
			from = end
			i = end
		} else {
			i++
		}
		next := strings.IndexByte(left[i:], '(')
		if next < 0 {
			break
		}
		i += next
	}
	if result {
		t, end, ok := vectorTypeTerm(right, 0, 0)
		if !ok || spaceIndex(right, end) != len(right) {
			return "", errFieldGroup
		}
		b.WriteString(line[from : eq+1])
		b.WriteByte(' ')
		b.WriteString(t)
		b.WriteByte(';')
	} else if from != 0 {
		b.WriteString(line[from:])
	} else {
		return line, nil
	}
	return b.String(), nil
}

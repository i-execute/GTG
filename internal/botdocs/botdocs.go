package botdocs

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
	"unicode"

	htmlnode "golang.org/x/net/html"
)

const SourceURL = "https://core.telegram.org/bots/api"
const maxSourceSize = 32 << 20

var ErrRejected = errors.New("bot api specification rejected")

func CheckRevision(candidate, current string) error {
	if candidate != current {
		const layout = "January 2, 2006"
		a, e1 := time.Parse(layout, candidate)
		b, e2 := time.Parse(layout, current)
		if e1 == nil && e2 == nil && a.Before(b) {
			return fmt.Errorf("%w: documentation revision %q predates %q", ErrRejected, candidate, current)
		}
	}
	return nil
}

type FieldSpec struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Optional bool   `json:"optional"`
	Variant  string `json:"variant,omitempty"`
}

type TypeSpec struct {
	Name     string      `json:"name"`
	Fields   []FieldSpec `json:"fields"`
	Variants []string    `json:"variants,omitempty"`
}

type MethodSpec struct {
	Name       string      `json:"name"`
	Parameters []FieldSpec `json:"parameters"`
}

type Spec struct {
	SourceURL string       `json:"source_url"`
	Digest    string       `json:"sha256"`
	Revision  string       `json:"revision"`
	Types     []TypeSpec   `json:"types"`
	Methods   []MethodSpec `json:"methods"`
}

func Fetch(ctx context.Context, client *http.Client, source string) (Spec, error) {
	body, err := Download(ctx, client, source)
	if err != nil {
		return Spec{}, err
	}
	return ParseOfficialPage(body)
}

func ReadSource(r io.Reader) ([]byte, error) {
	if r == nil {
		return nil, ErrRejected
	}
	body, err := io.ReadAll(io.LimitReader(r, maxSourceSize+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxSourceSize {
		return nil, fmt.Errorf("%w: official document exceeds size limit", ErrRejected)
	}
	return body, nil
}

func ParseOfficialPage(body []byte) (Spec, error) {
	if len(body) > maxSourceSize {
		return Spec{}, ErrRejected
	}
	tokenizer := htmlnode.NewTokenizer(bytes.NewReader(body))
	phase := 0
	for {
		kind := tokenizer.Next()
		if kind == htmlnode.ErrorToken {
			if err := tokenizer.Err(); err != io.EOF {
				return Spec{}, err
			}
			break
		}
		if kind != htmlnode.StartTagToken && kind != htmlnode.EndTagToken {
			continue
		}
		name, _ := tokenizer.TagName()
		expected := -1
		switch {
		case bytes.EqualFold(name, []byte("html")):
			if kind == htmlnode.StartTagToken {
				expected = 0
			} else {
				expected = 3
			}
		case bytes.EqualFold(name, []byte("body")):
			if kind == htmlnode.StartTagToken {
				expected = 1
			} else {
				expected = 2
			}
		}
		if expected >= 0 {
			if expected != phase {
				return Spec{}, fmt.Errorf("%w: invalid official HTML envelope", ErrRejected)
			}
			phase++
		}
	}
	if phase != 4 {
		return Spec{}, fmt.Errorf("%w: incomplete official HTML document", ErrRejected)
	}
	spec, err := Parse(body)
	if err != nil {
		return Spec{}, err
	}
	var user, update, getMe, sendMessage bool
	for _, t := range spec.Types {
		switch t.Name {
		case "User":
			user = true
		case "Update":
			update = true
		}
	}
	for _, m := range spec.Methods {
		switch m.Name {
		case "getMe":
			getMe = true
		case "sendMessage":
			sendMessage = true
		}
	}
	if !user || !update || !getMe || !sendMessage {
		return Spec{}, fmt.Errorf("%w: official document missing core Bot API declarations", ErrRejected)
	}
	return spec, nil
}

func Parse(body []byte) (Spec, error) {
	if len(body) > maxSourceSize {
		return Spec{}, ErrRejected
	}
	document, err := htmlnode.Parse(bytes.NewReader(body))
	if err != nil {
		return Spec{}, err
	}
	digest := sha256.Sum256(body)
	spec := Spec{SourceURL: SourceURL, Digest: hex.EncodeToString(digest[:])}
	currentName := ""
	candidates := map[string]bool{}
	var parseErr error
	var walk func(*htmlnode.Node)
	walk = func(node *htmlnode.Node) {
		if node.Type == htmlnode.ElementNode {
			switch node.Data {
			case "h1", "h2", "h3":
				currentName = ""
			case "h4":
				first := spec.Revision == ""
				name := anchorName(node)
				if spec.Revision == "" && name != "" {
					spec.Revision = nodeText(node)
				}
				currentName = ""
				if validName(name) {
					currentName = nodeText(node)
					if !validName(currentName) || !strings.EqualFold(name, currentName) {
						currentName = ""
						break
					}
					if !first {
						candidates[currentName] = false
					}
					if variants := unionVariants(node, currentName); len(variants) > 0 {
						spec.Types = append(spec.Types, TypeSpec{Name: currentName, Variants: variants})
						candidates[currentName] = true
					} else if kind := tablelessDeclaration(node, currentName); kind != "" {
						if kind == "method" {
							spec.Methods = append(spec.Methods, MethodSpec{Name: currentName})
						} else {
							spec.Types = append(spec.Types, TypeSpec{Name: currentName})
						}
						candidates[currentName] = true
					}
				}
			case "table":
				fields, method, recognized, err := parseTable(node)
				if err != nil && currentName != "" {
					parseErr = err
					break
				}
				if !recognized || currentName == "" {
					break
				}
				candidates[currentName] = true
				if method {
					spec.Methods = append(spec.Methods, MethodSpec{Name: currentName, Parameters: fields})
				} else {
					spec.Types = append(spec.Types, TypeSpec{Name: currentName, Fields: fields})
				}
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(document)
	if parseErr != nil {
		return Spec{}, parseErr
	}
	for name, found := range candidates {
		if !found {
			return Spec{}, fmt.Errorf("%w: unrecognized schema section %q", ErrRejected, name)
		}
	}
	normalize(&spec)
	if err := Validate(spec); err != nil {
		return Spec{}, err
	}
	return spec, nil
}

func normalize(spec *Spec) {
	sort.Slice(spec.Types, func(i, j int) bool { return spec.Types[i].Name < spec.Types[j].Name })
	sort.Slice(spec.Methods, func(i, j int) bool { return spec.Methods[i].Name < spec.Methods[j].Name })
	for index := range spec.Types {
		sort.Slice(spec.Types[index].Fields, func(i, j int) bool { return spec.Types[index].Fields[i].Name < spec.Types[index].Fields[j].Name })
	}
	for index := range spec.Methods {
		sort.Slice(spec.Methods[index].Parameters, func(i, j int) bool {
			return spec.Methods[index].Parameters[i].Name < spec.Methods[index].Parameters[j].Name
		})
	}
}

func symbolName(s string) bool {
	if s == "" || len(s) > 128 {
		return false
	}
	for i := range len(s) {
		c := s[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_' || (i > 0 && c >= '0' && c <= '9') {
			continue
		}
		return false
	}
	return true
}

func validateMembers(members []FieldSpec) bool {
	seen := make(map[string]bool, len(members))
	for _, field := range members {
		if !symbolName(field.Name) || strings.TrimSpace(field.Type) == "" || seen[field.Name] {
			return false
		}
		seen[field.Name] = true
	}
	return true
}

func Validate(spec Spec) error {
	if spec.SourceURL != SourceURL || len(spec.Digest) != 64 || strings.TrimSpace(spec.Revision) == "" || len(spec.Types) == 0 || len(spec.Methods) == 0 {
		return ErrRejected
	}
	if _, err := hex.DecodeString(spec.Digest); err != nil {
		return ErrRejected
	}
	types := make(map[string]bool, len(spec.Types))
	for _, v := range spec.Types {
		if !symbolName(v.Name) || types[v.Name] || !validateMembers(v.Fields) {
			return fmt.Errorf("%w: invalid or duplicate type/field", ErrRejected)
		}
		types[v.Name] = true
	}
	for _, v := range spec.Types {
		seen := make(map[string]bool, len(v.Variants))
		for _, variant := range v.Variants {
			if !types[variant] || seen[variant] || v.Name == variant {
				return fmt.Errorf("%w: unknown or duplicate variant", ErrRejected)
			}
			seen[variant] = true
		}
	}
	methods := make(map[string]bool, len(spec.Methods))
	for _, v := range spec.Methods {
		if !symbolName(v.Name) || methods[v.Name] || !validateMembers(v.Parameters) {
			return fmt.Errorf("%w: invalid or duplicate method/parameter", ErrRejected)
		}
		methods[v.Name] = true
	}
	return nil
}

func parseTable(node *htmlnode.Node) ([]FieldSpec, bool, bool, error) {
	rows := descendants(node, "tr")
	if len(rows) == 0 {
		return nil, false, false, nil
	}
	head := cells(rows[0])
	if len(head) == 0 {
		return nil, false, false, nil
	}
	method := strings.EqualFold(head[0], "parameter")
	field := strings.EqualFold(head[0], "field")
	if !method && !field {
		return nil, false, false, nil
	}
	if len(rows) < 2 {
		return nil, false, true, errors.New("bot api table has no rows")
	}
	if field && (len(head) != 3 || !strings.EqualFold(head[1], "type") || !strings.EqualFold(head[2], "description")) {
		return nil, false, true, errors.New("bot api field table header rejected")
	}
	if method && (len(head) != 4 || !strings.EqualFold(head[1], "type") || !strings.EqualFold(head[2], "required") || !strings.EqualFold(head[3], "description")) {
		return nil, false, true, errors.New("bot api parameter table header rejected")
	}
	fields := make([]FieldSpec, 0, len(rows)-1)
	for _, row := range rows[1:] {
		value := cells(row)
		if len(value) != len(head) || !validName(value[0]) || value[1] == "" {
			return nil, false, true, errors.New("bot api table row rejected")
		}
		optional := !method && strings.Contains(strings.ToLower(value[2]), "optional")
		if method {
			optional = strings.EqualFold(value[2], "optional")
		}
		variant := ""
		if (value[0] == "type" || value[0] == "source" || value[0] == "status") && value[1] == "String" {
			variant = variantFromDescription(value[len(value)-1])
		} else if !method && value[0] == "date" && value[1] == "Integer" {
			description := strings.ToLower(strings.TrimSpace(value[len(value)-1]))
			if strings.HasPrefix(description, "always 0.") {
				variant = "0"
			} else if strings.Contains(description, "it is always a positive number") {
				variant = ">0"
			}
		}
		fields = append(fields, FieldSpec{Name: value[0], Type: value[1], Optional: optional, Variant: variant})
	}
	return fields, method, true, nil
}

func variantFromDescription(value string) string {
	lower := strings.ToLower(value)
	for _, marker := range []string{"must be ", "always ", "is always "} {
		index := strings.Index(lower, marker)
		if index < 0 {
			continue
		}
		rest := strings.TrimSpace(value[index+len(marker):])
		sentence, _, _ := strings.Cut(rest, ". ")
		candidate := strings.Trim(strings.TrimSpace(sentence), "`\"'“”.,;:()")
		if candidate == "" || strings.IndexFunc(candidate, func(c rune) bool {
			return c != '_' && c != '-' && !unicode.IsLetter(c) && !unicode.IsDigit(c)
		}) >= 0 {
			continue
		}
		return candidate
	}
	return ""
}

func descendants(node *htmlnode.Node, tag string) []*htmlnode.Node {
	var result []*htmlnode.Node
	var walk func(*htmlnode.Node)
	walk = func(value *htmlnode.Node) {
		if value != node && value.Type == htmlnode.ElementNode && value.Data == tag {
			result = append(result, value)
		}
		for child := value.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(node)
	return result
}

func cells(node *htmlnode.Node) []string {
	var result []string
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if child.Type == htmlnode.ElementNode && (child.Data == "td" || child.Data == "th") {
			result = append(result, nodeText(child))
		}
	}
	return result
}

func tablelessDeclaration(h *htmlnode.Node, name string) string {
	var description string
	for n := h.NextSibling; n != nil; n = n.NextSibling {
		if n.Type != htmlnode.ElementNode {
			continue
		}
		if n.Data == "h1" || n.Data == "h2" || n.Data == "h3" || n.Data == "h4" {
			break
		}
		if n.Data == "table" || len(descendants(n, "table")) != 0 {
			return ""
		}
		if n.Data == "p" && description == "" {
			description = strings.ToLower(nodeText(n))
		}
	}
	if name[0] >= 'a' && name[0] <= 'z' && strings.Contains(description, "requires no parameters") {
		return "method"
	}
	if name[0] >= 'A' && name[0] <= 'Z' && (strings.Contains(description, "currently holds no information") || (name == "InputFile" && strings.Contains(description, "multipart/form-data"))) {
		return "type"
	}
	return ""
}

func unionVariants(node *htmlnode.Node, name string) []string {
	if name == "" || !unicode.IsUpper([]rune(name)[0]) {
		return nil
	}
	var result []string
	for sibling := node.NextSibling; sibling != nil; sibling = sibling.NextSibling {
		if sibling.Type != htmlnode.ElementNode {
			continue
		}
		if sibling.Data == "h3" || sibling.Data == "h4" {
			break
		}
		if sibling.Data != "ul" {
			continue
		}
		for child := sibling.FirstChild; child != nil; child = child.NextSibling {
			if child.Type != htmlnode.ElementNode || child.Data != "li" {
				continue
			}
			for item := child.FirstChild; item != nil; item = item.NextSibling {
				if item.Type != htmlnode.ElementNode || item.Data != "a" {
					continue
				}
				value := nodeText(item)
				if validName(value) && unicode.IsUpper([]rune(value)[0]) {
					result = append(result, value)
				}
			}
		}
	}
	if len(result) < 2 {
		return nil
	}
	sort.Strings(result)
	return result
}

func anchorName(node *htmlnode.Node) string {
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if child.Type != htmlnode.ElementNode || child.Data != "a" {
			continue
		}
		for _, attribute := range child.Attr {
			if attribute.Key == "name" {
				return attribute.Val
			}
		}
	}
	return ""
}

func nodeText(node *htmlnode.Node) string {
	var builder strings.Builder
	var walk func(*htmlnode.Node)
	walk = func(value *htmlnode.Node) {
		if value.Type == htmlnode.TextNode {
			builder.WriteString(value.Data)
		}
		for child := value.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(node)
	return strings.Join(strings.Fields(html.UnescapeString(builder.String())), " ")
}

func validName(value string) bool {
	if value == "" {
		return false
	}
	for _, letter := range value {
		if !unicode.IsLetter(letter) && !unicode.IsDigit(letter) && letter != '_' && letter != '.' {
			return false
		}
	}
	return true
}

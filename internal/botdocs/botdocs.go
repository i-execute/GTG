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
	"unicode"

	htmlnode "golang.org/x/net/html"
)

const SourceURL = "https://core.telegram.org/bots/api"

var ErrRejected = errors.New("bot api specification rejected")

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
	if client == nil {
		client = http.DefaultClient
	}
	if source == "" {
		source = SourceURL
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
	if err != nil {
		return Spec{}, err
	}
	response, err := client.Do(request)
	if err != nil {
		return Spec{}, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return Spec{}, fmt.Errorf("botdocs: %s: %s", source, response.Status)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 32<<20))
	if err != nil {
		return Spec{}, err
	}
	return Parse(body)
}

func Parse(body []byte) (Spec, error) {
	document, err := htmlnode.Parse(bytes.NewReader(body))
	if err != nil {
		return Spec{}, err
	}
	digest := sha256.Sum256(body)
	spec := Spec{SourceURL: SourceURL, Digest: hex.EncodeToString(digest[:])}
	currentName := ""
	var parseErr error
	var walk func(*htmlnode.Node)
	walk = func(node *htmlnode.Node) {
		if node.Type == htmlnode.ElementNode {
			switch node.Data {
			case "h4":
				name := anchorName(node)
				if spec.Revision == "" && name != "" {
					spec.Revision = nodeText(node)
				}
				currentName = ""
				if validName(name) {
					currentName = nodeText(node)
					if variants := unionVariants(node, currentName); len(variants) != 0 {
						spec.Types = append(spec.Types, TypeSpec{Name: currentName, Variants: variants})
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

func Validate(spec Spec) error {
	if spec.SourceURL != SourceURL || len(spec.Digest) != 64 || spec.Revision == "" || len(spec.Types) == 0 || len(spec.Methods) == 0 {
		return ErrRejected
	}
	seen := make(map[string]struct{})
	for _, value := range spec.Types {
		if !validName(value.Name) {
			return errors.New("bot api type rejected")
		}
		if _, exists := seen[value.Name]; exists {
			return errors.New("bot api duplicate type")
		}
		seen[value.Name] = struct{}{}
	}
	seen = make(map[string]struct{})
	for _, value := range spec.Methods {
		if !validName(value.Name) {
			return errors.New("bot api method rejected")
		}
		if _, exists := seen[value.Name]; exists {
			return errors.New("bot api duplicate method")
		}
		seen[value.Name] = struct{}{}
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
		if value[0] == "type" && value[1] == "String" {
			variant = variantFromDescription(value[len(value)-1])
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
		if rest == "" {
			continue
		}
		candidate := strings.Fields(rest)[0]
		candidate = strings.Trim(candidate, "`\"'“”.,;:()")
		if candidate != "" {
			return candidate
		}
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

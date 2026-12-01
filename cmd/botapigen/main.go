package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	htmlnode "golang.org/x/net/html"
)

const sourceURL = "https://core.telegram.org/bots/api"

type fieldSpec struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Optional bool   `json:"optional"`
}

type typeSpec struct {
	Name   string      `json:"name"`
	Fields []fieldSpec `json:"fields"`
}

type methodSpec struct {
	Name       string      `json:"name"`
	Parameters []fieldSpec `json:"parameters"`
}

type specification struct {
	SourceURL string       `json:"source_url"`
	Digest    string       `json:"sha256"`
	Revision  string       `json:"revision"`
	Types     []typeSpec   `json:"types"`
	Methods   []methodSpec `json:"methods"`
}

func main() {
	var fetch bool
	var input string
	var output string
	var generated string
	flag.BoolVar(&fetch, "fetch", false, "")
	flag.StringVar(&input, "input", "botapi/spec.json", "")
	flag.StringVar(&output, "output", "botapi/spec.json", "")
	flag.StringVar(&generated, "generated", "botapi/catalog_generated.go", "")
	flag.Parse()
	if fetch {
		if err := fetchSpec(output); err != nil {
			fail(err)
		}
		input = output
	}
	data, err := os.ReadFile(input)
	if err != nil {
		fail(err)
	}
	var spec specification
	if err := json.Unmarshal(data, &spec); err != nil {
		fail(err)
	}
	if err := validate(spec); err != nil {
		fail(err)
	}
	generatedData, err := render(spec)
	if err != nil {
		fail(err)
	}
	if err := writeFile(generated, generatedData); err != nil {
		fail(err)
	}
	lock, err := json.MarshalIndent(struct {
		SourceURL string `json:"source_url"`
		Digest    string `json:"sha256"`
		Revision  string `json:"revision"`
	}{spec.SourceURL, spec.Digest, spec.Revision}, "", "  ")
	if err != nil {
		fail(err)
	}
	if err := writeFile(filepath.Join(filepath.Dir(generated), "botapi.lock.json"), append(lock, '\n')); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func fetchSpec(path string) error {
	request, err := http.NewRequest(http.MethodGet, sourceURL, nil)
	if err != nil {
		return err
	}
	request.Header.Set("User-Agent", "GTG-botapi-generator/1.0")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return errors.New("bot api source status rejected")
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 16<<20))
	if err != nil {
		return err
	}
	spec, err := parse(body)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(spec, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(path, append(data, '\n'))
}

func parse(body []byte) (specification, error) {
	document, err := htmlnode.Parse(bytes.NewReader(body))
	if err != nil {
		return specification{}, err
	}
	digest := sha256.Sum256(body)
	spec := specification{SourceURL: sourceURL, Digest: hex.EncodeToString(digest[:])}
	currentName := ""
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
				}
			case "table":
				fields, method, ok := parseTable(node)
				if !ok || currentName == "" {
					break
				}
				if method {
					spec.Methods = append(spec.Methods, methodSpec{Name: currentName, Parameters: fields})
				} else {
					spec.Types = append(spec.Types, typeSpec{Name: currentName, Fields: fields})
				}
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(document)
	normalize(&spec)
	if err := validate(spec); err != nil {
		return specification{}, err
	}
	return spec, nil
}

func normalize(spec *specification) {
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

func validate(spec specification) error {
	if spec.SourceURL != sourceURL || len(spec.Digest) != 64 || spec.Revision == "" || len(spec.Types) == 0 || len(spec.Methods) == 0 {
		return errors.New("bot api specification rejected")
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

func parseTable(node *htmlnode.Node) ([]fieldSpec, bool, bool) {
	rows := descendants(node, "tr")
	if len(rows) < 2 {
		return nil, false, false
	}
	head := cells(rows[0])
	if len(head) < 2 {
		return nil, false, false
	}
	method := strings.EqualFold(head[0], "parameter")
	if !method && !strings.EqualFold(head[0], "field") {
		return nil, false, false
	}
	fields := make([]fieldSpec, 0, len(rows)-1)
	for _, row := range rows[1:] {
		value := cells(row)
		if len(value) < 2 || !validName(value[0]) {
			continue
		}
		optional := len(value) > 2 && strings.Contains(strings.ToLower(value[2]), "optional")
		fields = append(fields, fieldSpec{Name: value[0], Type: value[1], Optional: optional})
	}
	return fields, method, true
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

func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	temporary := path + ".tmp"
	if err := os.WriteFile(temporary, data, 0o644); err != nil {
		return err
	}
	return os.Rename(temporary, path)
}

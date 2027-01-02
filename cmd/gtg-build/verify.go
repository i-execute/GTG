package main

import (
	"bytes"
	"fmt"
	"os"
	"regexp"
	"strconv"

	"github.com/i-execute/GTG/schema"
)

var defaultMarkers = []string{
	"invokeWithLayer",
	"initConnection",
	"149.154.175.50",
	"149.154.167.51",
	"149.154.175.100",
	"149.154.167.91",
	"91.108.56.130",
}

var hardenedMarkers = []string{
	"github.com/i-execute/GTG",
	"i-execute/GTG",
}

type finding struct {
	name string
}

func collectMarkers(hardened bool) []string {
	seen := map[string]bool{}
	var out []string
	add := func(name string) {
		if name != "" && !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	for _, name := range schema.BuiltinSchema().Names() {
		if bytes.ContainsRune([]byte(name), '.') {
			add(name)
		}
	}
	for _, name := range defaultMarkers {
		add(name)
	}
	if hardened {
		for _, name := range hardenedMarkers {
			add(name)
		}
	}
	return out
}

func containsIdentifier(data []byte, marker string) bool {
	needle := []byte(marker)
	offset := 0
	for {
		index := bytes.Index(data[offset:], needle)
		if index < 0 {
			return false
		}
		position := offset + index
		beforeOK := position == 0 || !isIdentifierByte(data[position-1])
		after := position + len(needle)
		afterOK := after >= len(data) || !isIdentifierByte(data[after])
		if beforeOK && afterOK {
			return true
		}
		offset = position + 1
	}
}

func isIdentifierByte(value byte) bool {
	return value == '_' ||
		(value >= '0' && value <= '9') ||
		(value >= 'a' && value <= 'z') ||
		(value >= 'A' && value <= 'Z')
}

func scanBinary(path string, markers []string, layer int) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return []string{"read-error: " + err.Error()}
	}
	var found []string
	for _, marker := range markers {
		if containsIdentifier(data, marker) {
			found = append(found, marker)
		}
	}
	if layer > 0 {
		pattern := regexp.MustCompile(`(?i)layer[^0-9]` + strconv.Itoa(layer))
		if pattern.Match(data) {
			found = append(found, "layer:"+strconv.Itoa(layer))
		}
	}
	return found
}

func runVerify(path string, hardened bool) int {
	markers := collectMarkers(hardened)
	layer := schema.BuiltinLayer()
	found := scanBinary(path, markers, layer)
	profile := "default"
	if hardened {
		profile = "hardened"
	}
	if len(found) == 0 {
		fmt.Printf("verify %s (%s): pass\n", path, profile)
		return 0
	}
	fmt.Printf("verify %s (%s): FAIL\n", path, profile)
	for _, name := range found {
		fmt.Printf("marker found: %s\n", name)
	}
	return 1
}

package tlparse

import (
	"errors"
	"strconv"
	"strings"
)

var ErrLayer = errors.New("gtg: invalid MTProto layer source")

func Layer(source []byte) (int, error) {
	for _, line := range strings.Split(string(source), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "//") {
			continue
		}
		index := strings.Index(line, "MTPROTO_LAYER")
		if index < 0 || !layerBoundary(line, index, index+len("MTPROTO_LAYER")) {
			continue
		}
		value := strings.TrimSpace(line[index+len("MTPROTO_LAYER"):])
		value = strings.TrimSpace(strings.TrimPrefix(value, "="))
		end := 0
		for end < len(value) && value[end] >= '0' && value[end] <= '9' {
			end++
		}
		if end == 0 {
			return 0, ErrLayer
		}
		tail := strings.TrimSpace(value[end:])
		if tail != "" && !strings.HasPrefix(tail, ";") && !strings.HasPrefix(tail, "//") {
			return 0, ErrLayer
		}
		layer, err := strconv.Atoi(value[:end])
		if err != nil || layer <= 0 {
			return 0, ErrLayer
		}
		return layer, nil
	}
	return 0, ErrLayer
}

func layerBoundary(line string, start, end int) bool {
	left := start == 0 || !identifierByte(line[start-1])
	right := end == len(line) || !identifierByte(line[end])
	return left && right
}

func identifierByte(value byte) bool {
	return value >= 'a' && value <= 'z' || value >= 'A' && value <= 'Z' || value >= '0' && value <= '9' || value == '_'
}

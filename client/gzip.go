package client

import (
	"bytes"
	"compress/gzip"
	"io"
)

const maxGzipResult = 16 << 20
const maxGzipWork = 32 << 20
const maxGzipDepth = 16

func unpackGzip(data []byte) ([]byte, error) {
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	plain, err := io.ReadAll(io.LimitReader(reader, maxGzipResult+1))
	if err != nil {
		clear(plain)
		return nil, err
	}
	if len(plain) > maxGzipResult {
		clear(plain)
		return nil, ErrReceiveLimit
	}
	return plain, nil
}

func canBeResultWrapper(data []byte, expect string) bool {
	if len(data) < 4 {
		return false
	}
	switch expect {
	case "int":
		return len(data) != 4
	case "long", "double":
		return len(data) != 8
	default:
		return true
	}
}

// Iterative unwrapping releases each previous scratch buffer. Recursive gzip
// results must not retain an unbounded chain of large decompressed buffers.
// The caller clears scratch after decoding/copying the returned payload.
func unwrapGzipResult(data []byte, constructor uint32, expect string) (payload, scratch []byte, err error) {
	remaining := maxGzipWork
	for depth := 0; canBeResultWrapper(data, expect) && binaryLittle(data) == constructor; depth++ {
		if depth >= maxGzipDepth || remaining <= 0 {
			clear(scratch)
			return nil, nil, ErrReceiveLimit
		}
		packed, err := tlBytes(data[4:])
		if err != nil {
			clear(scratch)
			return nil, nil, err
		}
		plain, err := unpackGzip(packed)
		clear(packed)
		clear(scratch)
		if err != nil {
			return nil, nil, err
		}
		if len(plain) > remaining {
			clear(plain)
			return nil, nil, ErrReceiveLimit
		}
		remaining -= len(plain)
		scratch, data = plain, plain
	}
	return data, scratch, nil
}

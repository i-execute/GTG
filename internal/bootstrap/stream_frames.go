package bootstrap

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"errors"
	"io"
)

var ErrReceiveLimit = errors.New("gtg: decoded receive frame exceeds resource limit")

const maxFrameDecodedBytes = 32 << 20

type streamMessage struct {
	body    []byte
	id      uint64
	content bool
}

func clearIncoming(messages []streamMessage) {
	for _, m := range messages {
		releaseBytes(m.body)
	}
}

func splitStreamMessages(body []byte, id uint64, seq uint32, depth int) ([]streamMessage, error) {
	remaining := maxFrameDecodedBytes
	return splitStreamBudget(body, id, seq, depth, &remaining)
}

func splitStreamBudget(body []byte, id uint64, seq uint32, depth int, remaining *int) ([]streamMessage, error) {
	if depth > 16 || len(body) < 4 || len(body)&3 != 0 {
		return nil, ErrEncrypted
	}
	ctor := binary.LittleEndian.Uint32(body)
	if ctor == constructorGzipPacked {
		if *remaining <= 0 {
			return nil, ErrReceiveLimit
		}
		in := decoder{data: body[4:]}
		packed, err := in.bytes(1 << 20)
		if err != nil || in.remaining() != 0 {
			clear(packed)
			return nil, ErrEncrypted
		}
		defer clear(packed)
		reader, err := gzip.NewReader(bytes.NewReader(packed))
		if err != nil {
			return nil, err
		}
		limit := min(1<<20, *remaining)
		plain, err := io.ReadAll(io.LimitReader(reader, int64(limit)+1))
		_ = reader.Close()
		defer clear(plain)
		if len(plain) > limit {
			return nil, ErrReceiveLimit
		}
		if err != nil {
			return nil, ErrEncrypted
		}
		*remaining -= len(plain)
		return splitStreamBudget(plain, id, seq, depth+1, remaining)
	}
	if ctor != constructorMessageContainer {
		if len(body) > *remaining {
			return nil, ErrReceiveLimit
		}
		*remaining -= len(body)
		copyBody := borrowBytes(len(body))
		copy(copyBody, body)
		return []streamMessage{{body: copyBody, id: id, content: seq&1 != 0}}, nil
	}
	if len(body) < 8 {
		return nil, ErrEncrypted
	}
	count := int(binary.LittleEndian.Uint32(body[4:8]))
	if count < 0 || count > 64 {
		return nil, ErrEncrypted
	}
	var messages []streamMessage
	offset := 8
	containerID := id
	for i := 0; i < count; i++ {
		if len(body)-offset < 16 {
			clearIncoming(messages)
			return nil, ErrEncrypted
		}
		id := binary.LittleEndian.Uint64(body[offset:])
		seq := binary.LittleEndian.Uint32(body[offset+8:])
		length := int(binary.LittleEndian.Uint32(body[offset+12:]))
		if id >= containerID {
			clearIncoming(messages)
			return nil, ErrEncrypted
		}
		offset += 16
		if length < 4 || length&3 != 0 || length > len(body)-offset {
			clearIncoming(messages)
			return nil, ErrEncrypted
		}
		nested, err := splitStreamBudget(body[offset:offset+length], id, seq, depth+1, remaining)
		if err != nil {
			clearIncoming(messages)
			return nil, err
		}
		messages = append(messages, nested...)
		offset += length
		if len(messages) > 4096 {
			clearIncoming(messages)
			return nil, ErrStreamOverflow
		}
	}
	if offset != len(body) {
		clearIncoming(messages)
		return nil, ErrEncrypted
	}
	return messages, nil
}

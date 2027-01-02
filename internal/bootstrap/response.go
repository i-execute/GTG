package bootstrap

import "encoding/binary"

const constructorFutureSalts uint32 = 0xae500895
const constructorStateInfo uint32 = 0x04deb57d

// responseRequestID handles the fixed MTProto service envelope, independently
// of the refreshable Telegram API schema. Standalone service replies carry the
// request ID in their first long field, just as rpc_result does.
func responseRequestID(body []byte) uint64 {
	if len(body) < 12 {
		return 0
	}
	switch binary.LittleEndian.Uint32(body) {
	case constructorRPCResult:
		return binary.LittleEndian.Uint64(body[4:12])
	case constructorPong:
		if len(body) != 20 {
			return 0
		}
		return binary.LittleEndian.Uint64(body[4:12])
	case constructorFutureSalts:
		if len(body) < 20 {
			return 0
		}
		return binary.LittleEndian.Uint64(body[4:12])
	case constructorStateInfo:
		if len(body) < 16 {
			return 0
		}
		return binary.LittleEndian.Uint64(body[4:12])
	default:
		return 0
	}
}

// ResponsePayload returns a matched API result or complete standalone service
// object. The returned bytes borrow body; the decoder must establish ownership.
func ResponsePayload(body []byte, requestID uint64) ([]byte, bool) {
	if requestID == 0 || responseRequestID(body) != requestID {
		return nil, false
	}
	if binary.LittleEndian.Uint32(body) == constructorRPCResult {
		return body[12:], true
	}
	return body, true
}

func containsResponse(messages [][]byte, requestID uint64) bool {
	for _, body := range messages {
		if _, ok := ResponsePayload(body, requestID); ok {
			return true
		}
	}
	return false
}

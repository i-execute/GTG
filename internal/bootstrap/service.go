package bootstrap

import (
	"context"
	"encoding/binary"
	"fmt"
	"sort"
	"time"

	tlschema "github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

var ErrConfirmation = ErrEncrypted

// Restored state can need both clock correction and a new salt before the RPC
// succeeds. Keep one shared, bounded budget for these protocol-directed retries.
const maxServiceAttempts = 4

// BadMessageError reports the last authenticated service status after the
// bounded retry budget. It intentionally contains no message IDs or payloads.
type BadMessageError struct{ Code int32 }

func (e *BadMessageError) Error() string {
	return fmt.Sprintf("gtg: service retry limit (code=%d)", e.Code)
}
func (e *BadMessageError) Unwrap() error { return ErrEncrypted }

func serviceRetryFailure(code int32) error {
	if code == 0 {
		return ErrEncrypted
	}
	return &BadMessageError{Code: code}
}

type FutureSalt struct {
	ValidSince int64
	ValidUntil int64
	Salt       int64
}

type DestroyAuthKeyConfirmation struct {
	Irreversible bool
}

func (x *EncryptedSession) FutureSalts() []FutureSalt {
	if x == nil {
		return nil
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	return append([]FutureSalt(nil), x.futureSalts...)
}

func (x *EncryptedSession) SaltAt(serverTime time.Time) (int64, bool) {
	if x == nil {
		return 0, false
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	return selectFutureSalt(x.futureSalts, serverTime.Unix())
}

func (x *EncryptedSession) UpdateFutureSalts(values []FutureSalt) {
	if x == nil {
		return
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	x.mergeFutureSalts(values)
}

func (x *EncryptedSession) GetFutureSalts(ctx context.Context, count int32) (uint64, [][]byte, error) {
	if count < 1 || count > 64 {
		return 0, nil, ErrEncrypted
	}
	return x.exchangeDynamic(ctx, tl.Dynamic{Name: "get_future_salts", Fields: map[string]any{"num": count}})
}

func (x *EncryptedSession) RPCDropAnswer(ctx context.Context, requestID uint64) (uint64, [][]byte, error) {
	if requestID == 0 {
		return 0, nil, ErrEncrypted
	}
	return x.exchangeDynamic(ctx, tl.Dynamic{Name: "rpc_drop_answer", Fields: map[string]any{"req_msg_id": int64(requestID)}})
}

func (x *EncryptedSession) DestroySession(ctx context.Context, sessionID uint64) (uint64, [][]byte, error) {
	if sessionID == 0 {
		return 0, nil, ErrEncrypted
	}
	return x.exchangeDynamic(ctx, tl.Dynamic{Name: "destroy_session", Fields: map[string]any{"session_id": int64(sessionID)}})
}

func (x *EncryptedSession) DestroyAuthKey(ctx context.Context, confirmation DestroyAuthKeyConfirmation) (uint64, [][]byte, error) {
	if !confirmation.Irreversible {
		return 0, nil, ErrConfirmation
	}
	return x.exchangeDynamic(ctx, tl.Dynamic{Name: "destroy_auth_key", Fields: map[string]any{}})
}

func (x *EncryptedSession) RequestState(ctx context.Context, messageIDs []uint64) (uint64, [][]byte, error) {
	ids, ok := serviceIDs(messageIDs)
	if !ok {
		return 0, nil, ErrEncrypted
	}
	return x.exchangeDynamic(ctx, tl.Dynamic{Name: "msgs_state_req", Fields: map[string]any{"msg_ids": ids}})
}

func (x *EncryptedSession) RequestResend(ctx context.Context, messageIDs []uint64) (uint64, [][]byte, error) {
	ids, ok := serviceIDs(messageIDs)
	if !ok {
		return 0, nil, ErrEncrypted
	}
	return x.exchangeDynamic(ctx, tl.Dynamic{Name: "msg_resend_req", Fields: map[string]any{"msg_ids": ids}})
}

func (x *EncryptedSession) RequestAllInfo(ctx context.Context, messageIDs []uint64, info string) (uint64, [][]byte, error) {
	ids, ok := serviceIDs(messageIDs)
	if !ok || len(info) > 4096 {
		return 0, nil, ErrEncrypted
	}
	return x.exchangeDynamic(ctx, tl.Dynamic{Name: "msgs_all_info", Fields: map[string]any{"msg_ids": ids, "info": info}})
}

func (x *EncryptedSession) PingDelayDisconnect(ctx context.Context, pingID uint64, disconnect time.Duration) (uint64, [][]byte, error) {
	if pingID == 0 || disconnect < time.Second || disconnect > 24*time.Hour {
		return 0, nil, ErrEncrypted
	}
	return x.exchangeDynamic(ctx, tl.Dynamic{
		Name:   "ping_delay_disconnect",
		Fields: map[string]any{"ping_id": int64(pingID), "disconnect_delay": int32(disconnect / time.Second)},
	})
}

func (x *EncryptedSession) exchangeDynamic(ctx context.Context, request tl.Dynamic) (uint64, [][]byte, error) {
	if x == nil {
		return 0, nil, ErrEncrypted
	}
	body, err := tlschema.Builtin().Encode(request)
	if err != nil {
		return 0, nil, ErrEncrypted
	}
	defer clear(body)
	return x.Exchange(ctx, body)
}

func (x *EncryptedSession) acceptService(messages [][]byte) (bool, uint64) {
	resend := false
	var rejected uint64
	s := tlschema.Builtin()
	for _, message := range messages {
		if len(message) < 4 {
			continue
		}
		constructor := binary.LittleEndian.Uint32(message[:4])
		if retry, id := retryService(message); retry {
			resend, rejected = true, id
		}
		if constructor == 0xedab447b && len(message) == 28 {
			var next [8]byte
			binary.LittleEndian.PutUint64(next[:], binary.LittleEndian.Uint64(message[20:28]))
			if next != x.salt {
				x.salt = next
				x.saltGen++
			}
			continue
		}
		if constructor == 0xa7eff811 && len(message) >= 20 {
			continue
		}
		if constructor == 0x9ec20908 && len(message) == 28 {
			var next [8]byte
			binary.LittleEndian.PutUint64(next[:], binary.LittleEndian.Uint64(message[20:28]))
			if next != x.salt {
				x.salt = next
				x.saltGen++
			}
			continue
		}
		if constructor == 0x62d6b459 {
			continue
		}
		if constructor != 0xae500895 {
			continue
		}
		value, unknown, err := s.Decode(message)
		if err != nil || unknown != nil || value.Name != "future_salts" {
			continue
		}
		salts, ok := value.Fields["salts"].([]any)
		if !ok {
			continue
		}
		values := make([]FutureSalt, 0, len(salts))
		for _, raw := range salts {
			item, ok := raw.(tl.Dynamic)
			if !ok || item.Name != "future_salt" {
				continue
			}
			since, sinceOK := item.Fields["valid_since"].(int32)
			until, untilOK := item.Fields["valid_until"].(int32)
			salt, saltOK := item.Fields["salt"].(int64)
			if !sinceOK || !untilOK || !saltOK || since >= until {
				continue
			}
			values = append(values, FutureSalt{ValidSince: int64(since), ValidUntil: int64(until), Salt: salt})
		}
		if len(values) != 0 {
			x.mergeFutureSalts(values)
		}
	}
	return resend, rejected
}

func retryService(body []byte) (bool, uint64) {
	if len(body) >= 20 {
		ctor := binary.LittleEndian.Uint32(body)
		if (ctor == 0xedab447b && len(body) == 28) || ctor == 0xa7eff811 {
			return true, binary.LittleEndian.Uint64(body[4:12])
		}
	}
	return false, 0
}

func (x *EncryptedSession) mergeFutureSalts(values []FutureSalt) {
	merged := append(append([]FutureSalt(nil), x.futureSalts...), values...)
	sort.Slice(merged, func(i, j int) bool {
		if merged[i].ValidSince != merged[j].ValidSince {
			return merged[i].ValidSince < merged[j].ValidSince
		}
		if merged[i].ValidUntil != merged[j].ValidUntil {
			return merged[i].ValidUntil < merged[j].ValidUntil
		}
		return merged[i].Salt < merged[j].Salt
	})
	out := merged[:0]
	for _, value := range merged {
		if value.ValidSince >= value.ValidUntil {
			continue
		}
		if len(out) != 0 && out[len(out)-1] == value {
			continue
		}
		out = append(out, value)
		if len(out) == 64 {
			break
		}
	}
	x.futureSalts = append(x.futureSalts[:0], out...)
}

func selectFutureSalt(values []FutureSalt, unix int64) (int64, bool) {
	for _, value := range values {
		if value.ValidSince <= unix && unix < value.ValidUntil {
			return value.Salt, true
		}
	}
	return 0, false
}

func serviceIDs(values []uint64) ([]any, bool) {
	if len(values) == 0 || len(values) > 64 {
		return nil, false
	}
	out := make([]any, len(values))
	for index, value := range values {
		if value == 0 {
			return nil, false
		}
		out[index] = int64(value)
	}
	return out, true
}

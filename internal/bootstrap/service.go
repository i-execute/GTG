package bootstrap

import (
	"context"
	"encoding/binary"
	"sort"
	"time"

	"github.com/i-execute/GTG/internal/tlgen"
	"github.com/i-execute/GTG/tl"
)

var ErrConfirmation = ErrEncrypted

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
	return x.exchangeDynamic(ctx, tlgen.MethodGetFutureSalts_B921BD04{FNum1: count}.Request())
}

func (x *EncryptedSession) RPCDropAnswer(ctx context.Context, requestID uint64) (uint64, [][]byte, error) {
	if requestID == 0 {
		return 0, nil, ErrEncrypted
	}
	return x.exchangeDynamic(ctx, tlgen.MethodRpcDropAnswer_58E4A740{FReqMsgId1: int64(requestID)}.Request())
}

func (x *EncryptedSession) DestroySession(ctx context.Context, sessionID uint64) (uint64, [][]byte, error) {
	if sessionID == 0 {
		return 0, nil, ErrEncrypted
	}
	return x.exchangeDynamic(ctx, tlgen.MethodDestroySession_E7512126{FSessionId1: int64(sessionID)}.Request())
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
	return x.exchangeDynamic(ctx, tlgen.MethodPingDelayDisconnect_F3427B8C{FPingId1: int64(pingID), FDisconnectDelay2: int32(disconnect / time.Second)}.Request())
}

func (x *EncryptedSession) exchangeDynamic(ctx context.Context, request tl.Dynamic) (uint64, [][]byte, error) {
	if x == nil {
		return 0, nil, ErrEncrypted
	}
	body, err := tlgen.Schema().Encode(request)
	if err != nil {
		return 0, nil, ErrEncrypted
	}
	return x.Exchange(ctx, body)
}

func (x *EncryptedSession) acceptService(messages [][]byte) bool {
	updated := false
	schema := tlgen.Schema()
	for _, message := range messages {
		if len(message) < 4 {
			continue
		}
		constructor := binary.LittleEndian.Uint32(message[:4])
		if constructor == 0xedab447b && len(message) == 28 {
			binary.LittleEndian.PutUint64(x.salt[:], binary.LittleEndian.Uint64(message[20:28]))
			updated = true
			continue
		}
		if constructor != 0xae500895 {
			continue
		}
		value, unknown, err := schema.Decode(message)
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
	return updated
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

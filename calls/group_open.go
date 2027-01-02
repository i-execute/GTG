package calls

import (
	"context"

	"github.com/i-execute/GTG/internal/mask"
	"github.com/i-execute/GTG/tl"
)

func OpenGroupCall(ctx context.Context, invoker Invoker, reference tl.Dynamic) (*GroupCall, error) {
	if invoker == nil {
		return nil, ErrCall
	}
	var expectedID int64
	switch reference.Name {
	case "inputGroupCall":
		id, ok := reference.Fields["id"].(int64)
		_, hashOK := reference.Fields["access_hash"].(int64)
		if !ok || !hashOK || id == 0 {
			return nil, ErrCall
		}
		expectedID = id
	case "inputGroupCallSlug":
		slug, ok := reference.Fields["slug"].(string)
		if !ok || slug == "" {
			return nil, ErrCall
		}
	case "inputGroupCallInviteMessage":
		msg, ok := reference.Fields["msg_id"].(int32)
		if !ok || msg <= 0 {
			return nil, ErrCall
		}
	default:
		return nil, ErrCall
	}
	result, err := invoker.Call(ctx, tl.Dynamic{Name: mask.PhoneGetGroupCall.String(), Fields: map[string]any{"call": reference, "limit": int32(1)}})
	if err != nil {
		return nil, err
	}
	if result.Name != "phone.groupCall" {
		return nil, ErrCall
	}
	call, ok := result.Fields["call"].(tl.Dynamic)
	if !ok || call.Name != "groupCall" {
		return nil, ErrCall
	}
	id, idOK := call.Fields["id"].(int64)
	hash, hashOK := call.Fields["access_hash"].(int64)
	if !idOK || id == 0 || !hashOK || (expectedID != 0 && expectedID != id) {
		return nil, ErrCall
	}
	return &GroupCall{invoker: invoker, callID: id, accessHash: hash, title: fieldString(call, "title"), rtmp: flagSet(call, 12)}, nil
}

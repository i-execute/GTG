package runtime

import (
	"github.com/i-execute/GTG/schema"
	"testing"
)

func TestReconstructedRawIsNeverMarkedAsExactAfterDroppingField(t *testing.T) {
	active := futureMessageSchema(t)
	m := retainedValue(t, "message", map[string]any{"id": int32(21), "message": "sample", "peer_id": retainedValue(t, "peerUser", map[string]any{"user_id": int64(7)})})
	m.Fields["future_runtime_note"] = "preserve"
	matching := DecodeMTProtoMessageWithSchema(m, active)
	stale := DecodeMTProtoMessageWithSchema(m, schema.Builtin())
	if matching == nil || len(matching.Raw) == 0 || stale == nil || len(stale.Raw) != 0 || stale.Attrs["future_runtime_note"] != "preserve" {
		t.Fatal("reconstructed Raw lost future field", len(matching.Raw), len(stale.Raw))
	}
}

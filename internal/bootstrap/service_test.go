package bootstrap

import (
	"testing"
	"time"

	"github.com/i-execute/GTG/internal/tlgen"
)

func TestFutureSaltSelectionAndServiceParse(t *testing.T) {
	session := &EncryptedSession{}
	values := []any{
		tlgen.ConstructorFutureSalt_0949D9DC{FValidSince1: 10, FValidUntil2: 20, FSalt3: 101}.Dynamic(),
		tlgen.ConstructorFutureSalt_0949D9DC{FValidSince1: 20, FValidUntil2: 30, FSalt3: 202}.Dynamic(),
	}
	body, err := tlgen.Schema().Encode(tlgen.ConstructorFutureSalts_AE500895{FReqMsgId1: 1, FNow2: 12, FSalts3: values}.Dynamic())
	if err != nil {
		t.Fatal(err)
	}
	if session.acceptService([][]byte{body}) {
		t.Fatal("future salts incorrectly requested retry")
	}
	clear(body)
	if salt, ok := session.SaltAt(time.Unix(12, 0)); !ok || salt != 101 {
		t.Fatalf("salt at 12 = %d %t", salt, ok)
	}
	if salt, ok := session.SaltAt(time.Unix(25, 0)); !ok || salt != 202 {
		t.Fatalf("salt at 25 = %d %t", salt, ok)
	}
	if _, ok := session.SaltAt(time.Unix(30, 0)); ok {
		t.Fatal("expired salt selected")
	}
}

func TestFutureSaltMergeAndPublicInputBounds(t *testing.T) {
	session := &EncryptedSession{}
	session.UpdateFutureSalts([]FutureSalt{{ValidSince: 20, ValidUntil: 30, Salt: 2}, {ValidSince: 10, ValidUntil: 20, Salt: 1}, {ValidSince: 10, ValidUntil: 20, Salt: 1}, {ValidSince: 3, ValidUntil: 3, Salt: 4}})
	values := session.FutureSalts()
	if len(values) != 2 || values[0].Salt != 1 || values[1].Salt != 2 {
		t.Fatalf("merged salts = %#v", values)
	}
	if _, _, err := session.GetFutureSalts(nil, 0); err != ErrEncrypted {
		t.Fatal("zero future-salt count accepted")
	}
	if _, _, err := session.RPCDropAnswer(nil, 0); err != ErrEncrypted {
		t.Fatal("zero request id accepted")
	}
	if _, _, err := session.DestroySession(nil, 0); err != ErrEncrypted {
		t.Fatal("zero session id accepted")
	}
	if _, _, err := session.DestroyAuthKey(nil, DestroyAuthKeyConfirmation{}); err != ErrConfirmation {
		t.Fatal("destructive action accepted without confirmation")
	}
	if ids, ok := serviceIDs([]uint64{1, 2}); !ok || len(ids) != 2 {
		t.Fatal("service IDs rejected")
	}
	if _, ok := serviceIDs([]uint64{0}); ok {
		t.Fatal("zero service ID accepted")
	}
	if _, _, err := session.RequestState(nil, []uint64{0}); err != ErrEncrypted {
		t.Fatal("zero request-state ID accepted")
	}
}

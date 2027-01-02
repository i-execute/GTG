package vault

import (
	"bytes"
	"errors"
	"testing"
)

func TestVaultZeroAndNilReceivers(t *testing.T) {
	var absent *Vault
	if err := absent.Put("a", []byte("fixture")); !errors.Is(err, ErrDestroyed) {
		t.Fatalf("nil Put: %v", err)
	}
	if err := absent.Delete("a"); !errors.Is(err, ErrDestroyed) {
		t.Fatalf("nil Delete: %v", err)
	}
	var value Vault
	defer value.Destroy()
	if err := value.Put("a", []byte("fixture")); err != nil {
		t.Fatal(err)
	}
	if value.Generation() != 1 {
		t.Fatal("missing generation")
	}
	if err := value.Delete("a"); err != nil {
		t.Fatal(err)
	}
	if value.Generation() != 2 {
		t.Fatal("missing delete generation")
	}
}
func TestCredentialOwnsInputBytes(t *testing.T) {
	for _, mode := range []KeyMode{RawKey, MachineKey, Passphrase} {
		data := bytes.Repeat([]byte{0x2a}, 32)
		var cred Credential
		var err error
		switch mode {
		case RawKey:
			cred, err = NewRawCredential(data)
		case MachineKey:
			cred, err = NewMachineCredential(data)
		case Passphrase:
			cred, err = NewPassphraseCredential(data, DefaultArgon2id())
		}
		if err != nil {
			t.Fatal(err)
		}
		data[0]++
		owned := cred.Key
		if mode == Passphrase {
			owned = cred.Passphrase
		}
		if owned[0] != 0x2a {
			t.Fatal("credential aliases caller input")
		}
		cred.Destroy()
		if !bytes.Equal(owned, make([]byte, len(data))) || cred.Mode != 0 || len(cred.Key) != 0 || len(cred.Passphrase) != 0 {
			t.Fatal("Destroy left owned buffers or credential fields")
		}
		if data[0] != 0x2b {
			t.Fatal("Destroy altered caller input")
		}
		cred.Destroy()
		clear(data)
	}
	var cred *Credential
	cred.Destroy()
}

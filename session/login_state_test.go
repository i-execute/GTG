package session

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func loginTestCredential(t *testing.T) Credential {
	t.Helper()
	credential, err := NewRawCredential(bytes.Repeat([]byte{9}, 32))
	if err != nil {
		t.Fatal(err)
	}
	return credential
}

func putLoginAccount(t *testing.T, path string, credential Credential, name string, account Account) {
	t.Helper()
	if err := UpdateFile(path, credential, func(store *Store) error {
		return store.Put(name, account)
	}); err != nil {
		t.Fatal(err)
	}
}

// The unfinished login flow must survive a restart, and creating a new
// session in a separate vault must never touch an existing vault file.
func TestPendingLoginRoundTrip(t *testing.T) {
	credential := loginTestCredential(t)
	defer credential.Destroy()
	path := filepath.Join(t.TempDir(), "login-vault.bin")
	putLoginAccount(t, path, credential, "user", Account{
		Kind:    UserAccount,
		DCID:    2,
		DCs:     []DC{{ID: 2, Address: "149.154.167.51", Port: 443}},
		APIID:   1,
		AuthKey: bytes.Repeat([]byte{5}, 256),
		PendingLogin: &PendingLogin{
			PhoneNumber: "+10000000000",
			CodeHash:    "saved-hash",
			SentAt:      1700000000,
		},
	})
	reopened, err := LoadFile(path, credential)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Destroy()
	account, err := reopened.Get("user")
	if err != nil {
		t.Fatal(err)
	}
	if account.PendingLogin == nil || account.PendingLogin.CodeHash != "saved-hash" ||
		account.PendingLogin.PhoneNumber != "+10000000000" {
		t.Fatalf("pending login lost: %+v", account.PendingLogin)
	}
	// Completing the login clears the pending state.
	putLoginAccount(t, path, credential, "user", Account{
		Kind:    UserAccount,
		DCID:    account.DCID,
		DCs:     account.DCs,
		APIID:   account.APIID,
		AuthKey: bytes.Repeat([]byte{7}, 256),
		UserID:  42,
	})
	again, err := LoadFile(path, credential)
	if err != nil {
		t.Fatal(err)
	}
	defer again.Destroy()
	final, err := again.Get("user")
	if err != nil {
		t.Fatal(err)
	}
	if final.PendingLogin != nil {
		t.Fatalf("pending login not cleared: %+v", final.PendingLogin)
	}
}

// Saving a brand-new login session into its own vault must leave the bytes
// of an existing vault file untouched.
func TestNewLoginVaultLeavesOldVaultUntouched(t *testing.T) {
	credential := loginTestCredential(t)
	defer credential.Destroy()
	directory := t.TempDir()
	oldPath := filepath.Join(directory, "old-vault.bin")
	loginPath := filepath.Join(directory, "login-vault.bin")

	putLoginAccount(t, oldPath, credential, "user", Account{
		Kind:    UserAccount,
		DCID:    5,
		AuthKey: bytes.Repeat([]byte{1}, 256),
		UserID:  111,
	})
	before, err := os.ReadFile(oldPath)
	if err != nil {
		t.Fatal(err)
	}

	putLoginAccount(t, loginPath, credential, "user", Account{
		Kind:    UserAccount,
		DCID:    2,
		AuthKey: bytes.Repeat([]byte{2}, 256),
		UserID:  222,
	})

	after, err := os.ReadFile(oldPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("old vault modified by writing a new login vault")
	}
}

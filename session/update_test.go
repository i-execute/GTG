package session

import (
	"path/filepath"
	"sync"
	"testing"
)

func testAccount(userID int64) Account {
	key := make([]byte, 256)
	for i := range key {
		key[i] = byte(i)
	}
	return Account{Kind: BotAccount, DCID: 2, AuthKey: key, APIID: 1, BotToken: []byte("token"), UserID: userID}
}

func TestUpdateFileCreatesMissingVault(t *testing.T) {
	path := filepath.Join(t.TempDir(), "vault.bin")
	credential, err := NewMachineCredential([]byte("0123456789abcdef0123456789abcdef"), []byte("gtg-live"))
	if err != nil {
		t.Fatalf("credential: %v", err)
	}
	defer credential.Destroy()
	if err := UpdateFile(path, credential, func(store *Store) error {
		return store.Put("bot", testAccount(7))
	}); err != nil {
		t.Fatalf("update: %v", err)
	}
	store, err := LoadFile(path, credential)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	defer store.Destroy()
	account, err := store.Get("bot")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if account.UserID != 7 {
		t.Fatalf("user id = %d", account.UserID)
	}
}

func TestUpdateFileParallelPutKeepsAllAccounts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "vault.bin")
	credential, err := NewMachineCredential([]byte("0123456789abcdef0123456789abcdef"), []byte("gtg-live"))
	if err != nil {
		t.Fatalf("credential: %v", err)
	}
	defer credential.Destroy()
	if err := UpdateFile(path, credential, func(store *Store) error {
		return store.Put("bot", testAccount(1))
	}); err != nil {
		t.Fatalf("seed: %v", err)
	}
	const writers = 8
	var wg sync.WaitGroup
	errs := make(chan error, writers)
	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			errs <- UpdateFile(path, credential, func(store *Store) error {
				return store.Put("extra-"+string(rune('a'+index)), testAccount(int64(100+index)))
			})
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("parallel update: %v", err)
		}
	}
	store, err := LoadFile(path, credential)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	defer store.Destroy()
	if _, err := store.Get("bot"); err != nil {
		t.Fatalf("bot account lost: %v", err)
	}
	for i := 0; i < writers; i++ {
		name := "extra-" + string(rune('a'+i))
		account, err := store.Get(name)
		if err != nil {
			t.Fatalf("%s lost: %v", name, err)
		}
		if account.UserID != int64(100+i) {
			t.Fatalf("%s user id = %d", name, account.UserID)
		}
	}
}

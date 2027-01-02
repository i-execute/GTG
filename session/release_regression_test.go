package session

import (
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
)

func TestStorePendingLoginOwnership(t *testing.T) {
	s := NewStore()
	defer s.Destroy()
	input := testAccount(1)
	defer input.Destroy()
	input.PendingLogin = &PendingLogin{PhoneNumber: "+10000000000", CodeHash: "fixture", SentAt: 42}
	if err := s.Put("a", input); err != nil {
		t.Fatal(err)
	}
	input.PendingLogin.CodeHash = "caller edit"
	got, err := s.Get("a")
	if err != nil {
		t.Fatal(err)
	}
	defer got.Destroy()
	if got.PendingLogin == nil || got.PendingLogin.CodeHash != "fixture" {
		t.Fatal("Put retained caller-owned pending login")
	}
	got.PendingLogin.SentAt = 999
	_, active, err := s.Active()
	if err != nil {
		t.Fatal(err)
	}
	defer active.Destroy()
	if active.PendingLogin.SentAt != 42 {
		t.Fatal("Get exposed shared pending login")
	}
	active.PendingLogin.PhoneNumber = "edited"
	again, err := s.Get("a")
	if err != nil {
		t.Fatal(err)
	}
	defer again.Destroy()
	if again.PendingLogin.PhoneNumber != "+10000000000" {
		t.Fatal("Active exposed shared pending login")
	}
}

func TestStorePutRecordLimitAndReplace(t *testing.T) {
	s := NewStore()
	defer s.Destroy()
	a := testAccount(1)
	defer a.Destroy()
	for i := range storeMaxRecords {
		if err := s.Put(fmt.Sprintf("account-%04d", i), a); err != nil {
			t.Fatal(i, err)
		}
	}
	if err := s.Put("overflow", a); !errors.Is(err, ErrStore) {
		t.Fatalf("over capacity: %v", err)
	}
	a.UserID = 2
	if err := s.Put("account-0000", a); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete("account-0001"); err != nil {
		t.Fatal(err)
	}
	if err := s.Put("replacement", a); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateFileReleasesTransactionStore(t *testing.T) {
	cred := loginTestCredential(t)
	defer cred.Destroy()
	path := filepath.Join(t.TempDir(), "session")
	a := testAccount(1)
	defer a.Destroy()
	sentinel := errors.New("abort")
	for _, abort := range []bool{false, true} {
		var owned *Store
		err := UpdateFile(path, cred, func(s *Store) error {
			owned = s
			if err := s.Put("one", a); err != nil {
				return err
			}
			if abort {
				return sentinel
			}
			return nil
		})
		if abort && !errors.Is(err, sentinel) || !abort && err != nil {
			t.Fatal(err)
		}
		if _, err := owned.Names(); !errors.Is(err, ErrStoreDestroyed) {
			t.Fatal("transaction left credentials accessible after exit")
		}
	}
}

func TestConcurrentCredentialRotationsHaveOneWinner(t *testing.T) {
	old, err := NewPasswordCredential([]byte("synthetic-rotation-key"), KDFParameters{Time: 1, MemoryKiB: 8192, Threads: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer old.Destroy()
	path := filepath.Join(t.TempDir(), "session")
	a := testAccount(7)
	defer a.Destroy()
	s := NewStore()
	defer s.Destroy()
	if err := s.Put("a", a); err != nil {
		t.Fatal(err)
	}
	if err := SaveFile(path, s, old); err != nil {
		t.Fatal(err)
	}
	const count = 8
	var wg sync.WaitGroup
	start := make(chan struct{})
	type result struct {
		n   int
		err error
	}
	results := make(chan result, count)
	for i := range count {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			c, err := NewRawCredential(bytesOf(byte(30+i), 32))
			if err == nil {
				c.KDF = old.KDF
				defer c.Destroy()
				err = RotateFile(path, old, c)
			}
			results <- result{i, err}
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	winners := 0
	index := 0
	for r := range results {
		if r.err == nil {
			winners++
			index = r.n
		} else if !errors.Is(r.err, ErrStoreAuthentication) {
			t.Fatalf("unexpected: %v", r.err)
		}
	}
	if winners != 1 {
		t.Fatalf("%d rotations accepted the same old credential", winners)
	}
	c, err := NewRawCredential(bytesOf(byte(30+index), 32))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Destroy()
	reopened, err := LoadFile(path, c)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Destroy()
	out, err := reopened.Get("a")
	if err != nil || out.UserID != 7 {
		t.Fatal("wrong account after rotation", err)
	}
	defer out.Destroy()
	if runtime.GOOS != "windows" {
		st, err := os.Stat(path)
		if err != nil || st.Mode().Perm() != 0600 {
			t.Fatal("session permissions changed", err)
		}
	}
}

func TestImportedPyrogramTestDCs(t *testing.T) {
	raw := make([]byte, 271)
	binary.BigEndian.PutUint32(raw[1:5], 12345)
	raw[5] = 1
	for i := 6; i < 262; i++ {
		raw[i] = byte(i)
	}
	binary.BigEndian.PutUint64(raw[262:270], 44)
	for id, want := range map[byte]string{1: "149.154.175.10", 2: "149.154.167.40", 3: "149.154.175.117"} {
		raw[0] = id
		a, err := ParsePyrogram(base64.RawURLEncoding.EncodeToString(raw))
		if err != nil {
			t.Fatal(err)
		}
		endpoint, ok := accountEndpoint(a)
		if !a.Test || !ok || endpoint.Address != want || endpoint.Port != 80 {
			t.Errorf("test DC %d got %+v", id, endpoint)
		}
		a.Destroy()
	}
}

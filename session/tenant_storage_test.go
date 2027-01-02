package session

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestIndependentTenantFilesKeepIdenticalCellNamesIsolated(t *testing.T) {
	root := t.TempDir()
	file := [2]string{filepath.Join(root, "tenant-a", "sessions.gts"), filepath.Join(root, "tenant-b", "sessions.gts")}
	var key [3]Credential
	for i := range key {
		var err error
		key[i], err = NewRawCredential(bytes.Repeat([]byte{byte(40 + i)}, 32))
		if err != nil {
			t.Fatal(err)
		}
		defer key[i].Destroy()
	}
	for i := range file {
		a := Account{Kind: BotAccount, DCID: 2, APIID: 19, UserID: int64(700 + i), AuthKey: bytes.Repeat([]byte{byte(0xc0 + i)}, 256), BotToken: []byte{0x00, byte(0xc0 + i), 0x7f}}
		a.Peers = []Peer{{ID: int64(701 + i), Kind: "user"}}
		a.Updates.Channels = map[int64]int32{91: int32(40 + i)}
		err := UpdateFile(file[i], key[i], func(s *Store) error { return s.Put("primary", a) })
		a.Destroy()
		if err != nil {
			t.Fatal(err)
		}
	}
	assertDenied := func(path string, c Credential) {
		t.Helper()
		s, e := LoadFile(path, c)
		if s != nil {
			s.Destroy()
		}
		if !errors.Is(e, ErrStoreAuthentication) {
			t.Fatalf("unrelated credential returned %v", e)
		}
	}
	assertUser := func(i int, c Credential, id int64, wantCounter int32) {
		t.Helper()
		s, e := LoadFile(file[i], c)
		if e != nil {
			t.Fatal(e)
		}
		defer s.Destroy()
		n, a, e := s.Active()
		if e != nil {
			t.Fatal(e)
		}
		defer a.Destroy()
		if n != "primary" || a.UserID != id || len(a.Peers) != 1 || a.Peers[0].ID != int64(701+i) || a.Updates.Channels[91] != wantCounter {
			t.Fatalf("tenant %d mixed with unrelated state", i)
		}
		if !bytes.Equal(a.AuthKey, bytes.Repeat([]byte{byte(0xc0 + i)}, 256)) || !bytes.Equal(a.BotToken, []byte{0x00, byte(0xc0 + i), 0x7f}) {
			t.Fatalf("tenant %d received another session’s credential bytes", i)
		}
	}
	for i := range file {
		assertDenied(file[i], key[1-i])
		assertUser(i, key[i], int64(700+i), int32(40+i))
	}
	const steps = 12
	var wg sync.WaitGroup
	start := make(chan struct{})
	done := make(chan error, len(file))
	for i := range file {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			for range steps {
				if err := UpdateFile(file[i], key[i], func(s *Store) error {
					a, e := s.Get("primary")
					if e != nil {
						return e
					}
					defer a.Destroy()
					if a.UserID != int64(700+i) {
						return fmt.Errorf("tenant %d received another identity", i)
					}
					a.Updates.Channels[91]++
					return s.Put("primary", a)
				}); err != nil {
					done <- err
					return
				}
			}
		}(i)
	}
	close(start)
	wg.Wait()
	close(done)
	for err := range done {
		t.Fatal(err)
	}
	for i := range file {
		assertUser(i, key[i], int64(700+i), int32(40+i+steps))
	}
	before, err := os.ReadFile(file[1])
	if err != nil {
		t.Fatal(err)
	}
	defer clear(before)
	mutated := false
	err = UpdateFile(file[1], key[0], func(s *Store) error { mutated = true; return s.Delete("primary") })
	if !errors.Is(err, ErrStoreAuthentication) || mutated {
		t.Fatal("foreign credential reached another tenant’s mutation callback")
	}
	if err = RotateFile(file[1], key[0], key[2]); !errors.Is(err, ErrStoreAuthentication) {
		t.Fatalf("foreign credential was not rejected by rotation: %v", err)
	}
	if err = RotateFile(file[0], key[0], key[2]); err != nil {
		t.Fatal(err)
	}
	assertDenied(file[0], key[0])
	assertDenied(file[0], key[1])
	assertDenied(file[1], key[2])
	assertUser(0, key[2], 700, 40+steps)
	assertUser(1, key[1], 701, 41+steps)
	after, err := os.ReadFile(file[1])
	if err != nil {
		t.Fatal(err)
	}
	defer clear(after)
	if !bytes.Equal(before, after) {
		t.Fatal("rotating tenant A rewrote tenant B's file")
	}
}

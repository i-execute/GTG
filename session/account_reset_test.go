package session_test

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/i-execute/GTG/session"
)

func TestAccountResetClearsReceiverAndKeepsStoreCopiesIndependent(t *testing.T) {
	var nilAccount *session.Account
	nilAccount.Reset()
	var oldAPI interface{ Destroy() } = session.Account{}
	oldAPI.Destroy()
	raw := bytes.Repeat([]byte{9}, 256)
	token := []byte("synthetic-value")
	original := session.Account{Kind: session.UserAccount, Test: true, DCID: 2, DCs: []session.DC{{ID: 2, Address: "192.0.2.1", Port: 443}}, AuthKey: raw, BotToken: token, AuthKeyID: [8]byte{1, 2}, ServerSalt: [8]byte{3, 4}, UserID: 14, APIID: 17, Layer: 238, Peers: []session.Peer{{ID: 11, Kind: "user"}}, Updates: session.Updates{PTS: 3, Channels: map[int64]int32{123: 42}}, PendingLogin: &session.PendingLogin{PhoneNumber: "fixture", CodeHash: "sentinel", SentAt: 16}}
	store := session.NewStore()
	defer store.Destroy()
	if err := store.Put("mine", original); err != nil {
		t.Fatal(err)
	}
	independent, err := store.Get("mine")
	if err != nil {
		t.Fatal(err)
	}
	defer independent.Reset()
	sharedData, sharedDC, sharedPeers := original.Updates.Channels, original.DCs, original.Peers
	original.Reset()
	if !reflect.DeepEqual(original, session.Account{}) || !bytes.Equal(raw, make([]byte, len(raw))) || !bytes.Equal(token, make([]byte, len(token))) || len(sharedData) != 0 || sharedDC[0] != (session.DC{}) || sharedPeers[0] != (session.Peer{}) {
		t.Fatal("owned receiver or mutable backing data was not reset")
	}
	original.Reset()
	got, err := store.Get("mine")
	if err != nil {
		t.Fatal(err)
	}
	defer got.Reset()
	if !reflect.DeepEqual(got, independent) || got.UserID != 14 || got.AuthKey[0] != 9 || got.PendingLogin.CodeHash != "sentinel" {
		t.Fatal("reset crossed ownership boundary")
	}
}

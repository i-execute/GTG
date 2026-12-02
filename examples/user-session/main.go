package main

import (
	"bytes"
	"fmt"

	"github.com/i-execute/GTG/session"
)

func main() {
	store := session.NewStore()
	defer store.Destroy()
	account := session.Account{Kind: session.UserAccount, DCID: 1, DCs: []session.DC{{ID: 1, Address: "127.0.0.1", Port: 443}}, AuthKey: bytes.Repeat([]byte{1}, 256), Updates: session.Updates{Channels: make(map[int64]int32)}}
	if err := store.Put("local-user", account); err != nil {
		panic(err)
	}
	account.Destroy()
	credential, err := session.NewRawCredential(bytes.Repeat([]byte{2}, 32))
	if err != nil {
		panic(err)
	}
	defer credential.Destroy()
	encoded, err := store.Marshal(credential)
	if err != nil {
		panic(err)
	}
	defer clear(encoded)
	restored, err := session.OpenStore(encoded, credential)
	if err != nil {
		panic(err)
	}
	defer restored.Destroy()
	name, account, err := restored.Active()
	if err != nil || name != "local-user" || account.Kind != session.UserAccount {
		panic("local session restoration failed")
	}
	account.Destroy()
	fmt.Println("user session ok")
}

package main

import (
	"bytes"
	"fmt"

	"github.com/i-execute/GTG/obfuscation"
)

func main() {
	secret := bytes.Repeat([]byte{7}, 16)
	init, client, err := obfuscation.NewClient(2, [4]byte{0xee, 0xee, 0xee, 0xee}, secret)
	if err != nil {
		panic(err)
	}
	defer client.Destroy()
	server, err := obfuscation.NewServer(init, secret)
	if err != nil {
		panic(err)
	}
	defer server.Destroy()
	plain := []byte("local proxy payload")
	sealed := make([]byte, len(plain))
	opened := make([]byte, len(plain))
	if err := client.Encrypt(sealed, plain); err != nil {
		panic(err)
	}
	if err := server.Decrypt(opened, sealed); err != nil || !bytes.Equal(opened, plain) {
		panic("local proxy exchange failed")
	}
	fmt.Println("mtproxy ok")
}

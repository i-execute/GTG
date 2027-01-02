package main

import (
	"bytes"
	"fmt"

	"github.com/i-execute/GTG/mtproto"
)

func main() {
	key := make([]byte, 256)
	for index := range key {
		key[index] = byte(index)
	}
	client, err := mtproto.New(key)
	if err != nil {
		panic(err)
	}
	defer client.Destroy()
	server, err := mtproto.New(key)
	if err != nil {
		panic(err)
	}
	defer server.Destroy()
	request := []byte("local fake request")
	outbound := make([]byte, 24+len(request), 24+len(request)+1024)
	copy(outbound[24:], request)
	sealed, err := client.SealInPlace(outbound, mtproto.ClientToServer)
	if err != nil {
		panic(err)
	}
	opened, err := server.OpenInPlace(sealed, mtproto.ClientToServer)
	if err != nil || !bytes.Equal(opened[:len(request)], request) {
		panic("local fake request")
	}
	response := []byte("local fake response")
	inbound := make([]byte, 24+len(response), 24+len(response)+1024)
	copy(inbound[24:], response)
	sealed, err = server.SealInPlace(inbound, mtproto.ServerToClient)
	if err != nil {
		panic(err)
	}
	opened, err = client.OpenInPlace(sealed, mtproto.ServerToClient)
	if err != nil || !bytes.Equal(opened[:len(response)], response) {
		panic("local fake response")
	}
	fmt.Println("local fake exchange ok")
}

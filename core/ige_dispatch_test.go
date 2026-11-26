package core

import (
	"bytes"
	"os"
	"os/exec"
	"testing"
)

func TestIGEKernelOverride(t *testing.T) {
	if os.Getenv("GTG_KERNEL_TEST_CHILD") == "1" {
		testIGEKernelRoundTrip(t)
		testIGEVariedKernelKnownAnswer(t)
		testIGEVariedKernel(t)
		return
	}
	for _, kernel := range []string{"purego", "aesni-reference", "aesni-folded", "vaes2", "vaes4"} {
		command := exec.Command(os.Args[0], "-test.run=^TestIGEKernelOverride$", "-test.count=1")
		command.Env = append(os.Environ(), "GTG_KERNEL_TEST_CHILD=1", "GTG_KERNEL="+kernel)
		output, err := command.CombinedOutput()
		if err != nil {
			t.Fatalf("kernel=%s error=%v output=%s", kernel, err, output)
		}
	}
}

func testIGEVariedKernelKnownAnswer(t *testing.T) {
	count := 4
	if Kernel() == "vaes2" {
		count = 2
	}
	key := decode(t, "603deb1015ca71be2b73aef0857d77811f352c073b6108d72d9810a30914dff4")
	plain := decode(t, "6bc1bee22e409f96e93d7e117393172aae2d8a571e03ac9c9eb76fac45af8e51")
	want := decode(t, "f3eed1bdb5d2a03c064b5a7e3db181f8880535aa181c648235a7d426c238d676")
	streams := make([]IGEKeyStream, count)
	for i := range streams {
		engine, err := NewIGE(key)
		if err != nil {
			t.Fatal(err)
		}
		buffer := append([]byte(nil), plain...)
		streams[i] = IGEKeyStream{IGE: engine, Dst: buffer, Src: buffer, IV: make([]byte, 32)}
	}
	if err := EncryptBatchVaried(streams); err != nil {
		t.Fatal(err)
	}
	for i := range streams {
		if !bytes.Equal(streams[i].Dst, want) {
			t.Fatalf("kernel=%s KAT encrypt stream=%d", Kernel(), i)
		}
		streams[i].Src = streams[i].Dst
	}
	if err := DecryptBatchVaried(streams); err != nil {
		t.Fatal(err)
	}
	for i := range streams {
		if !bytes.Equal(streams[i].Dst, plain) {
			t.Fatalf("kernel=%s KAT decrypt stream=%d", Kernel(), i)
		}
	}
}

func testIGEVariedKernel(t *testing.T) {
	count := 4
	if Kernel() == "vaes2" {
		count = 2
	}
	streams := make([]IGEKeyStream, count)
	plain := make([][]byte, count)
	ciphertext := make([][]byte, count)
	for i := range streams {
		key := makePattern(32, byte(31+i))
		iv := makePattern(32, byte(51+i))
		engine, err := NewIGE(key)
		if err != nil {
			t.Fatal(err)
		}
		plain[i] = makePattern(4096, byte(71+i))
		ciphertext[i] = make([]byte, len(plain[i]))
		if err := engine.Encrypt(ciphertext[i], plain[i], iv); err != nil {
			t.Fatal(err)
		}
		streams[i] = IGEKeyStream{IGE: engine, Src: plain[i], Dst: makePattern(len(plain[i]), 199), IV: iv}
	}
	if err := EncryptBatchVaried(streams); err != nil {
		t.Fatal(err)
	}
	for i := range streams {
		if !bytes.Equal(streams[i].Dst, ciphertext[i]) {
			t.Fatalf("kernel=%s encrypt stream=%d got=%x want=%x", Kernel(), i, streams[i].Dst[:16], ciphertext[i][:16])
		}
	}
	for i := range streams {
		streams[i].Src = streams[i].Dst
	}
	if err := DecryptBatchVaried(streams); err != nil {
		t.Fatal(err)
	}
	for i := range streams {
		if !bytes.Equal(streams[i].Dst, plain[i]) {
			t.Fatalf("kernel=%s stream=%d", Kernel(), i)
		}
	}
}

func testIGEKernelRoundTrip(t *testing.T) {
	key := makePattern(32, 7)
	iv := makePattern(32, 13)
	plain := makePattern(4096, 23)
	engine, err := NewIGE(key)
	if err != nil {
		t.Fatal(err)
	}
	defer engine.Destroy()
	ciphertext := make([]byte, len(plain))
	if err := engine.Encrypt(ciphertext, plain, iv); err != nil {
		t.Fatal(err)
	}
	opened := make([]byte, len(plain))
	if err := engine.Decrypt(opened, ciphertext, iv); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(opened, plain) {
		t.Fatalf("kernel=%s", Kernel())
	}
}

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
		return
	}
	for _, kernel := range []string{"purego", "aesni-reference", "aesni-folded"} {
		command := exec.Command(os.Args[0], "-test.run=^TestIGEKernelOverride$", "-test.count=1")
		command.Env = append(os.Environ(), "GTG_KERNEL_TEST_CHILD=1", "GTG_KERNEL="+kernel)
		output, err := command.CombinedOutput()
		if err != nil {
			t.Fatalf("kernel=%s error=%v output=%s", kernel, err, output)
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

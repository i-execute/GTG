package bootstrap

import (
	"bytes"
	"crypto/aes"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/binary"
	"testing"
)

// Test-only reference follows core.telegram.org/mtproto/description using
// standard-library SHA/AES and a scalar IGE loop, independently of core.MTProto.
func referenceKeys(auth, msg []byte, toServer bool) ([]byte, []byte) {
	x := 0
	if !toServer {
		x = 8
	}
	a := sha256.Sum256(append(append([]byte(nil), msg...), auth[x:x+36]...))
	b := sha256.Sum256(append(append([]byte(nil), auth[40+x:76+x]...), msg...))
	key := append(append(append([]byte(nil), a[:8]...), b[8:24]...), a[24:]...)
	iv := append(append(append([]byte(nil), b[:8]...), a[8:24]...), b[24:]...)
	return key, iv
}

func referenceIGE(input, key, iv []byte, decrypt bool) []byte {
	block, _ := aes.NewCipher(key)
	c, p := append([]byte(nil), iv[:16]...), append([]byte(nil), iv[16:]...)
	out := make([]byte, len(input))
	for at := 0; at < len(input); at += 16 {
		var tmp [16]byte
		for i := 0; i < 16; i++ {
			if decrypt {
				tmp[i] = input[at+i] ^ p[i]
			} else {
				tmp[i] = input[at+i] ^ c[i]
			}
		}
		if decrypt {
			block.Decrypt(tmp[:], tmp[:])
		} else {
			block.Encrypt(tmp[:], tmp[:])
		}
		for i := 0; i < 16; i++ {
			if decrypt {
				out[at+i] = tmp[i] ^ c[i]
			} else {
				out[at+i] = tmp[i] ^ p[i]
			}
		}
		if decrypt {
			copy(c, input[at:at+16])
			copy(p, out[at:at+16])
		} else {
			copy(c, out[at:at+16])
			copy(p, input[at:at+16])
		}
	}
	return out
}

func referencePacket(auth, plain []byte, toServer bool) []byte {
	x := 0
	if !toServer {
		x = 8
	}
	hash := sha256.Sum256(append(append([]byte(nil), auth[88+x:120+x]...), plain...))
	key, iv := referenceKeys(auth, hash[8:24], toServer)
	id := sha1.Sum(auth) // auth_key_id deliberately remains SHA-1 in MTProto 2.
	packet := append(append([]byte(nil), id[12:20]...), hash[8:24]...)
	return append(packet, referenceIGE(plain, key, iv, false)...)
}

func TestMTProto2IndependentWireReference(t *testing.T) {
	auth := make([]byte, 256)
	for i := range auth {
		auth[i] = byte(i + 1)
	}
	box, err := newPacketBox(auth)
	if err != nil {
		t.Fatal(err)
	}
	defer box.destroy()
	payload := make([]byte, 36)
	binary.LittleEndian.PutUint32(payload[28:], 4)
	copy(payload[32:], []byte{1, 2, 3, 4})
	for _, toServer := range []bool{false, true} {
		packet, err := box.seal(payload, toServer)
		if err != nil {
			t.Fatal(err)
		}
		key, iv := referenceKeys(auth, packet[8:24], toServer)
		opened := referenceIGE(packet[24:], key, iv, true)
		x := 0
		if !toServer {
			x = 8
		}
		hash := sha256.Sum256(append(append([]byte(nil), auth[88+x:120+x]...), opened...))
		if !bytes.Equal(hash[8:24], packet[8:24]) || !bytes.Equal(opened[:36], payload) || len(opened)-36 < 12 || len(opened)-36 > 1024 {
			t.Fatal("outbound packet is not MTProto 2")
		}
		plain := append(append([]byte(nil), payload...), bytes.Repeat([]byte{9}, 28)...)
		ref := referencePacket(auth, plain, toServer)
		decoded, err := box.open(ref, !toServer)
		if err != nil || !bytes.Equal(decoded, plain) {
			t.Fatal("independent packet rejected", err)
		}
		ref[len(ref)-1] ^= 1
		if _, err = box.open(ref, !toServer); err == nil {
			t.Fatal("modified ciphertext accepted")
		}
	}
	invalid := make([]byte, 48)
	binary.LittleEndian.PutUint32(invalid[28:], 16)
	if _, err = box.open(referencePacket(auth, invalid, true), false); err == nil {
		t.Fatal("authenticated packet with short padding accepted")
	}
}

func TestMTProto2RepeatedDuplexIndependentReference(t *testing.T) {
	auth := make([]byte, 256)
	for i := range auth {
		auth[i] = byte(i + 1)
	}
	box, err := newPacketBox(auth)
	if err != nil {
		t.Fatal(err)
	}
	defer box.destroy()
	for _, size := range []int{4, 8, 12, 16, 32, 64, 128, 256, 512, 1024, 4096, 65536} {
		for round := range 32 {
			payload := make([]byte, 32+size)
			for i := range payload {
				payload[i] = byte(i + round)
			}
			binary.LittleEndian.PutUint32(payload[28:], uint32(size))
			packet, err := box.seal(payload, true)
			if err != nil {
				t.Fatal(err)
			}
			key, iv := referenceKeys(auth, packet[8:24], true)
			plain := referenceIGE(packet[24:], key, iv, true)
			hash := sha256.Sum256(append(append([]byte(nil), auth[88:120]...), plain...))
			if !bytes.Equal(plain[:len(payload)], payload) || !bytes.Equal(hash[8:24], packet[8:24]) {
				t.Fatalf("outbound changed after duplex crypto: size=%d round=%d", size, round)
			}
			// Use an independently encrypted server response on the same core
			// before the next outgoing packet changes keys and direction again.
			padding := 12 + ((16 - (len(payload)+12)&15) & 15)
			incoming := referencePacket(auth, append(append([]byte(nil), payload...), bytes.Repeat([]byte{9}, padding)...), false)
			decoded, err := box.open(incoming, true)
			if err != nil || !bytes.Equal(decoded[:len(payload)], payload) {
				t.Fatalf("inbound duplex: size=%d round=%d: %v", size, round, err)
			}
		}
	}
}

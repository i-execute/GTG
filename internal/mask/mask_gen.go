//go:build ignore

package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

var namePattern = regexp.MustCompile(`^([a-zA-Z][a-zA-Z0-9_.]*)#`)

var extraEntries = map[string]string{
	"invokeWithLayer":                      "InvokeWithLayer",
	"initConnection":                       "InitConnection",
	"149.154.175.50":                       "IP14915417550",
	"149.154.167.51":                       "IP14915416751",
	"149.154.175.100":                      "IP149154175100",
	"149.154.167.91":                       "IP14915416791",
	"91.108.56.130":                        "IP9110856130",
	"encryptedChat":                        "EncryptedChat",
	"encryptedChatWaiting":                 "EncryptedChatWaiting",
	"encryptedChatRequested":               "EncryptedChatRequested",
	"encryptedChatDiscarded":               "EncryptedChatDiscarded",
	"inputEncryptedChat":                   "InputEncryptedChat",
	"decryptedMessageLayer":                "DecryptedMessageLayer",
	"decryptedMessageLayer8":               "DecryptedMessageLayer8",
	"decryptedMessage":                     "DecryptedMessage",
	"decryptedMessage46":                   "DecryptedMessage46",
	"decryptedMessage23":                   "DecryptedMessage23",
	"decryptedMessage8":                    "DecryptedMessage8",
	"decryptedMessageService":              "DecryptedMessageService",
	"decryptedMessageService8":             "DecryptedMessageService8",
	"decryptedMessageActionSetMessageTTL":  "DecryptedMessageActionSetMessageTTL",
	"decryptedMessageActionReadMessages":   "DecryptedMessageActionReadMessages",
	"decryptedMessageActionDeleteMessages": "DecryptedMessageActionDeleteMessages",
	"decryptedMessageActionFlushHistory":   "DecryptedMessageActionFlushHistory",
	"decryptedMessageActionNotifyLayer":    "DecryptedMessageActionNotifyLayer",
	"decryptedMessageActionTyping":         "DecryptedMessageActionTyping",
	"decryptedMessageMediaDocument":        "DecryptedMessageMediaDocument",
	"decryptedMessageMediaPhoto":           "DecryptedMessageMediaPhoto",
	"decryptedMessageMediaVideo":           "DecryptedMessageMediaVideo",
	"decryptedMessageMediaAudio":           "DecryptedMessageMediaAudio",
	"decryptedMessageMediaVoice":           "DecryptedMessageMediaVoice",
	"decryptedMessageMediaGeoPoint":        "DecryptedMessageMediaGeoPoint",
	"decryptedMessageMediaContact":         "DecryptedMessageMediaContact",
	"decryptedMessageMediaUnsupported":     "DecryptedMessageMediaUnsupported",
	"documentAttributeFilename":            "DocumentAttributeFilename",
	"phoneCallProtocol":                    "PhoneCallProtocol",
	"phoneCallRequested":                   "PhoneCallRequested",
	"phoneCall":                            "PhoneCall",
	"phoneCallDiscarded":                   "PhoneCallDiscarded",
	"inputPhoneCall":                       "InputPhoneCall",
	"inputGroupCall":                       "InputGroupCall",
	"groupCall":                            "GroupCall",
	"updateGroupCall":                      "UpdateGroupCall",
	"updatePhoneCall":                      "UpdatePhoneCall",
	"dataJSON":                             "DataJSON",
}

func identFor(name string) string {
	var b strings.Builder
	for _, piece := range strings.FieldsFunc(name, func(r rune) bool { return r == '.' || r == '_' }) {
		if piece == "" {
			continue
		}
		runes := []rune(piece)
		runes[0] = unicode.ToUpper(runes[0])
		b.WriteString(string(runes))
	}
	return b.String()
}

func xorStream(data, nonce []byte) {
	s0 := binary.LittleEndian.Uint64(nonce[0:8]) ^ 0x9e3779b97f4a7c15
	s1 := binary.LittleEndian.Uint64(nonce[8:16]) ^ 0xbf58476d1ce4e5b9
	i := 0
	for i < len(data) {
		s0 += 0x9e3779b97f4a7c15
		z := s0 ^ s1
		z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
		z = (z ^ (z >> 27)) * 0x94d049bb133111eb
		z ^= z >> 31
		s1 = (s1 << 17) | (s1 >> 47)
		s1 ^= z
		for b := 0; b < 8 && i < len(data); b++ {
			data[i] ^= byte(z >> (8 * b))
			i++
		}
	}
}

func seal(plain string) []byte {
	digest := sha256.Sum256([]byte("gtg-mask:" + plain))
	nonce := digest[:16]
	out := make([]byte, 16+len(plain))
	copy(out[:16], nonce)
	copy(out[16:], plain)
	xorStream(out[16:], out[:16])
	return out
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}

func main() {
	names := map[string]bool{}
	for _, file := range []string{"../../schema/builtin_api.tl", "../../schema/builtin_mtproto.tl", "../../schema/builtin_wire.tl"} {
		raw, err := os.ReadFile(file)
		if err != nil {
			fatalf("read %s: %v", file, err)
		}
		for _, line := range strings.Split(string(raw), "\n") {
			line = strings.TrimSpace(line)
			if m := namePattern.FindStringSubmatch(line); m != nil {
				names[m[1]] = true
			}
		}
	}
	type entry struct {
		ident string
		value string
	}
	var entries []entry
	for name := range names {
		if !strings.Contains(name, ".") {
			continue
		}
		entries = append(entries, entry{identFor(name), name})
	}
	for value, ident := range extraEntries {
		entries = append(entries, entry{ident, value})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].ident < entries[j].ident })
	seen := map[string]string{}
	var out strings.Builder
	out.WriteString("package mask\n\n")
	for _, e := range entries {
		if prev, dup := seen[e.ident]; dup {
			fatalf("ident collision %s: %q vs %q", e.ident, prev, e.value)
		}
		seen[e.ident] = e.value
		fmt.Fprintf(&out, "var %s = &S{data: []byte{", e.ident)
		for i, b := range seal(e.value) {
			if i > 0 {
				out.WriteString(", ")
			}
			fmt.Fprintf(&out, "%d", b)
		}
		out.WriteString("}}\n")
	}
	if err := os.WriteFile("z_generated.go", []byte(out.String()), 0o644); err != nil {
		fatalf("write z_generated.go: %v", err)
	}
	fmt.Printf("mask entries: %d\n", len(entries))
	_ = filepath.Separator
}

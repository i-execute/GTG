package core

import (
	"crypto/aes"
	"crypto/subtle"
	"encoding/binary"
	"errors"
)

var ErrMTProtoPadding = errors.New("gtg: MTProto plaintext must be AES block aligned")
var ErrMTProtoDestination = errors.New("gtg: MTProto destination capacity is too short")
var ErrMTProtoMessageKey = errors.New("gtg: MTProto message key mismatch")
var ErrMTProtoPacket = errors.New("gtg: MTProto packet rejected")

var nativeMTProtoOpenFused func(dst, src []byte, dec *[240]byte, iv *[32]byte, state *[8]uint32, first *[64]byte, hashes uintptr)

type MTProto struct {
	auth     [256]byte
	authID   [8]byte
	hash     sha256State
	key      [32]byte
	iv       [32]byte
	expected [16]byte
	actual   [16]byte
	engine   IGE
	batch    [4]IGEKeyStream
	padding  paddingRNG
	dkBlocks [128]byte
	dkState  [8]uint32
}

var nativeDerivePair func(*[128]byte, *[8]uint32, *[32]byte, *[32]byte)

type MTProtoSealStream struct {
	Box        *MTProto
	Dst        []byte
	Plaintext  []byte
	Direction  Direction
	MessageKey [16]byte
	Ciphertext []byte
}

type MTProtoOpenStream struct {
	Box        *MTProto
	Dst        []byte
	Ciphertext []byte
	MessageKey []byte
	Direction  Direction
	Plaintext  []byte
}

func NewMTProto(authKey []byte) (*MTProto, error) {
	if len(authKey) != 256 {
		return nil, ErrAuthKeySize
	}
	x := &MTProto{}
	copy(x.auth[:], authKey)
	id, err := AuthorizationKeyID(authKey)
	if err != nil {
		clear(x.auth[:])
		return nil, err
	}
	x.authID = id
	x.hash.reset()
	return x, nil
}

func (x *MTProto) Destroy() {
	clear(x.auth[:])
	clear(x.authID[:])
	clear(x.key[:])
	clear(x.iv[:])
	clear(x.expected[:])
	clear(x.actual[:])
	clear(x.engine.key[:])
	clear(x.engine.enc[:])
	clear(x.engine.dec[:])
	clear(x.batch[:])
	x.engine.block = nil
	x.padding.clear()
	x.hash.reset()
}

func (x *MTProto) Seal(dst, plaintext []byte, direction Direction) ([16]byte, []byte, error) {
	if len(plaintext)&15 != 0 {
		return [16]byte{}, nil, ErrMTProtoPadding
	}
	if cap(dst)-len(dst) < len(plaintext) {
		return [16]byte{}, nil, ErrMTProtoDestination
	}
	if direction > ServerToClient {
		return [16]byte{}, nil, errors.New("gtg: invalid MTProto direction")
	}
	x.messageKey(&x.expected, plaintext, direction)
	x.derive(&x.expected, direction)
	out := dst[:len(dst)+len(plaintext)]
	err := x.transform(out[len(dst):], plaintext, false)
	if err != nil {
		clear(out[len(dst):])
		clear(x.expected[:])
		return [16]byte{}, nil, err
	}
	messageKey := x.expected
	clear(x.expected[:])
	return messageKey, out, nil
}

func (x *MTProto) Open(dst, messageKey, ciphertext []byte, direction Direction) ([]byte, error) {
	if len(messageKey) != 16 {
		return nil, ErrMessageKeySize
	}
	if len(ciphertext)&15 != 0 {
		return nil, ErrMTProtoPadding
	}
	if cap(dst)-len(dst) < len(ciphertext) {
		return nil, ErrMTProtoDestination
	}
	if direction > ServerToClient {
		return nil, errors.New("gtg: invalid MTProto direction")
	}
	copy(x.expected[:], messageKey)
	x.derive(&x.expected, direction)
	out := dst[:len(dst)+len(ciphertext)]
	if !x.openFused(out[len(dst):], ciphertext, direction) {
		err := x.transform(out[len(dst):], ciphertext, true)
		if err != nil {
			clear(out[len(dst):])
			return nil, err
		}
		x.messageKey(&x.actual, out[len(dst):], direction)
	}
	valid := subtle.ConstantTimeCompare(x.actual[:], x.expected[:]) == 1
	clear(x.actual[:])
	clear(x.expected[:])
	if !valid {
		clear(out[len(dst):])
		return nil, ErrMTProtoMessageKey
	}
	return out, nil
}

func (x *MTProto) SealInPlace(packet []byte, direction Direction) ([]byte, error) {
	if direction > ServerToClient || len(packet) < 24 {
		return nil, ErrMTProtoPacket
	}
	plaintextLength := len(packet) - 24
	minimum := 12 + ((16 - (plaintextLength+12)&15) & 15)
	// The aligned minimum is 12..27, leaving at least three random choices.
	// This outbound policy does not constrain padding received from peers.
	const maxOutboundPadding = 64
	count := (maxOutboundPadding-minimum)/16 + 1
	random, err := x.padding.uint32()
	if err != nil {
		return nil, ErrMTProtoPacket
	}
	paddingLength := minimum + int(random%uint32(count))*16
	if paddingLength > cap(packet)-len(packet) {
		return nil, ErrMTProtoPacket
	}
	packet = packet[:len(packet)+paddingLength]
	payload := packet[24:]
	if err := x.padding.bytes(payload[plaintextLength:]); err != nil {
		clear(payload[plaintextLength:])
		return nil, ErrMTProtoPacket
	}
	x.messageKey(&x.expected, payload, direction)
	x.derive(&x.expected, direction)
	if err := x.transform(payload, payload, false); err != nil {
		clear(payload)
		clear(x.expected[:])
		return nil, ErrMTProtoPacket
	}
	copy(packet[:8], x.authID[:])
	copy(packet[8:24], x.expected[:])
	clear(x.expected[:])
	return packet, nil
}

func (x *MTProto) OpenInPlace(packet []byte, direction Direction) ([]byte, error) {
	if direction > ServerToClient || len(packet) < 40 || len(packet[24:])&15 != 0 {
		return nil, ErrMTProtoPacket
	}
	if subtle.ConstantTimeCompare(packet[:8], x.authID[:]) != 1 {
		return nil, ErrMTProtoPacket
	}
	payload := packet[24:]
	copy(x.expected[:], packet[8:24])
	x.derive(&x.expected, direction)
	if !x.openFused(payload, payload, direction) {
		if err := x.transform(payload, payload, true); err != nil {
			clear(payload)
			clear(x.expected[:])
			return nil, ErrMTProtoPacket
		}
		x.messageKey(&x.actual, payload, direction)
	}
	valid := subtle.ConstantTimeCompare(x.actual[:], x.expected[:])
	clear(x.actual[:])
	clear(x.expected[:])
	if valid != 1 {
		clear(payload)
		return nil, ErrMTProtoPacket
	}
	return payload, nil
}

func (x *MTProto) AuthorizationKeyID() [8]byte {
	return x.authID
}

func (x *MTProto) SealBatch(streams []MTProtoSealStream) error {
	if err := validateSealBatch(streams); err != nil {
		return err
	}
	if !batchDistinctSeal(streams) || nativeIGEPrepare == nil || len(streams) < 2 {
		return sealBatchSequential(streams)
	}
	processed := 0
	for len(streams)-processed >= 4 {
		if err := sealBatchGroup(streams[processed : processed+4]); err != nil {
			clearSealBatch(streams[:processed+4])
			return err
		}
		processed += 4
	}
	if len(streams)-processed >= 2 {
		if err := sealBatchGroup(streams[processed : processed+2]); err != nil {
			clearSealBatch(streams[:processed+2])
			return err
		}
		processed += 2
	}
	return sealBatchSequential(streams[processed:])
}

func sealBatchGroup(group []MTProtoSealStream) error {
	keys := &group[0].Box.batch
	for i := range group {
		stream := &group[i]
		stream.Box.messageKey(&stream.Box.expected, stream.Plaintext, stream.Direction)
		stream.Box.derive(&stream.Box.expected, stream.Direction)
		stream.Ciphertext = stream.Dst[:len(stream.Dst)+len(stream.Plaintext)]
		if err := stream.Box.prepareTransform(); err != nil {
			clear(keys[:])
			return err
		}
		keys[i] = IGEKeyStream{IGE: &stream.Box.engine, Dst: stream.Ciphertext[len(stream.Dst):], Src: stream.Plaintext, IV: stream.Box.iv[:]}
	}
	if err := EncryptBatchVaried(keys[:len(group)]); err != nil {
		clear(keys[:])
		return err
	}
	clear(keys[:])
	for i := range group {
		stream := &group[i]
		stream.MessageKey = stream.Box.expected
		clear(stream.Box.expected[:])
		stream.Box.finishTransform()
	}
	return nil
}

func (x *MTProto) OpenBatch(streams []MTProtoOpenStream) error {
	if err := validateOpenBatch(streams); err != nil {
		return err
	}
	if !batchDistinctOpen(streams) || nativeIGEPrepare == nil || len(streams) < 2 {
		return openBatchSequential(streams)
	}
	processed := 0
	for len(streams)-processed >= 4 {
		if err := openBatchGroup(streams[processed : processed+4]); err != nil {
			clearOpenBatch(streams[:processed+4])
			return err
		}
		processed += 4
	}
	if len(streams)-processed >= 2 {
		if err := openBatchGroup(streams[processed : processed+2]); err != nil {
			clearOpenBatch(streams[:processed+2])
			return err
		}
		processed += 2
	}
	if err := openBatchSequential(streams[processed:]); err != nil {
		clearOpenBatch(streams[:processed])
		return err
	}
	return nil
}

func openBatchGroup(group []MTProtoOpenStream) error {
	keys := &group[0].Box.batch
	for i := range group {
		stream := &group[i]
		copy(stream.Box.expected[:], stream.MessageKey)
		stream.Box.derive(&stream.Box.expected, stream.Direction)
		stream.Plaintext = stream.Dst[:len(stream.Dst)+len(stream.Ciphertext)]
		if err := stream.Box.prepareTransform(); err != nil {
			clear(keys[:])
			return err
		}
		keys[i] = IGEKeyStream{IGE: &stream.Box.engine, Dst: stream.Plaintext[len(stream.Dst):], Src: stream.Ciphertext, IV: stream.Box.iv[:]}
	}
	if err := DecryptBatchVaried(keys[:len(group)]); err != nil {
		clear(keys[:])
		return err
	}
	clear(keys[:])
	valid := 1
	for i := range group {
		stream := &group[i]
		stream.Box.messageKey(&stream.Box.actual, stream.Plaintext[len(stream.Dst):], stream.Direction)
		valid &= subtle.ConstantTimeCompare(stream.Box.actual[:], stream.Box.expected[:])
		clear(stream.Box.actual[:])
		clear(stream.Box.expected[:])
		stream.Box.finishTransform()
	}
	if valid != 1 {
		return ErrMTProtoMessageKey
	}
	return nil
}

func validateSealBatch(streams []MTProtoSealStream) error {
	for i := range streams {
		stream := &streams[i]
		if stream.Box == nil {
			return ErrAuthKeySize
		}
		if len(stream.Plaintext)&15 != 0 {
			return ErrMTProtoPadding
		}
		if cap(stream.Dst)-len(stream.Dst) < len(stream.Plaintext) {
			return ErrMTProtoDestination
		}
		if stream.Direction > ServerToClient {
			return ErrMTProtoPacket
		}
	}
	return nil
}

func validateOpenBatch(streams []MTProtoOpenStream) error {
	for i := range streams {
		stream := &streams[i]
		if stream.Box == nil {
			return ErrAuthKeySize
		}
		if len(stream.MessageKey) != 16 {
			return ErrMessageKeySize
		}
		if len(stream.Ciphertext)&15 != 0 {
			return ErrMTProtoPadding
		}
		if cap(stream.Dst)-len(stream.Dst) < len(stream.Ciphertext) {
			return ErrMTProtoDestination
		}
		if stream.Direction > ServerToClient {
			return ErrMTProtoPacket
		}
	}
	return nil
}

func batchDistinctSeal(streams []MTProtoSealStream) bool {
	for i := range streams {
		for j := 0; j < i; j++ {
			if streams[i].Box == streams[j].Box {
				return false
			}
		}
	}
	return true
}

func batchDistinctOpen(streams []MTProtoOpenStream) bool {
	for i := range streams {
		for j := 0; j < i; j++ {
			if streams[i].Box == streams[j].Box {
				return false
			}
		}
	}
	return true
}

func sealBatchSequential(streams []MTProtoSealStream) error {
	for i := range streams {
		stream := &streams[i]
		messageKey, ciphertext, err := stream.Box.Seal(stream.Dst, stream.Plaintext, stream.Direction)
		if err != nil {
			return err
		}
		stream.MessageKey = messageKey
		stream.Ciphertext = ciphertext
	}
	return nil
}

func openBatchSequential(streams []MTProtoOpenStream) error {
	for i := range streams {
		stream := &streams[i]
		plaintext, err := stream.Box.Open(stream.Dst, stream.MessageKey, stream.Ciphertext, stream.Direction)
		if err != nil {
			clearOpenBatch(streams[:i+1])
			return err
		}
		stream.Plaintext = plaintext
	}
	return nil
}

func clearSealBatch(streams []MTProtoSealStream) {
	for i := range streams {
		stream := &streams[i]
		if stream.Box != nil {
			clear(stream.Box.expected[:])
			stream.Box.finishTransform()
		}
		clear(stream.Ciphertext)
	}
}

func clearOpenBatch(streams []MTProtoOpenStream) {
	for i := range streams {
		stream := &streams[i]
		if stream.Box != nil {
			clear(stream.Box.actual[:])
			clear(stream.Box.expected[:])
			stream.Box.finishTransform()
		}
		clear(stream.Plaintext)
		stream.Plaintext = nil
	}
}

func (x *MTProto) messageKey(out *[16]byte, plaintext []byte, direction Direction) {
	offset := int(direction) * 8
	x.hash.h = sha256InitialState()
	copy(x.hash.x[:32], x.auth[88+offset:120+offset])
	x.hash.nx = 32
	x.hash.length = 32
	x.hash.write(plaintext)
	x.hash.sumMessageKey(out)
}

func (x *MTProto) derive(messageKey *[16]byte, direction Direction) {
	offset := int(direction) * 8
	if nativeDerivePair != nil {
		b := &x.dkBlocks
		copy(b[0:16], messageKey[:])
		copy(b[16:52], x.auth[offset:offset+36])
		b[52] = 0x80
		clear(b[53:56])
		binary.BigEndian.PutUint64(b[56:64], 52*8)
		copy(b[64:100], x.auth[40+offset:76+offset])
		copy(b[100:116], messageKey[:])
		b[116] = 0x80
		clear(b[117:120])
		binary.BigEndian.PutUint64(b[120:128], 52*8)
		x.dkState = sha256InitialState()
		nativeDerivePair(b, &x.dkState, &x.key, &x.iv)
		clear(b[:])
		clear(x.dkState[:])
		return
	}
	block := &x.hash.x
	copy(block[:16], messageKey[:])
	copy(block[16:52], x.auth[offset:offset+36])
	block[52] = 0x80
	clear(block[53:56])
	binary.BigEndian.PutUint64(block[56:], 52*8)
	x.hash.h = sha256InitialState()
	x.hash.block(block[:])
	binary.BigEndian.PutUint32(x.key[0:4], x.hash.h[0])
	binary.BigEndian.PutUint32(x.key[4:8], x.hash.h[1])
	binary.BigEndian.PutUint32(x.iv[8:12], x.hash.h[2])
	binary.BigEndian.PutUint32(x.iv[12:16], x.hash.h[3])
	binary.BigEndian.PutUint32(x.iv[16:20], x.hash.h[4])
	binary.BigEndian.PutUint32(x.iv[20:24], x.hash.h[5])
	binary.BigEndian.PutUint32(x.key[24:28], x.hash.h[6])
	binary.BigEndian.PutUint32(x.key[28:32], x.hash.h[7])

	copy(block[:36], x.auth[40+offset:76+offset])
	copy(block[36:52], messageKey[:])
	x.hash.h = sha256InitialState()
	x.hash.block(block[:])
	binary.BigEndian.PutUint32(x.iv[0:4], x.hash.h[0])
	binary.BigEndian.PutUint32(x.iv[4:8], x.hash.h[1])
	binary.BigEndian.PutUint32(x.key[8:12], x.hash.h[2])
	binary.BigEndian.PutUint32(x.key[12:16], x.hash.h[3])
	binary.BigEndian.PutUint32(x.key[16:20], x.hash.h[4])
	binary.BigEndian.PutUint32(x.key[20:24], x.hash.h[5])
	binary.BigEndian.PutUint32(x.iv[24:28], x.hash.h[6])
	binary.BigEndian.PutUint32(x.iv[28:32], x.hash.h[7])
	clear(block[:])
}

func (x *MTProto) openFused(dst, src []byte, direction Direction) bool {
	if nativeMTProtoOpenFused == nil || nativeIGEPrepare == nil || nativeSHA256Block == nil || !sha256StateUseNative || len(src) < 32 {
		return false
	}
	if err := x.prepareTransform(); err != nil {
		return false
	}
	offset := int(direction) * 8
	x.hash.reset()
	copy(x.hash.x[:32], x.auth[88+offset:120+offset])
	hashes := uintptr((len(src) + 32) / 64)
	nativeMTProtoOpenFused(dst, src, &x.engine.dec, &x.iv, &x.hash.h, &x.hash.x, hashes)
	remainder := (len(src) + 32) & 63
	x.hash.length = uint64(len(src) + 32)
	x.hash.nx = remainder
	clear(x.hash.x[:])
	if remainder != 0 {
		copy(x.hash.x[:], dst[len(dst)-remainder:])
	}
	x.hash.sumMessageKey(&x.actual)
	x.finishTransform()
	return true
}

func (x *MTProto) transform(dst, src []byte, decrypt bool) error {
	if len(src) == 0 {
		return nil
	}
	if !decrypt && nativeIGEPrepareEnc != nil {
		nativeIGEPrepareEnc(&x.key, &x.engine.enc)
		nativeIGEEncrypt(dst, src, &x.engine.enc, &x.iv)
		clear(x.engine.enc[:])
		clear(x.key[:])
		clear(x.iv[:])
		return nil
	}
	if decrypt && nativeIGEPrepare != nil {
		nativeIGEPrepare(&x.key, &x.engine.enc, &x.engine.dec)
		nativeIGEDecrypt(dst, src, &x.engine.dec, &x.iv)
		clear(x.engine.enc[:])
		clear(x.engine.dec[:])
		clear(x.key[:])
		clear(x.iv[:])
		return nil
	}
	if err := x.prepareTransform(); err != nil {
		return err
	}
	defer x.finishTransform()
	return x.engine.transform(dst, src, x.iv[:], decrypt)
}

func (x *MTProto) prepareTransform() error {
	if nativeIGEPrepare != nil {
		nativeIGEPrepare(&x.key, &x.engine.enc, &x.engine.dec)
		return nil
	}
	block, err := aes.NewCipher(x.key[:])
	if err != nil {
		return err
	}
	x.engine.block = block
	return nil
}

func (x *MTProto) finishTransform() {
	x.engine.block = nil
	clear(x.engine.key[:])
	clear(x.engine.enc[:])
	clear(x.engine.dec[:])
	clear(x.key[:])
	clear(x.iv[:])
}

package secret

import (
	"crypto/rand"
	"runtime"
	"sync"
)

type Box struct {
	mu     sync.Mutex
	data   []byte
	mask   []byte
	locked bool
}

func New(plain []byte) *Box {
	box := &Box{data: make([]byte, len(plain)), mask: make([]byte, len(plain))}
	copy(box.data, plain)
	if _, err := rand.Read(box.mask); err != nil {
		for index := range box.mask {
			box.mask[index] = 0xa5
		}
	}
	for index := range box.data {
		box.data[index] ^= box.mask[index]
	}
	box.locked = lockMemory(box.data, box.mask)
	runtime.KeepAlive(plain)
	return box
}

func (b *Box) Len() int {
	if b == nil {
		return 0
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.data)
}

func (b *Box) Reveal() []byte {
	if b == nil {
		return nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.data == nil {
		return nil
	}
	out := make([]byte, len(b.data))
	for index := range b.data {
		out[index] = b.data[index] ^ b.mask[index]
	}
	return out
}

func (b *Box) Use(fn func([]byte) error) error {
	plain := b.Reveal()
	defer Zeroize(plain)
	return fn(plain)
}

func (b *Box) Compute(fn func([]byte) ([]byte, error)) ([]byte, error) {
	plain := b.Reveal()
	defer Zeroize(plain)
	return fn(plain)
}

func (b *Box) Zeroize() {
	if b == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.locked {
		unlockMemory(b.data, b.mask)
		b.locked = false
	}
	Zeroize(b.data)
	Zeroize(b.mask)
	b.data = nil
	b.mask = nil
}

func Zeroize(buf []byte) {
	for index := range buf {
		buf[index] = 0
	}
	runtime.KeepAlive(buf)
}

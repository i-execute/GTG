package client

import (
	"math"
	"sync"

	"github.com/i-execute/GTG/core"
	"github.com/i-execute/GTG/tlpack"
	"github.com/i-execute/GTG/views"
)

const cdnLookaheadHashes = 256

type cdnHashBook struct {
	mu    sync.Mutex
	next  int64
	byOff map[int64]core.CDNFileHash
}

func newCDNHashBook(initial []tlpack.Value) *cdnHashBook {
	b := &cdnHashBook{byOff: make(map[int64]core.CDNFileHash, min(len(initial), cdnLookaheadHashes))}
	b.addList(initial)
	return b
}

func (b *cdnHashBook) addList(list []tlpack.Value) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, v := range list {
		obj, ok := v.Object()
		if !ok {
			continue
		}
		item, ok := views.FileHashOf(obj)
		if !ok {
			continue
		}
		off, okOff := item.Offset()
		lim, okLim := item.Limit()
		if !okOff || !okLim || off < b.next || lim <= 0 || off > math.MaxInt64-int64(lim) {
			continue
		}
		full := len(b.byOff) == cdnLookaheadHashes
		_, present := b.byOff[off]
		if full && !present && off != b.next {
			continue
		}
		hash, ok := item.Hash()
		if !ok || len(hash) != 32 {
			continue
		}
		if full && !present {
			for k := range b.byOff {
				delete(b.byOff, k)
				break
			}
		}
		h := core.CDNFileHash{Offset: off, Limit: int(lim)}
		copy(h.Hash[:], hash)
		b.byOff[off] = h
	}
}

func (b *cdnHashBook) take(offset int64) (core.CDNFileHash, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	h, ok := b.byOff[offset]
	if ok {
		delete(b.byOff, offset)
		b.next = offset + int64(h.Limit)
	}
	return h, ok
}

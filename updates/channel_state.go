package updates

import (
	"encoding/binary"
	"math"
	"sort"

	"github.com/i-execute/GTG/vault"
)

const MaxChannelCheckpoints = 1 << 16
const MaxStoredChannelCheckpoints = (vault.MaxSecretBytes - 24) / 12

func (x *State) channelCapacity() int {
	if x.vaultBound {
		return MaxStoredChannelCheckpoints
	}
	return MaxChannelCheckpoints
}

func (x *State) fitsVault() bool {
	return x.channels == nil || len(x.channels.pts)+len(x.channels.pending) <= MaxStoredChannelCheckpoints
}

func (x *State) EnableVaultPersistence() error {
	if x == nil {
		return ErrState
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if !x.fitsVault() {
		return ErrState
	}
	x.vaultBound = true
	return nil
}

type channelCheckpoints struct {
	pts     map[int64]int
	pending map[int64]int
}

func (x *State) reserveChannel(id int64) (bool, error) {
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.channels == nil {
		x.channels = &channelCheckpoints{pts: make(map[int64]int)}
	}
	c := x.channels
	if _, known := c.pts[id]; known {
		return false, nil
	}
	if c.pending[id] == 0 && len(c.pts)+len(c.pending) >= x.channelCapacity() {
		return false, ErrState
	}
	if c.pending == nil {
		c.pending = make(map[int64]int)
	}
	c.pending[id]++
	return true, nil
}

func (x *State) releaseChannel(id int64) {
	x.mu.Lock()
	defer x.mu.Unlock()
	p := x.channels.pending
	if p[id] <= 1 {
		delete(p, id)
	} else {
		p[id]--
	}
}

func (x *State) ChannelPTS(id int64) (int, bool) {
	if x == nil || id <= 0 {
		return 0, false
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.channels == nil {
		return 0, false
	}
	n, ok := x.channels.pts[id]
	return n, ok
}

func (x *State) SetChannelPTS(id int64, n int) error {
	if x == nil || id <= 0 || n < 1 || n > math.MaxInt32 {
		return ErrState
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.channels == nil {
		x.channels = &channelCheckpoints{pts: make(map[int64]int)}
	}
	old, exists := x.channels.pts[id]
	if (exists && n < old) || (!exists && x.channels.pending[id] == 0 && len(x.channels.pts)+len(x.channels.pending) >= x.channelCapacity()) {
		return ErrState
	}
	delete(x.channels.pending, id)
	x.channels.pts[id] = n
	return nil
}

func (x *State) storedStateLocked() ([]byte, error) {
	s := x.snapshot
	if !valid(s) {
		return nil, ErrState
	}
	data := encode(s)
	if x.channels == nil || len(x.channels.pts) == 0 {
		return data, nil
	}
	keys := make([]int64, 0, len(x.channels.pts))
	for id := range x.channels.pts {
		keys = append(keys, id)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	data[0] = 2
	data = binary.LittleEndian.AppendUint32(data, uint32(len(keys)))
	for _, id := range keys {
		data = binary.LittleEndian.AppendUint64(data, uint64(id))
		data = binary.LittleEndian.AppendUint32(data, uint32(x.channels.pts[id]))
	}
	return data, nil
}

func decodeStoredState(data []byte) (*State, error) {
	if len(data) == 20 {
		v, e := decode(data)
		if e != nil {
			return nil, e
		}
		return New(v)
	}
	if len(data) < 24 || data[0] != 2 {
		return nil, ErrState
	}
	n := binary.LittleEndian.Uint32(data[20:24])
	if n == 0 || n > MaxStoredChannelCheckpoints || len(data) != 24+12*int(n) {
		return nil, ErrState
	}
	var header [20]byte
	copy(header[:], data[:20])
	header[0] = 1
	s, e := decode(header[:])
	if e != nil {
		return nil, e
	}
	state, e := New(s)
	if e != nil {
		return nil, e
	}
	var last int64
	for i := 24; i < len(data); i += 12 {
		id := int64(binary.LittleEndian.Uint64(data[i : i+8]))
		pts := binary.LittleEndian.Uint32(data[i+8 : i+12])
		if id <= last || pts > math.MaxInt32 {
			return nil, ErrState
		}
		if e = state.SetChannelPTS(id, int(pts)); e != nil {
			return nil, e
		}
		last = id
	}
	return state, nil
}

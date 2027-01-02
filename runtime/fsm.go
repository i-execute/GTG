package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/i-execute/GTG/vault"
)

var ErrFSM = errors.New("gtg runtime: fsm rejected")

type State string

type DialogueKey struct {
	Transport Transport
	ChatID    int64
	UserID    int64
}

type Dialogue struct {
	State     State
	Data      map[string][]byte
	UpdatedAt time.Time
	ExpiresAt time.Time
}

type DialogueStore interface {
	Load(DialogueKey) (Dialogue, bool, error)
	Save(DialogueKey, Dialogue) error
	Delete(DialogueKey) error
}

type TransitionHandler func(context.Context, *Dialogue, Update) error
type FSMOption func(*FSM) error

type transition struct {
	from    State
	to      State
	filter  Filter
	handler TransitionHandler
}

type FSM struct {
	mu            sync.Mutex
	storeGate     chan struct{}
	lanes         map[DialogueKey]*dialogueLane
	store         DialogueStore
	isolatedStore bool
	timeout       time.Duration
	now           func() time.Time
	transitions   []transition
}

type MemoryStore struct {
	mu     sync.RWMutex
	values map[DialogueKey]Dialogue
}

type VaultStore struct {
	value  *vault.Vault
	prefix string
}

type vaultDialogue struct {
	Version int               `json:"version"`
	State   State             `json:"state"`
	Data    map[string][]byte `json:"data"`
	Updated int64             `json:"updated"`
	Expires int64             `json:"expires"`
}

func WithClock(now func() time.Time) FSMOption {
	return func(fsm *FSM) error {
		if now == nil {
			return ErrFSM
		}
		fsm.now = now
		return nil
	}
}

func NewFSM(store DialogueStore, timeout time.Duration, options ...FSMOption) (*FSM, error) {
	if store == nil || timeout <= 0 || timeout > 24*time.Hour {
		return nil, ErrFSM
	}
	result := &FSM{store: store, storeGate: make(chan struct{}, 1), timeout: timeout, now: time.Now}
	switch store.(type) {
	case *MemoryStore, *VaultStore:
		result.isolatedStore = true
	}
	for _, option := range options {
		if option == nil {
			return nil, ErrFSM
		}
		if err := option(result); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{values: make(map[DialogueKey]Dialogue)}
}

func NewVaultStore(value *vault.Vault, prefix string) (*VaultStore, error) {
	if value == nil || prefix == "" || len(prefix) > 128 {
		return nil, ErrFSM
	}
	return &VaultStore{value: value, prefix: prefix}, nil
}

func (x *FSM) Transition(from, to State, filter Filter, handler TransitionHandler) error {
	if x == nil || !validState(from) || !validState(to) || handler == nil {
		return ErrFSM
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	x.transitions = append(x.transitions, transition{from: from, to: to, filter: filter, handler: handler})
	return nil
}

func (x *FSM) Begin(ctx context.Context, key DialogueKey, state State, data map[string][]byte) (Dialogue, error) {
	if x == nil || ctx == nil || !validKey(key) || !validState(state) {
		return Dialogue{}, ErrFSM
	}
	if err := ctx.Err(); err != nil {
		return Dialogue{}, err
	}
	unlock, e := x.acquire(ctx, key)
	if e != nil {
		return Dialogue{}, e
	}
	defer unlock()
	if err := x.acquireStore(ctx); err != nil {
		return Dialogue{}, err
	}
	defer x.releaseStore()
	now := x.now().UTC()
	result := Dialogue{State: state, Data: copyData(data), UpdatedAt: now, ExpiresAt: now.Add(x.timeout)}
	if err := x.store.Save(key, result); err != nil {
		return Dialogue{}, err
	}
	return copyDialogue(result), nil
}

func (x *FSM) Get(ctx context.Context, key DialogueKey) (Dialogue, bool, error) {
	if x == nil || ctx == nil || !validKey(key) {
		return Dialogue{}, false, ErrFSM
	}
	if err := ctx.Err(); err != nil {
		return Dialogue{}, false, err
	}
	if err := x.acquireStore(ctx); err != nil {
		return Dialogue{}, false, err
	}
	defer x.releaseStore()
	value, ok, err := x.store.Load(key)
	if err != nil || !ok {
		return Dialogue{}, ok, err
	}
	if err := ctx.Err(); err != nil {
		return Dialogue{}, false, err
	}
	if x.expired(value, x.now()) {
		if err := x.store.Delete(key); err != nil {
			return Dialogue{}, false, err
		}
		return Dialogue{}, false, nil
	}
	if x.isolatedStore {
		return value, true, nil
	}
	return copyDialogue(value), true, nil
}

func (x *FSM) Handle(ctx context.Context, key DialogueKey, update Update) (Dialogue, bool, error) {
	if x == nil || ctx == nil || !validKey(key) {
		return Dialogue{}, false, ErrFSM
	}
	if err := ctx.Err(); err != nil {
		return Dialogue{}, false, err
	}
	unlock, e := x.acquire(ctx, key)
	if e != nil {
		return Dialogue{}, false, e
	}
	defer unlock()
	value, ok, err := x.Get(ctx, key)
	if err != nil || !ok {
		return Dialogue{}, false, err
	}
	x.mu.Lock()
	transitions := x.transitions
	x.mu.Unlock()
	for _, transition := range transitions {
		if transition.from != value.State || transition.filter != nil && !transition.filter(update) {
			continue
		}
		candidate := value
		if err := transition.handler(context.WithValue(ctx, fsmScope{x}, true), &candidate, update); err != nil {
			return Dialogue{}, false, err
		}
		candidate.State = transition.to
		if err := x.acquireStore(ctx); err != nil {
			return Dialogue{}, false, err
		}
		defer x.releaseStore()
		now := x.now().UTC()
		candidate.UpdatedAt = now
		candidate.ExpiresAt = now.Add(x.timeout)
		committed := candidate
		if !x.isolatedStore {
			committed = copyDialogue(candidate)
		}
		if err := x.store.Save(key, committed); err != nil {
			return Dialogue{}, false, err
		}
		return copyDialogue(candidate), true, nil
	}
	return value, false, nil
}

func (x *FSM) Reset(ctx context.Context, key DialogueKey) error {
	if x == nil || ctx == nil || !validKey(key) {
		return ErrFSM
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	unlock, e := x.acquire(ctx, key)
	if e != nil {
		return e
	}
	defer unlock()
	if err := x.acquireStore(ctx); err != nil {
		return err
	}
	defer x.releaseStore()
	return x.store.Delete(key)
}

func (x *Dialogue) Set(name string, value []byte) error {
	if x == nil || name == "" || len(name) > 256 || len(value) > 64<<10 {
		return ErrFSM
	}
	if x.Data == nil {
		x.Data = make(map[string][]byte)
	}
	x.Data[name] = append([]byte(nil), value...)
	return nil
}

func (x Dialogue) Value(name string) ([]byte, bool) {
	value, ok := x.Data[name]
	return append([]byte(nil), value...), ok
}

func (x *MemoryStore) Load(key DialogueKey) (Dialogue, bool, error) {
	if x == nil {
		return Dialogue{}, false, ErrFSM
	}
	x.mu.RLock()
	defer x.mu.RUnlock()
	value, ok := x.values[key]
	return copyDialogue(value), ok, nil
}

func (x *MemoryStore) Save(key DialogueKey, value Dialogue) error {
	if x == nil || !validKey(key) || !validDialogue(value) {
		return ErrFSM
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.values == nil {
		x.values = make(map[DialogueKey]Dialogue)
	}
	x.values[key] = copyDialogue(value)
	return nil
}

func (x *MemoryStore) Delete(key DialogueKey) error {
	if x == nil || !validKey(key) {
		return ErrFSM
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	delete(x.values, key)
	return nil
}

func (x *VaultStore) Load(key DialogueKey) (Dialogue, bool, error) {
	if x == nil || x.value == nil || !validKey(key) {
		return Dialogue{}, false, ErrFSM
	}
	secret, err := x.value.Get(x.name(key))
	if errors.Is(err, vault.ErrSecret) {
		return Dialogue{}, false, nil
	}
	if err != nil {
		return Dialogue{}, false, err
	}
	data, err := secret.Bytes()
	secret.Destroy()
	if err != nil {
		return Dialogue{}, false, err
	}
	defer clear(data)
	var encoded vaultDialogue
	if json.Unmarshal(data, &encoded) != nil || encoded.Version != 1 {
		return Dialogue{}, false, ErrFSM
	}
	if encoded.Data == nil {
		encoded.Data = make(map[string][]byte)
	}
	value := Dialogue{State: encoded.State, Data: encoded.Data, UpdatedAt: time.Unix(0, encoded.Updated).UTC(), ExpiresAt: time.Unix(0, encoded.Expires).UTC()}
	if !validDialogue(value) {
		return Dialogue{}, false, ErrFSM
	}
	return value, true, nil
}

func (x *VaultStore) Save(key DialogueKey, value Dialogue) error {
	if x == nil || x.value == nil || !validKey(key) || !validDialogue(value) {
		return ErrFSM
	}
	if !utf8.ValidString(string(value.State)) ||
		!time.Unix(0, value.UpdatedAt.UnixNano()).Equal(value.UpdatedAt) ||
		!time.Unix(0, value.ExpiresAt.UnixNano()).Equal(value.ExpiresAt) {
		return ErrFSM
	}
	for name := range value.Data {
		if !utf8.ValidString(name) {
			return ErrFSM
		}
	}
	encoded, err := json.Marshal(vaultDialogue{Version: 1, State: value.State, Data: copyData(value.Data), Updated: value.UpdatedAt.UnixNano(), Expires: value.ExpiresAt.UnixNano()})
	if err != nil {
		return err
	}
	defer clear(encoded)
	if len(encoded) == 0 || len(encoded) > 64<<10 {
		return ErrFSM
	}
	return x.value.Put(x.name(key), encoded)
}

func (x *VaultStore) Delete(key DialogueKey) error {
	if x == nil || x.value == nil || !validKey(key) {
		return ErrFSM
	}
	err := x.value.Delete(x.name(key))
	if errors.Is(err, vault.ErrSecret) {
		return nil
	}
	return err
}

func (x *VaultStore) name(key DialogueKey) string {
	return fmt.Sprintf("%s/%d/%d/%d", x.prefix, key.Transport, key.ChatID, key.UserID)
}

func copyDialogue(value Dialogue) Dialogue {
	value.Data = copyData(value.Data)
	return value
}

func copyData(value map[string][]byte) map[string][]byte {
	result := make(map[string][]byte, len(value))
	for name, data := range value {
		result[name] = append([]byte(nil), data...)
	}
	return result
}

func validKey(value DialogueKey) bool {
	return (value.Transport == TransportBotAPI || value.Transport == TransportMTProto) && value.ChatID != 0 && value.UserID != 0
}

func validState(value State) bool {
	return value != "" && len(value) <= 256
}

func validDialogue(value Dialogue) bool {
	if !validState(value.State) || value.UpdatedAt.IsZero() || value.ExpiresAt.IsZero() || !value.ExpiresAt.After(value.UpdatedAt) {
		return false
	}
	for name, data := range value.Data {
		if name == "" || len(name) > 256 || len(data) > 64<<10 {
			return false
		}
	}
	return true
}

func (x *FSM) expired(value Dialogue, now time.Time) bool {
	return !value.ExpiresAt.After(now)
}

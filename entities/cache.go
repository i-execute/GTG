package entities

import (
	"cmp"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"sync"

	"github.com/i-execute/GTG/vault"
)

var (
	ErrEntity        = errors.New("gtg: invalid entity")
	ErrPeerNotFound  = errors.New("gtg: peer not found")
	ErrAmbiguousPeer = errors.New("gtg: ambiguous peer")
)

type Kind uint8

const (
	User Kind = iota + 1
	Chat
	Channel
)

type Entity struct {
	ID         int64  `json:"id"`
	AccessHash int64  `json:"access_hash"`
	Username   string `json:"username"`
	Phone      string `json:"phone"`
	Kind       Kind   `json:"kind"`
	Min        bool   `json:"min"`
}

type peerKey struct {
	kind Kind
	id   int64
}

const channelMark int64 = 1000000000000

func validRawID(kind Kind, id int64) bool {
	if id < 1 {
		return false
	}
	switch kind {
	case User:
		return id <= 0xffffffffff
	case Chat:
		return id < channelMark
	case Channel:
		return id <= 997852516352 || (1002147483649 <= id && id <= 3000000000000)
	}
	return false
}

func markedKey(id int64) (peerKey, bool) {
	var k peerKey
	switch {
	case id > 0:
		k = peerKey{User, id}
	case id < 0 && id > -channelMark:
		k = peerKey{Chat, -id}
	case id < -channelMark:
		k = peerKey{Channel, -(id + channelMark)}
	}
	return k, validRawID(k.kind, k.id)
}

type Cache struct {
	mu         sync.RWMutex
	byID       map[peerKey]Entity
	byUsername map[string]map[peerKey]struct{}
}

func New() *Cache { return &Cache{} }

func (x *Cache) Put(value Entity) error { return x.put(value, false) }

func (x *Cache) put(value Entity, merge bool) error {
	if value.ID < 0 {
		key, ok := markedKey(value.ID)
		if !ok || key.kind != value.Kind {
			return ErrEntity
		}
		value.ID = key.id
	}
	if x == nil || !valid(value) {
		return ErrEntity
	}
	value.Username = normalize(value.Username)
	k := peerKey{value.Kind, value.ID}
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.byID == nil {
		x.byID = make(map[peerKey]Entity)
		x.byUsername = make(map[string]map[peerKey]struct{})
	}
	if previous, ok := x.byID[k]; ok {
		if merge {
			value = mergeEntity(previous, value)
		}
		if previous.Username != value.Username {
			x.removeAlias(previous.Username, k)
		}
	}
	x.byID[k] = value
	if name := value.Username; name != "" {
		if x.byUsername[name] == nil {
			x.byUsername[name] = make(map[peerKey]struct{})
		}
		x.byUsername[name][k] = struct{}{}
	}
	return nil
}

func (x *Cache) removeAlias(name string, k peerKey) {
	if name == "" {
		return
	}
	owners := x.byUsername[name]
	delete(owners, k)
	if len(owners) == 0 {
		delete(x.byUsername, name)
	}
}

func (x *Cache) resolveID(id int64) (Entity, error) {
	if id < 0 {
		if k, ok := markedKey(id); ok {
			if v, found := x.byID[k]; found {
				return v, nil
			}
		}
		return Entity{}, ErrPeerNotFound
	}
	var match Entity
	for kind := User; kind <= Channel; kind++ {
		if v, ok := x.byID[peerKey{kind, id}]; ok {
			if match.Kind != 0 {
				return Entity{}, ErrAmbiguousPeer
			}
			match = v
		}
	}
	if match.Kind == 0 {
		return Entity{}, ErrPeerNotFound
	}
	return match, nil
}

func (x *Cache) ResolveID(id int64) (Entity, error) {
	if x == nil {
		return Entity{}, ErrPeerNotFound
	}
	x.mu.RLock()
	defer x.mu.RUnlock()
	return x.resolveID(id)
}

func (x *Cache) GetID(id int64) (Entity, bool) {
	value, err := x.ResolveID(id)
	return value, err == nil
}

func (x *Cache) GetKind(kind Kind, id int64) (Entity, bool) {
	if x == nil || !validRawID(kind, id) {
		return Entity{}, false
	}
	x.mu.RLock()
	defer x.mu.RUnlock()
	v, ok := x.byID[peerKey{kind, id}]
	return v, ok
}

func (x *Cache) GetMarkedID(id int64) (Entity, bool) {
	k, ok := markedKey(id)
	if !ok {
		return Entity{}, false
	}
	return x.GetKind(k.kind, k.id)
}

func (x *Cache) ResolveUsername(username string) (Entity, error) {
	if x == nil {
		return Entity{}, ErrPeerNotFound
	}
	name := normalize(username)
	x.mu.RLock()
	defer x.mu.RUnlock()
	owners := x.byUsername[name]
	if len(owners) > 1 {
		return Entity{}, ErrAmbiguousPeer
	}
	for k := range owners {
		return x.byID[k], nil
	}
	return Entity{}, ErrPeerNotFound
}

func (x *Cache) GetUsername(username string) (Entity, bool) {
	value, err := x.ResolveUsername(username)
	return value, err == nil
}

func (x *Cache) deleteKind(kind Kind, id int64) bool {
	k := peerKey{kind, id}
	v, ok := x.byID[k]
	if !ok {
		return false
	}
	delete(x.byID, k)
	x.removeAlias(v.Username, k)
	return true
}

func (x *Cache) DeleteKind(kind Kind, id int64) bool {
	if x == nil {
		return false
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	return x.deleteKind(kind, id)
}

func (x *Cache) Delete(id int64) {
	if x == nil {
		return
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if v, err := x.resolveID(id); err == nil {
		x.deleteKind(v.Kind, v.ID)
	}
}

func (x *Cache) Snapshot() []Entity {
	if x == nil {
		return nil
	}
	x.mu.RLock()
	result := make([]Entity, 0, len(x.byID))
	for _, value := range x.byID {
		result = append(result, value)
	}
	x.mu.RUnlock()
	slices.SortFunc(result, func(a, b Entity) int {
		if byID := cmp.Compare(a.ID, b.ID); byID != 0 {
			return byID
		}
		return cmp.Compare(a.Kind, b.Kind)
	})
	return result
}

func (x *Cache) Store(target *vault.Vault, name string) error {
	if x == nil || target == nil || name == "" {
		return ErrEntity
	}
	data, err := json.Marshal(x.Snapshot())
	if err != nil {
		return err
	}
	err = target.Put("entities-"+name, data)
	clear(data)
	return err
}

func Load(target *vault.Vault, name string) (*Cache, error) {
	if target == nil || name == "" {
		return nil, ErrEntity
	}
	secret, err := target.Get("entities-" + name)
	if err != nil {
		return nil, err
	}
	data, err := secret.Bytes()
	secret.Destroy()
	if err != nil {
		return nil, err
	}
	var values []Entity
	err = json.Unmarshal(data, &values)
	clear(data)
	if err != nil {
		return nil, ErrEntity
	}
	result := New()
	for _, value := range values {
		if err := result.Put(value); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func valid(value Entity) bool {
	return validRawID(value.Kind, value.ID) && !strings.ContainsAny(value.Username, "\x00 \t\r\n") && !strings.ContainsAny(value.Phone, "\x00\r\n")
}

func normalize(value string) string {
	return strings.ToLower(strings.TrimPrefix(strings.TrimSpace(value), "@"))
}

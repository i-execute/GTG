package entities

import (
	"strings"

	"github.com/i-execute/GTG/tlpack"
	"github.com/i-execute/GTG/views"
)

// IngestObject recursively extracts User, Chat, and Channel entities from any
// decoded tlpack.Object (including Updates, Dialogs, ResolvedPeer, Messages)
// without losing non-min access hashes.
func (x *Cache) IngestObject(obj *tlpack.Object) error {
	if x == nil {
		return ErrEntity
	}
	if obj == nil || obj.Plan() == nil {
		return nil
	}
	if entity, ok := objectEntity(obj); ok {
		if err := x.put(entity, true); err != nil {
			return err
		}
	}
	for i := 0; i < obj.Len(); i++ {
		val, ok := obj.ValueAt(i)
		if !ok {
			continue
		}
		if err := x.ingestObjectValue(val); err != nil {
			return err
		}
	}
	return nil
}

func (x *Cache) ingestObjectValue(val tlpack.Value) error {
	switch val.Kind() {
	case tlpack.KindObject:
		if sub, ok := val.Object(); ok {
			return x.IngestObject(sub)
		}
	case tlpack.KindList:
		if list, ok := val.List(); ok {
			for _, item := range list {
				if err := x.ingestObjectValue(item); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func objectEntity(obj *tlpack.Object) (Entity, bool) {
	if obj == nil || obj.Plan() == nil {
		return Entity{}, false
	}
	switch obj.Plan().Name {
	case "user":
		u, ok := views.UserOf(obj)
		if !ok {
			return Entity{}, false
		}
		id, ok := u.ID()
		if !ok || id == 0 {
			return Entity{}, false
		}
		hash, _ := u.AccessHash()
		username, _ := u.Username()
		phone, _ := u.Phone()
		return Entity{ID: id, AccessHash: hash, Username: username, Phone: phone, Kind: User, Min: u.IsMin()}, true
	case "chat":
		c, ok := views.ChatOf(obj)
		if !ok {
			return Entity{}, false
		}
		id, ok := c.ID()
		if !ok || id == 0 {
			return Entity{}, false
		}
		return Entity{ID: id, Kind: Chat}, true
	case "channel":
		ch, ok := views.ChannelOf(obj)
		if !ok {
			return Entity{}, false
		}
		id, ok := ch.ID()
		if !ok || id == 0 {
			return Entity{}, false
		}
		hash, _ := ch.AccessHash()
		username, _ := ch.Username()
		return Entity{ID: id, AccessHash: hash, Username: username, Kind: Channel, Min: ch.IsMin()}, true
	}
	return Entity{}, false
}

// InputPeerObject builds a schema-driven InputPeer tlpack.Object for value.
func InputPeerObject(reg *tlpack.Registry, value Entity) (*tlpack.Object, error) {
	if !valid(value) {
		return nil, ErrEntity
	}
	switch value.Kind {
	case User:
		if value.Min || value.AccessHash == 0 {
			return nil, ErrEntity
		}
		return views.InputPeerUser(reg, value.ID, value.AccessHash)
	case Chat:
		return views.InputPeerChat(reg, value.ID)
	case Channel:
		if value.Min || value.AccessHash == 0 {
			return nil, ErrEntity
		}
		return views.InputPeerChannel(reg, value.ID, value.AccessHash)
	}
	return nil, ErrEntity
}

func (x *Cache) PeerObjectByID(reg *tlpack.Registry, id int64) (*tlpack.Object, bool) {
	value, ok := x.GetID(id)
	if !ok {
		return nil, false
	}
	peer, err := InputPeerObject(reg, value)
	return peer, err == nil
}

func (x *Cache) PeerObjectByUsername(reg *tlpack.Registry, username string) (*tlpack.Object, bool) {
	if strings.TrimSpace(username) == "" {
		return nil, false
	}
	value, ok := x.GetUsername(username)
	if !ok {
		return nil, false
	}
	peer, err := InputPeerObject(reg, value)
	return peer, err == nil
}

package session_test

import (
	"bytes"
	"errors"
	"slices"
	"strconv"
	"testing"

	"github.com/i-execute/GTG/session"
)

func FuzzAccountLifecycleModel(f *testing.F) {
	f.Add([]byte{0, 6, 12, 2, 4, 10, 5, 8, 7, 3, 14})
	f.Add([]byte{1, 1, 7, 12, 30, 17, 5, 27, 26, 2, 0, 9, 10, 17})
	f.Fuzz(func(t *testing.T, ops []byte) {
		if len(ops) > 48 {
			ops = ops[:48]
		}
		store := session.NewStore()
		defer func() { store.Destroy() }()
		cred, err := session.NewRawCredential(bytes.Repeat([]byte{41}, 32))
		if err != nil {
			t.Fatal(err)
		}
		defer cred.Destroy()
		model := map[string]int64{}
		active := ""
		for step, op := range ops {
			name := "cell-" + strconv.Itoa((int(op)/6)%8)
			switch op % 6 {
			case 0, 1:
				id := int64(step + 1)
				account := session.Account{Kind: session.UserAccount, DCID: 2, AuthKey: bytes.Repeat([]byte{byte(step + 1)}, 256), UserID: id}
				if err := store.Put(name, account); err != nil {
					t.Fatal(err)
				}
				account.Destroy()
				model[name] = id
				if active == "" {
					active = name
				}
			case 2:
				err := store.Delete(name)
				_, exists := model[name]
				if exists {
					if err != nil {
						t.Fatal(err)
					}
					delete(model, name)
					if active == name {
						active = ""
						for candidate := range model {
							if active == "" || candidate < active {
								active = candidate
							}
						}
					}
				} else if !errors.Is(err, session.ErrStore) {
					t.Fatal("missing account appeared")
				}
			case 3:
				err := store.Activate(name)
				_, exists := model[name]
				if exists {
					if err != nil {
						t.Fatal(err)
					}
					active = name
				} else if !errors.Is(err, session.ErrStore) {
					t.Fatal("selected missing account")
				}
			case 4:
				a, err := store.Get(name)
				id, exists := model[name]
				if exists {
					if err != nil || a.UserID != id {
						t.Fatal("wrong account", err)
					}
					a.Destroy()
				} else if !errors.Is(err, session.ErrStore) {
					t.Fatal("missing account found")
				}
			case 5:
				if active != "" {
					wire, err := store.Marshal(cred)
					if err != nil {
						t.Fatal(err)
					}
					restored, err := session.OpenStore(wire, cred)
					clear(wire)
					if err != nil {
						t.Fatal(err)
					}
					store.Destroy()
					store = restored
				}
			}
			actual, err := store.Names()
			if err != nil || len(actual) != len(model) || !slices.IsSorted(actual) {
				t.Fatal("name set/order", err)
			}
			for _, n := range actual {
				if _, ok := model[n]; !ok {
					t.Fatal("unknown name")
				}
			}
			got, a, err := store.Active()
			if active == "" {
				if err == nil {
					t.Fatal("empty store selected an account")
				}
				continue
			}
			if err != nil || got != active || a.UserID != model[active] {
				t.Fatal("active record not preserved", err)
			}
			a.Destroy()
		}
	})
}

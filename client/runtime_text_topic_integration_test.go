package client

import (
	"bufio"
	"context"
	"encoding/hex"
	"encoding/json"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/runtime"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/updates"
)

func TestExplicitTopicAndReplyThroughUserAndBotSessions(t *testing.T) {
	f, e := os.Open("../runtime/testdata/topic-text.jsonl")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	type vector struct {
		Topic     int64
		MessageID int64 `json:"message_id"`
		RandomID  int64 `json:"random_id"`
		Wire      string
	}
	var vectors []vector
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var v vector
		if e := json.Unmarshal(sc.Bytes(), &v); e != nil {
			t.Fatal(e)
		}
		vectors = append(vectors, v)
	}
	if e := sc.Err(); e != nil || len(vectors) != 5 {
		t.Fatal(e, len(vectors))
	}
	for _, mode := range []string{"native", "managed"} {
		for _, identity := range []string{"user-session", "bot-authorization"} {
			t.Run(mode+"/"+identity, func(t *testing.T) {
				var authCount atomic.Int32
				packets := make(chan tl.Dynamic, 5)
				handle := func(d tl.Dynamic) ([]byte, error) {
					switch d.Name {
					case "auth.importBotAuthorization":
						authCount.Add(1)
						return schema.Builtin().Encode(tl.Dynamic{Name: "auth.authorization", Fields: map[string]any{"user": tl.Dynamic{Name: "user", Fields: map[string]any{"id": int64(65), "bot": true, "bot_info_version": int32(1)}}}})
					case "messages.sendMessage":
						packets <- d
						return schema.Builtin().Encode(tl.Dynamic{Name: "updatesTooLong"})
					}
					return bootstrap.FakeDefaultResult(d.Name)
				}
				var c interface {
					Call(context.Context, tl.Dynamic) (tl.Dynamic, error)
				}
				if mode == "native" {
					_, v, _ := startFakeClient(t, handle)
					c = v
				} else {
					_, v := startFakeManaged(t, handle, nil)
					c = v
				}
				peers := entities.New()
				if e := peers.Put(entities.Entity{Kind: entities.Channel, ID: 22, AccessHash: 77}); e != nil {
					t.Fatal(e)
				}
				st, _ := updates.New(updates.Snapshot{})
				a, e := runtime.NewMTProtoAdapter(c, st, peers, time.Second)
				if e != nil {
					t.Fatal(e)
				}
				if identity == "bot-authorization" {
					if e := a.AuthorizeBot(t.Context(), []byte("synthetic-offline-bot")); e != nil || authCount.Load() != 1 {
						t.Fatal("managed/native adapter cannot authorize the synthetic bot", e, authCount.Load())
					}
				}
				rt, e := runtime.NewClient(runtime.WithTransport(runtime.TransportMTProto), runtime.WithMTProto(a), runtime.WithRouter(runtime.NewRouter()))
				if e != nil {
					t.Fatal(e)
				}
				text := runtime.FormattedText{Text: "A😀", Entities: []runtime.Entity{{Type: "bold", Offset: 1, Length: 2}}}
				for _, v := range vectors {
					tc := struct{ topic, mid int64 }{v.Topic, v.MessageID}
					if tc.mid == 0 {
						_, e = rt.SendToTopic(t.Context(), -1000000000022, tc.topic, text)
					} else {
						_, e = rt.ReplyToMessage(t.Context(), runtime.ReplyTarget{ChatID: -1000000000022, MessageID: tc.mid, TopicID: tc.topic}, text)
					}
					if e != nil {
						t.Fatal(tc, e)
					}
					q := <-packets
					if q.Fields["random_id"] == int64(0) {
						t.Fatal("zero random id")
					}
					q.Fields["random_id"] = v.RandomID
					got, e := schema.Builtin().EncodeStrict(q)
					if e != nil || hex.EncodeToString(got) != v.Wire {
						t.Fatalf("independent text oracle differs at topic=%d reply=%d: %x %s %v", tc.topic, tc.mid, got, v.Wire, e)
					}
					reply, ok := q.Fields["reply_to"].(tl.Dynamic)
					want := tc.mid
					if want == 0 && tc.topic != 1 {
						want = tc.topic
					}
					if q.Fields["message"] != text.Text || q.Fields["peer"].(tl.Dynamic).Fields["channel_id"] != int64(22) || q.Fields["random_id"] == int64(0) || len(q.Fields["entities"].([]any)) != 1 || ok != (want != 0) {
						t.Fatal(tc, q)
					}
					if !ok {
						continue
					}
					top, has := reply.Fields["top_msg_id"]
					if reply.Fields["reply_to_msg_id"] != int32(want) || has != (tc.topic > 1 && tc.topic != want) || has && top != int32(tc.topic) {
						t.Fatal(tc, reply)
					}
				}
			})
		}
	}
}

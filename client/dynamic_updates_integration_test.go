package client

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/runtime"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
	"github.com/i-execute/GTG/updates"
)

func TestRuntimeReceivesPushedCallbackAndAnswersWithoutPolling(t *testing.T) {
	server, c := streamingClient(t, 8)
	if !c.UpdateStreamEnabled() {
		t.Fatal("stream not exposed")
	}
	state, _ := updates.New(updates.Snapshot{PTS: 8, Date: 100})
	adapter, err := runtime.NewMTProtoAdapter(c, state, entities.New(), 100*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	var recoveries, answers atomic.Int32
	appeared := make(chan struct{}, 1)
	wireDiff := fakeDifferencePayload(t, false)
	yes, err := schema.Builtin().Encode(tl.Dynamic{Name: "boolTrue"})
	if err != nil {
		t.Fatal(err)
	}
	server.SetHandler(func(req tl.Dynamic) ([]byte, error) {
		switch req.Name {
		case "updates.getDifference":
			recoveries.Add(1)
			select {
			case appeared <- struct{}{}:
			default:
			}
			return wireDiff, nil
		case "messages.setBotCallbackAnswer":
			if id, _ := req.Fields["query_id"].(int64); id != 9007199254740993 {
				return nil, errors.New("callback id precision")
			}
			answers.Add(1)
			return yes, nil
		}
		return bootstrap.FakeDefaultResult(req.Name)
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- adapter.Run(ctx, func(ctx context.Context, u runtime.Update) error {
			if u.CallbackQuery == nil || string(u.CallbackQuery.Data) != "option" {
				return errors.New("wrong callback")
			}
			ok, e := adapter.AnswerCallback(ctx, u.CallbackQuery.ID, "received", false)
			if e != nil {
				return e
			}
			if !ok {
				return errors.New("callback rejected")
			}
			cancel()
			return nil
		})
	}()
	select {
	case <-appeared:
	case err := <-done:
		t.Fatalf("runtime stopped: %v", err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if err = server.Push(callbackUpdate()); err != nil {
		t.Fatal(err)
	}
	if err = <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("runtime stopped: %v", err)
	}
	if recoveries.Load() != 1 || answers.Load() != 1 {
		t.Fatalf("getDifference=%d answers=%d", recoveries.Load(), answers.Load())
	}
}

type predecoded struct {
	result  *ObjectResult
	failure error
}

func (s predecoded) NextUpdate(context.Context) (*ObjectResult, error) { return s.result, s.failure }
func TestUnknownStreamedObjectCanBeRecovered(t *testing.T) {
	expected := &ObjectResult{raw: []byte{1, 2, 3, 4}, decodeErr: tlpack.ErrUnknownConstructor}
	_, err := dynamicUpdate(context.Background(), predecoded{result: expected})
	var unknown *UnrecognizedUpdateError
	if !errors.As(err, &unknown) || !errors.Is(err, tlpack.ErrUnknownConstructor) || unknown.Result != expected {
		t.Fatal(err)
	}
	_, err = dynamicUpdate(context.Background(), predecoded{failure: ErrUpdatesOverflow})
	if !errors.Is(err, ErrUpdatesOverflow) {
		t.Fatal(err)
	}
}

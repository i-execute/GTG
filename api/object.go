package api

import (
	"context"
	"github.com/i-execute/GTG/internal/mask"
	"math"
	"strings"

	"github.com/i-execute/GTG/client"
	"github.com/i-execute/GTG/tlpack"
)

// ObjectInvoker is the schema-driven MTProto surface. A client.Client satisfies
// this interface; no generated Telegram types are required by its consumers.
type ObjectInvoker interface {
	BuildObject(string, map[string]tlpack.Value) (*tlpack.Object, error)
	InvokeObject(context.Context, string, map[string]tlpack.Value) (*client.ObjectResult, error)
}

// ObjectClient exposes common bot/user operations and every accepted schema
// method through Invoke. It borrows the connection; the owner closes it.
type ObjectClient struct{ caller ObjectInvoker }

func NewObjectClient(caller ObjectInvoker) (*ObjectClient, error) {
	if caller == nil {
		return nil, ErrAPI
	}
	return &ObjectClient{caller: caller}, nil
}

// Invoke calls any method known to the connection's accepted schema. New
// methods need a schema refresh, not an update to this package's method list.
func (x *ObjectClient) Invoke(ctx context.Context, name string, fields map[string]tlpack.Value) (*client.ObjectResult, error) {
	if x == nil || x.caller == nil || ctx == nil || name == "" {
		return nil, ErrAPI
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return x.caller.InvokeObject(ctx, name, fields)
}

// Build constructs nested values, including peers, keyboards, media and future
// constructors, using the same schema as Invoke.
func (x *ObjectClient) Build(name string, fields map[string]tlpack.Value) (*tlpack.Object, error) {
	if x == nil || x.caller == nil {
		return nil, ErrAPI
	}
	return x.caller.BuildObject(name, fields)
}

// AuthorizeBot authorizes an existing MTProto connection. Bot tokens and API
// credentials are not retained by ObjectClient. Persist auth keys separately.
func (x *ObjectClient) AuthorizeBot(ctx context.Context, apiID int, apiHash, token string) (*client.ObjectResult, error) {
	if apiID <= 0 || apiID > math.MaxInt32 || apiHash == "" || token == "" || strings.ContainsAny(token, " \t\r\n") {
		return nil, ErrAPI
	}
	return x.Invoke(ctx, mask.AuthImportBotAuthorization.String(), map[string]tlpack.Value{
		"flags":  tlpack.VInt32(0),
		"api_id": tlpack.VInt32(int32(apiID)), "api_hash": tlpack.VString(apiHash), "bot_auth_token": tlpack.VString(token),
	})
}

// GetMe works for both bot and user sessions; its result is a vector of users.
func (x *ObjectClient) GetMe(ctx context.Context) (*client.ObjectResult, error) {
	self, err := x.Build("inputUserSelf", nil)
	if err != nil {
		return nil, err
	}
	return x.Invoke(ctx, mask.UsersGetUsers.String(), map[string]tlpack.Value{"id": tlpack.VList([]tlpack.Value{tlpack.VObject(self)})})
}

// SendText sends to an explicit peer. Persist and reuse randomID when retrying
// the same logical send; choose a different nonzero ID for a different send.
func (x *ObjectClient) SendText(ctx context.Context, peer *tlpack.Object, text string, randomID int64) (*client.ObjectResult, error) {
	if peer == nil || text == "" || randomID == 0 {
		return nil, ErrAPI
	}
	return x.Invoke(ctx, mask.MessagesSendMessage.String(), map[string]tlpack.Value{
		"peer": tlpack.VObject(peer), "message": tlpack.VString(text), "random_id": tlpack.VInt64(randomID),
	})
}

package client

import "context"

func (x *Client) AuthorizeBotSession(ctx context.Context, token []byte) error {
	_, e := x.AuthorizeBot(ctx, token)
	return e
}
func (x *Managed) AuthorizeBotSession(ctx context.Context, token []byte) error {
	_, e := x.AuthorizeBot(ctx, token)
	return e
}

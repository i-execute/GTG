package client

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"github.com/i-execute/GTG/internal/mask"
	"io"
	"math"

	"github.com/i-execute/GTG/core"
	"github.com/i-execute/GTG/views"
)

// Login flow for a fresh user session: auth.sendCode -> auth.signIn ->
// (optional) auth.checkPassword with the cloud-password SRP proof, plus QR
// login (auth.exportLoginToken / auth.importLoginToken). All calls run through
// dynamic tlpack objects against the active runtime schema.

func (x *Client) loginApp(ctx context.Context) (int32, string, error) {
	ctx, finish, err := x.operationContext(ctx)
	if err != nil {
		return 0, "", err
	}
	defer finish()
	if err := x.mu.RLockContext(ctx); err != nil {
		return 0, "", err
	}
	defer x.mu.RUnlock()
	if x.session == nil || x.apiID <= 0 || x.apiID > math.MaxInt32 || len(x.apiHash) == 0 {
		return 0, "", ErrRPC
	}
	return int32(x.apiID), string(x.apiHash), nil
}

// SendCode requests a login code for the phone number and returns the
// phone_code_hash needed by SignIn plus the delivery type constructor name
// (auth.sentCodeTypeApp, auth.sentCodeTypeSms, ...).
func (x *Client) SendCode(ctx context.Context, phone string) (string, string, error) {
	if x == nil || phone == "" {
		return "", "", ErrRPC
	}
	reg := x.registryNow()
	id, hash, err := x.loginApp(ctx)
	if err != nil {
		return "", "", err
	}
	req, err := views.AuthSendCode(reg, phone, id, hash)
	if err != nil {
		return "", "", err
	}
	res, err := x.CallObject(ctx, req)
	if err != nil {
		return "", "", err
	}
	sent, ok := views.SentCodeOf(res.Object())
	if !ok {
		return "", "", fmt.Errorf("%w: unexpected sendCode response", ErrRPC)
	}
	codeHash, _ := sent.PhoneCodeHash()
	if codeHash == "" {
		return "", "", fmt.Errorf("%w: sendCode without phone_code_hash", ErrRPC)
	}
	return codeHash, sent.TypeName(), nil
}

// SignIn exchanges the code for authorization. A 2FA-protected account
// returns the SESSION_PASSWORD_NEEDED RPC error; follow up with CheckPassword.
func (x *Client) SignIn(ctx context.Context, phone, codeHash, code string) error {
	if x == nil || phone == "" || codeHash == "" || code == "" {
		return ErrRPC
	}
	reg := x.registryNow()
	req, err := views.AuthSignIn(reg, phone, codeHash, code)
	if err != nil {
		return err
	}
	_, err = x.CallObject(ctx, req)
	return err
}

// CheckPassword proves the cloud password with SRP and completes authorization.
func (x *Client) CheckPassword(ctx context.Context, password string) error {
	if x == nil || password == "" {
		return ErrRPC
	}
	reg := x.registryNow()
	getPw, err := views.AccountGetPassword(reg)
	if err != nil {
		return err
	}
	res, err := x.CallObject(ctx, getPw)
	if err != nil {
		return err
	}
	pw, ok := views.AccountPasswordOf(res.Object())
	if !ok {
		return fmt.Errorf("%w: unexpected "+mask.AccountGetPassword.String()+" response", ErrRPC)
	}
	algo := pw.CurrentAlgo()
	serverB, _ := pw.SRPB()
	srpID, _ := pw.SRPID()
	if algo == nil || len(serverB) == 0 {
		return fmt.Errorf("%w: no current password algo", ErrRPC)
	}
	salt1V, _ := algo.Field("salt1")
	salt2V, _ := algo.Field("salt2")
	gV, _ := algo.Field("g")
	pV, _ := algo.Field("p")
	salt1, _ := salt1V.Bytes()
	salt2, _ := salt2V.Bytes()
	gVal, _ := gV.Int32()
	prime, _ := pV.Bytes()

	params := core.SRPParameters{
		ID:        srpID,
		Salt1:     salt1,
		Salt2:     salt2,
		Generator: int(gVal),
		Prime:     prime,
		PublicB:   serverB,
	}
	if err := core.ValidateSafePrime(params.Prime, params.Generator); err != nil {
		return err
	}
	if err := core.ValidateDHPublic(params.Prime, params.PublicB); err != nil {
		return err
	}
	privateA := make([]byte, len(params.Prime))
	if _, err := io.ReadFull(rand.Reader, privateA); err != nil {
		return err
	}
	defer clear(privateA)
	proof, err := core.BuildSRPProof(params, password, privateA)
	if err != nil {
		return err
	}
	defer clear(proof.A)
	srpObj, err := views.InputCheckPasswordSRP(reg, proof.ID, proof.A, proof.M1[:])
	if err != nil {
		return err
	}
	checkReq, err := views.AuthCheckPassword(reg, srpObj)
	if err != nil {
		return err
	}
	_, err = x.CallObject(ctx, checkReq)
	return err
}

// ExportLoginToken starts or polls QR login and returns the auth.LoginToken view.
func (x *Client) ExportLoginToken(ctx context.Context, exceptIDs ...int64) (views.LoginToken, error) {
	if x == nil {
		return views.LoginToken{}, ErrRPC
	}
	reg := x.registryNow()
	id, hash, err := x.loginApp(ctx)
	if err != nil {
		return views.LoginToken{}, err
	}
	req, err := views.AuthExportLoginToken(reg, id, hash, exceptIDs)
	if err != nil {
		return views.LoginToken{}, err
	}
	res, err := x.CallObject(ctx, req)
	if err != nil {
		return views.LoginToken{}, err
	}
	tok, ok := views.LoginTokenOf(res.Object())
	if !ok {
		return views.LoginToken{}, ErrRPC
	}
	return tok, nil
}

// ImportLoginToken finishes QR login after a DC migration token response.
func (x *Client) ImportLoginToken(ctx context.Context, token []byte) (views.LoginToken, error) {
	if x == nil || len(token) == 0 {
		return views.LoginToken{}, ErrRPC
	}
	reg := x.registryNow()
	req, err := views.AuthImportLoginToken(reg, token)
	if err != nil {
		return views.LoginToken{}, err
	}
	res, err := x.CallObject(ctx, req)
	if err != nil {
		return views.LoginToken{}, err
	}
	tok, ok := views.LoginTokenOf(res.Object())
	if !ok {
		return views.LoginToken{}, ErrRPC
	}
	return tok, nil
}

// LogOut terminates the current authorization on Telegram servers.
func (x *Client) LogOut(ctx context.Context) error {
	if x == nil {
		return ErrRPC
	}
	reg := x.registryNow()
	req, err := views.AuthLogOut(reg)
	if err != nil {
		return err
	}
	_, err = x.CallObject(ctx, req)
	return err
}

// rpcMessage extracts the RPC error message when present.
func rpcMessage(err error) string {
	var rpcErr *RPCError
	if errors.As(err, &rpcErr) {
		return rpcErr.Message
	}
	return ""
}

// IsPasswordNeeded reports whether the error is SESSION_PASSWORD_NEEDED.
func IsPasswordNeeded(err error) bool {
	return rpcMessage(err) == "SESSION_PASSWORD_NEEDED"
}

// IsSessionInvalid reports whether the session can no longer be used
// (revoked, expired or unbound key): the owner must import a fresh session.
func IsSessionInvalid(err error) bool {
	switch rpcMessage(err) {
	case "SESSION_REVOKED", "AUTH_KEY_EXPIRED", "AUTH_KEY_UNBOUND", "SESSION_EXPIRED", "AUTH_KEY_UNREGISTERED":
		return true
	}
	return false
}

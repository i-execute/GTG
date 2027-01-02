package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"math"
	"strings"
	"sync"

	"github.com/i-execute/GTG/core"
	"github.com/i-execute/GTG/internal/mask"
	"github.com/i-execute/GTG/tl"
)

var ErrFlow = errors.New("gtg: invalid authorization flow request")

type Caller interface {
	Call(context.Context, tl.Dynamic) (tl.Dynamic, error)
}

type Flow struct {
	mu      sync.RWMutex
	call    Caller
	apiID   int32
	apiHash []byte
}

func NewFlow(call Caller, apiID int, apiHash []byte) (*Flow, error) {
	if call == nil || apiID <= 0 || apiID > math.MaxInt32 || len(apiHash) == 0 {
		return nil, ErrFlow
	}
	return &Flow{call: call, apiID: int32(apiID), apiHash: append([]byte(nil), apiHash...)}, nil
}

func (x *Flow) Close() {
	if x == nil {
		return
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	clear(x.apiHash)
	x.apiHash = nil
	x.call = nil
	x.apiID = 0
}

func (x *Flow) snapshot(includeAPI bool) (Caller, int32, string) {
	if x == nil {
		return nil, 0, ""
	}
	x.mu.RLock()
	defer x.mu.RUnlock()
	if !includeAPI || x.call == nil {
		return x.call, 0, ""
	}
	return x.call, x.apiID, string(x.apiHash)
}

func (x *Flow) SendCode(ctx context.Context, phone string) (tl.Dynamic, error) {
	caller, apiID, apiHash := x.snapshot(true)
	if caller == nil || !validPhone(phone) || len(apiHash) == 0 {
		return tl.Dynamic{}, ErrFlow
	}
	settings := tl.Dynamic{Name: "codeSettings", Fields: map[string]any{}}
	return caller.Call(ctx, tl.Dynamic{
		Name: mask.AuthSendCode.String(),
		Fields: map[string]any{
			"phone_number": phone,
			"api_id":       apiID,
			"api_hash":     apiHash,
			"settings":     settings,
		},
	})
}

func (x *Flow) SignIn(ctx context.Context, phone, codeHash string, code []byte) (tl.Dynamic, error) {
	caller, _, _ := x.snapshot(false)
	if caller == nil || !validPhone(phone) || codeHash == "" || len(code) == 0 || len(code) > 128 {
		return tl.Dynamic{}, ErrFlow
	}
	copyCode := append([]byte(nil), code...)
	defer clear(copyCode)
	text := string(copyCode)
	return caller.Call(ctx, tl.Dynamic{
		Name: mask.AuthSignIn.String(),
		Fields: map[string]any{
			"flags":           int32(1),
			"phone_number":    phone,
			"phone_code_hash": codeHash,
			"phone_code":      text,
		},
	})
}

func (x *Flow) SignUp(ctx context.Context, phone, codeHash, firstName, lastName string) (tl.Dynamic, error) {
	caller, _, _ := x.snapshot(false)
	if caller == nil || !validPhone(phone) || codeHash == "" || strings.TrimSpace(firstName) == "" {
		return tl.Dynamic{}, ErrFlow
	}
	return caller.Call(ctx, tl.Dynamic{
		Name: mask.AuthSignUp.String(),
		Fields: map[string]any{
			"flags":           int32(0),
			"phone_number":    phone,
			"phone_code_hash": codeHash,
			"first_name":      firstName,
			"last_name":       lastName,
		},
	})
}

func (x *Flow) ExportLoginToken(ctx context.Context, exceptIDs []int64) (tl.Dynamic, error) {
	caller, apiID, apiHash := x.snapshot(true)
	if caller == nil || len(apiHash) == 0 {
		return tl.Dynamic{}, ErrFlow
	}
	ids := make([]any, len(exceptIDs))
	for i, id := range exceptIDs {
		ids[i] = id
	}
	return caller.Call(ctx, tl.Dynamic{
		Name: mask.AuthExportLoginToken.String(),
		Fields: map[string]any{
			"api_id":     apiID,
			"api_hash":   apiHash,
			"except_ids": ids,
		},
	})
}

func (x *Flow) ImportLoginToken(ctx context.Context, token []byte) (tl.Dynamic, error) {
	caller, _, _ := x.snapshot(false)
	if caller == nil || len(token) == 0 {
		return tl.Dynamic{}, ErrFlow
	}
	return caller.Call(ctx, tl.Dynamic{
		Name:   mask.AuthImportLoginToken.String(),
		Fields: map[string]any{"token": append([]byte(nil), token...)},
	})
}

func (x *Flow) AcceptLoginToken(ctx context.Context, token []byte) (tl.Dynamic, error) {
	caller, _, _ := x.snapshot(false)
	if caller == nil || len(token) == 0 {
		return tl.Dynamic{}, ErrFlow
	}
	return caller.Call(ctx, tl.Dynamic{
		Name:   mask.AuthAcceptLoginToken.String(),
		Fields: map[string]any{"token": append([]byte(nil), token...)},
	})
}

func (x *Flow) CheckPassword(ctx context.Context, password []byte) (tl.Dynamic, error) {
	caller, _, _ := x.snapshot(false)
	if caller == nil || len(password) == 0 {
		return tl.Dynamic{}, ErrFlow
	}
	account, err := caller.Call(ctx, tl.Dynamic{Name: mask.AccountGetPassword.String(), Fields: map[string]any{}})
	if err != nil {
		return tl.Dynamic{}, err
	}
	parameters, err := passwordParameters(account)
	if err != nil {
		return tl.Dynamic{}, err
	}
	defer destroyParameters(&parameters)
	private := make([]byte, len(parameters.Prime))
	if _, err := rand.Read(private); err != nil {
		clear(private)
		return tl.Dynamic{}, err
	}
	defer clear(private)
	copyPassword := append([]byte(nil), password...)
	defer clear(copyPassword)
	proof, err := core.BuildSRPProof(parameters, string(copyPassword), private)
	if err != nil {
		return tl.Dynamic{}, err
	}
	defer clear(proof.A)
	m1 := append([]byte(nil), proof.M1[:]...)
	defer clear(m1)
	pubA := append([]byte(nil), proof.A...)
	defer clear(pubA)
	input := tl.Dynamic{
		Name: "inputCheckPasswordSRP",
		Fields: map[string]any{
			"srp_id": proof.ID,
			"A":      pubA,
			"M1":     m1,
		},
	}
	return caller.Call(ctx, tl.Dynamic{
		Name:   mask.AuthCheckPassword.String(),
		Fields: map[string]any{"password": input},
	})
}

func (x *Flow) LogOut(ctx context.Context) (tl.Dynamic, error) {
	caller, _, _ := x.snapshot(false)
	if caller == nil {
		return tl.Dynamic{}, ErrFlow
	}
	return caller.Call(ctx, tl.Dynamic{Name: mask.AuthLogOut.String(), Fields: map[string]any{}})
}

func passwordParameters(value tl.Dynamic) (core.SRPParameters, error) {
	if value.Name != mask.AccountPassword.String() {
		return core.SRPParameters{}, ErrFlow
	}
	hasPassword, _ := value.Fields["has_password"].(bool)
	algo, algoOK := value.Fields["current_algo"].(tl.Dynamic)
	srpB, bOK := value.Fields["srp_B"].([]byte)
	srpID, idOK := value.Fields["srp_id"].(int64)
	if !hasPassword || !algoOK || !bOK || !idOK || len(srpB) == 0 {
		return core.SRPParameters{}, ErrFlow
	}
	if algo.Name != "passwordKdfAlgoSHA256SHA256PBKDF2HMACSHA512iter100000SHA256ModPow" {
		return core.SRPParameters{}, ErrFlow
	}
	g, gOK := algo.Fields["g"].(int32)
	p, pOK := algo.Fields["p"].([]byte)
	salt1, s1OK := algo.Fields["salt1"].([]byte)
	salt2, s2OK := algo.Fields["salt2"].([]byte)
	if !gOK || !pOK || !s1OK || !s2OK {
		return core.SRPParameters{}, ErrFlow
	}
	parameters := core.SRPParameters{
		ID:        srpID,
		Generator: int(g),
		Prime:     append([]byte(nil), p...),
		Salt1:     append([]byte(nil), salt1...),
		Salt2:     append([]byte(nil), salt2...),
		PublicB:   append([]byte(nil), srpB...),
	}
	if err := core.ValidateSafePrime(parameters.Prime, parameters.Generator); err != nil {
		destroyParameters(&parameters)
		return core.SRPParameters{}, err
	}
	if err := core.ValidateDHPublic(parameters.Prime, parameters.PublicB); err != nil {
		destroyParameters(&parameters)
		return core.SRPParameters{}, err
	}
	return parameters, nil
}

func destroyParameters(value *core.SRPParameters) {
	if value == nil {
		return
	}
	clear(value.Prime)
	clear(value.Salt1)
	clear(value.Salt2)
	clear(value.PublicB)
	*value = core.SRPParameters{}
}

func validPhone(value string) bool {
	if len(value) < 3 || len(value) > 32 {
		return false
	}
	for index, r := range value {
		if r == '+' && index == 0 {
			continue
		}
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func clear(value []byte) {
	for index := range value {
		value[index] = 0
	}
}

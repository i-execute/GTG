package client

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math/big"
	"sync/atomic"
	"testing"
	"time"

	"github.com/i-execute/GTG/core"
	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

// Login flow fake tests: auth.sendCode → auth.signIn → auth.checkPassword
// with a real SRP verification performed by the fake server.

const loginPrimeHex = "FFFFFFFFFFFFFFFFC90FDAA22168C234C4C6628B80DC1CD129024E088A67CC74020BBEA63B139B22514A08798E3404DDEF9519B3CD3A431B302B0A6DF25F14374FE1356D6D51C245E485B576625E7EC6F44C42E9A637ED6B0BFF5CB6F406B7EDEE386BFB5A899FA5AE9F24117C4B1FE649286651ECE45B3DC2007CB8A163BF0598DA48361C55D39A69163FA8FD24CF5F83655D23DCA3AD961C62F356208552BB9ED529077096966D670C354E4ABC9804F1746C08CA18217C32905E462E36CE3BE39E772C180E86039B2783A2EC07A28FB5C55DF06F4C52C9DE2BCBF6955817183995497CEA956AE515D2261898FA051015728E5A8AACAA68FFFFFFFFFFFFFFFF"

const loginTestPassword = "cloud-pass-test"

type fakeSrpState struct {
	prime  []byte
	g      int
	salt1  []byte
	salt2  []byte
	x, b   *big.Int
	public []byte
}

func newFakeSrpState(t *testing.T) *fakeSrpState {
	t.Helper()
	prime, err := hex.DecodeString(loginPrimeHex)
	if err != nil {
		t.Fatal(err)
	}
	state := &fakeSrpState{
		prime: prime,
		salt1: []byte{1, 2, 3, 4, 5, 6, 7, 8},
		salt2: []byte{9, 10, 11, 12, 13, 14, 15, 16},
	}
	for g := 2; g <= 7; g++ {
		if err := core.ValidateSafePrime(prime, g); err == nil {
			state.g = g
			break
		}
	}
	if state.g == 0 {
		t.Fatal("no valid generator for test prime")
	}
	xHash, err := core.TelegramPasswordHash(loginTestPassword, state.salt1, state.salt2)
	if err != nil {
		t.Fatal(err)
	}
	state.x = new(big.Int).SetBytes(xHash[:])
	state.b = new(big.Int).SetBytes([]byte("fake-srp-server-secret-b-32b!"))
	modulus := new(big.Int).SetBytes(prime)
	g := big.NewInt(int64(state.g))
	// k = H(p || g) with g padded to the modulus width.
	paddedG := make([]byte, 256)
	gBytes := g.Bytes()
	copy(paddedG[256-len(gBytes):], gBytes)
	k := new(big.Int).SetBytes(sum256Bytes(prime, paddedG))
	v := new(big.Int).Exp(g, state.x, modulus)
	kv := new(big.Int).Mul(k, v)
	kv.Mod(kv, modulus)
	gb := new(big.Int).Exp(g, state.b, modulus)
	B := new(big.Int).Add(kv, gb)
	B.Mod(B, modulus)
	state.public = paddedIntForTest(B)
	return state
}

func sum256Bytes(parts ...[]byte) []byte {
	digest := sha256.New()
	for _, part := range parts {
		digest.Write(part)
	}
	return digest.Sum(nil)
}

// verifyM1 is the server side of the SRP check (test-only).
func (state *fakeSrpState) verifyM1(clientA, m1 []byte) bool {
	modulus := new(big.Int).SetBytes(state.prime)
	g := big.NewInt(int64(state.g))
	a := new(big.Int).SetBytes(clientA)
	if a.Sign() <= 0 || a.Cmp(modulus) >= 0 {
		return false
	}
	paddedG := make([]byte, 256)
	gBytes := g.Bytes()
	copy(paddedG[256-len(gBytes):], gBytes)
	k := new(big.Int).SetBytes(sum256Bytes(state.prime, paddedG))
	v := new(big.Int).Exp(g, state.x, modulus)
	kv := new(big.Int).Mul(k, v)
	kv.Mod(kv, modulus)
	gb := new(big.Int).Exp(g, state.b, modulus)
	serverB := new(big.Int).Add(kv, gb)
	serverB.Mod(serverB, modulus)
	paddedA := paddedIntForTest(a)
	paddedB := paddedIntForTest(serverB)
	u := new(big.Int).SetBytes(sum256Bytes(paddedA, paddedB))
	vu := new(big.Int).Exp(v, u, modulus)
	base := new(big.Int).Mul(a, vu)
	base.Mod(base, modulus)
	shared := new(big.Int).Exp(base, state.b, modulus)
	sharedBytes := paddedIntForTest(shared)
	key := sum256Bytes(sharedBytes)
	primeHash := sum256Bytes(state.prime)
	gHash := sum256Bytes(paddedG)
	xorPart := make([]byte, 32)
	for index := range xorPart {
		xorPart[index] = primeHash[index] ^ gHash[index]
	}
	expected := sum256Bytes(xorPart, sum256Bytes(state.salt1), sum256Bytes(state.salt2), paddedA, paddedB, key)
	if len(m1) != len(expected) {
		return false
	}
	var diff byte
	for index := range expected {
		diff |= expected[index] ^ m1[index]
	}
	return diff == 0
}

func paddedIntForTest(value *big.Int) []byte {
	raw := value.Bytes()
	out := make([]byte, 256)
	copy(out[256-len(raw):], raw)
	return out
}

func encodeFakeResult(value tl.Dynamic) ([]byte, error) {
	return schema.Builtin().Encode(value)
}

func fakeRpcError(code int32, message string) tl.Dynamic {
	return tl.Dynamic{Name: "rpc_error", Fields: map[string]any{
		"error_code":    code,
		"error_message": message,
	}}
}

func fakeAuthorization(userID int64) tl.Dynamic {
	return tl.Dynamic{Name: "auth.authorization", Fields: map[string]any{
		"user": tl.Dynamic{Name: "user", Fields: map[string]any{
			"id":         userID,
			"first_name": "Fake",
		}},
	}}
}

func loginAlgoValue(state *fakeSrpState) tl.Dynamic {
	return tl.Dynamic{Name: "passwordKdfAlgoSHA256SHA256PBKDF2HMACSHA512iter100000SHA256ModPow", Fields: map[string]any{
		"salt1": state.salt1,
		"salt2": state.salt2,
		"g":     int32(state.g),
		"p":     state.prime,
	}}
}

// loginHandler builds the auth flow handler. requirePassword makes signIn
// answer SESSION_PASSWORD_NEEDED until checkPassword succeeds.
func loginHandler(state *fakeSrpState, requirePassword bool, authorized *atomic.Bool) bootstrap.FakeHandler {
	return func(request tl.Dynamic) ([]byte, error) {
		switch request.Name {
		case "auth.sendCode":
			return encodeFakeResult(tl.Dynamic{Name: "auth.sentCode", Fields: map[string]any{
				"type":            tl.Dynamic{Name: "auth.sentCodeTypeApp", Fields: map[string]any{"length": int32(5)}},
				"phone_code_hash": "fake-code-hash",
			}})
		case "auth.signIn":
			if requirePassword && !authorized.Load() {
				return encodeFakeResult(fakeRpcError(401, "SESSION_PASSWORD_NEEDED"))
			}
			code, _ := request.Fields["phone_code"].(string)
			if code != "12345" {
				return encodeFakeResult(fakeRpcError(400, "CODE_INVALID"))
			}
			authorized.Store(true)
			return encodeFakeResult(fakeAuthorization(424242))
		case "account.getPassword":
			return encodeFakeResult(tl.Dynamic{Name: "account.password", Fields: map[string]any{
				"has_password":    true,
				"current_algo":    loginAlgoValue(state),
				"srp_B":           state.public,
				"srp_id":          int64(99),
				"new_algo":        loginAlgoValue(state),
				"new_secure_algo": tl.Dynamic{Name: "securePasswordKdfAlgoUnknown", Fields: map[string]any{}},
				"secure_random":   make([]byte, 32),
			}})
		case "auth.checkPassword":
			password, _ := request.Fields["password"].(tl.Dynamic)
			a, _ := password.Fields["A"].([]byte)
			m1, _ := password.Fields["M1"].([]byte)
			if !state.verifyM1(a, m1) {
				return encodeFakeResult(fakeRpcError(400, "PASSWORD_HASH_INVALID"))
			}
			authorized.Store(true)
			return encodeFakeResult(fakeAuthorization(424242))
		default:
			return bootstrap.FakeDefaultResult(request.Name)
		}
	}
}

func TestLoginFlowFake(t *testing.T) {
	state := newFakeSrpState(t)

	t.Run("send_code_and_sign_in", func(t *testing.T) {
		var authorized atomic.Bool
		_, connection, _ := startFakeClient(t, loginHandler(state, false, &authorized))
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		hash, _, err := connection.SendCode(ctx, "+10000000000")
		if err != nil || hash == "" {
			t.Fatalf("sendCode: hash=%q err=%v", hash, err)
		}
		if err := connection.SignIn(ctx, "+10000000000", hash, "12345"); err != nil {
			t.Fatalf("signIn: %v", err)
		}
	})

	t.Run("two_factor_srp", func(t *testing.T) {
		var authorized atomic.Bool
		_, connection, _ := startFakeClient(t, loginHandler(state, true, &authorized))
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		hash, _, err := connection.SendCode(ctx, "+10000000000")
		if err != nil {
			t.Fatalf("sendCode: %v", err)
		}
		signErr := connection.SignIn(ctx, "+10000000000", hash, "12345")
		if !IsPasswordNeeded(signErr) {
			t.Fatalf("want SESSION_PASSWORD_NEEDED, got %v", signErr)
		}
		wrongErr := connection.CheckPassword(ctx, "wrong-password")
		if wrongErr == nil || IsPasswordNeeded(wrongErr) {
			t.Fatalf("wrong password must fail with PASSWORD_HASH_INVALID, got %v", wrongErr)
		}
		if authorized.Load() {
			t.Fatal("wrong password must not authorize")
		}
		if err := connection.CheckPassword(ctx, loginTestPassword); err != nil {
			t.Fatalf("checkPassword: %v", err)
		}
		if !authorized.Load() {
			t.Fatal("server did not accept the SRP proof")
		}
	})

	t.Run("invalid_code", func(t *testing.T) {
		var authorized atomic.Bool
		_, connection, _ := startFakeClient(t, loginHandler(state, false, &authorized))
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		hash, _, err := connection.SendCode(ctx, "+10000000000")
		if err != nil {
			t.Fatalf("sendCode: %v", err)
		}
		err = connection.SignIn(ctx, "+10000000000", hash, "000000")
		var rpcErr *RPCError
		if !errors.As(err, &rpcErr) || rpcErr.Message != "CODE_INVALID" {
			t.Fatalf("want CODE_INVALID, got %v", err)
		}
	})

	t.Run("session_revoked_is_classified", func(t *testing.T) {
		_, connection, _ := startFakeClient(t, func(request tl.Dynamic) ([]byte, error) {
			return encodeFakeResult(fakeRpcError(401, "SESSION_REVOKED"))
		})
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_, _, err := connection.SendCode(ctx, "+10000000000")
		if !IsSessionInvalid(err) {
			t.Fatalf("want session invalid classification, got %v", err)
		}
		if IsPasswordNeeded(err) {
			t.Fatal("revoked session misclassified as password needed")
		}
	})
}

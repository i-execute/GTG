package core

import (
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"io"
	"math/big"
)

var ErrDHParams = errors.New("gtg: dh parameters rejected")

const DHKeySize = 256

var dhKnownPrimeHex = "FFFFFFFFFFFFFFFFC90FDAA22168C234C4C6628B80DC1CD129024E088A67CC74" +
	"020BBEA63B139B22514A08798E3404DDEF9519B3CD3A431B302B0A6DF25F1437" +
	"4FE1356D6D51C245E485B576625E7EC6F44C42E9A637ED6B0BFF5CB6F406B7ED" +
	"EE386BFB5A899FA5AE9F24117C4B1FE649286651ECE45B3DC2007CB8A163BF05" +
	"98DA48361C55D39A69163FA8FD24CF5F83655D23DCA3AD961C62F356208552BB" +
	"9ED529077096966D670C354E4ABC9804F1746C08CA237327FFFFFFFFFFFFFFFF"

type DHGroup struct {
	G *big.Int
	P *big.Int
}

var (
	dhKnownPrime *big.Int
	dhKnownGroup DHGroup
)

func init() {
	dhKnownPrime, _ = new(big.Int).SetString(dhKnownPrimeHex, 16)
	dhKnownGroup = DHGroup{G: big.NewInt(3), P: dhKnownPrime}
}

func KnownDHGroup() DHGroup {
	return DHGroup{G: new(big.Int).Set(dhKnownGroup.G), P: new(big.Int).Set(dhKnownGroup.P)}
}

func DHGroupFrom(g int, p []byte) (DHGroup, error) {
	prime := new(big.Int).SetBytes(p)
	if prime.Sign() <= 0 {
		return DHGroup{}, ErrDHParams
	}
	return DHGroup{G: big.NewInt(int64(g)), P: prime}, nil
}

func (group DHGroup) Validate() error {
	if group.G == nil || group.P == nil {
		return ErrDHParams
	}
	if group.G.Cmp(big.NewInt(2)) < 0 || group.G.Cmp(big.NewInt(7)) > 0 {
		return ErrDHParams
	}
	if group.P.Bit(0) == 0 || group.P.BitLen() < 8 {
		return ErrDHParams
	}
	if group.P.Cmp(dhKnownPrime) == 0 {
		return nil
	}
	if !group.P.ProbablyPrime(30) {
		return ErrDHParams
	}
	half := new(big.Int).Rsh(group.P, 1)
	if !half.ProbablyPrime(30) {
		return ErrDHParams
	}
	return nil
}

func (group DHGroup) ValidatePeer(value []byte) (*big.Int, error) {
	if err := group.Validate(); err != nil {
		return nil, err
	}
	peer := new(big.Int).SetBytes(value)
	one := big.NewInt(1)
	limit := new(big.Int).Sub(group.P, one)
	if peer.Cmp(one) <= 0 || peer.Cmp(limit) >= 0 {
		return nil, ErrDHParams
	}
	residue := new(big.Int).Exp(peer, new(big.Int).Rsh(group.P, 1), group.P)
	if residue.Cmp(one) != 0 {
		return nil, ErrDHParams
	}
	return peer, nil
}

func (group DHGroup) Generate(rng io.Reader) (*big.Int, []byte, error) {
	if rng == nil {
		rng = rand.Reader
	}
	if err := group.Validate(); err != nil {
		return nil, nil, err
	}
	raw := make([]byte, DHKeySize)
	if _, err := io.ReadFull(rng, raw); err != nil {
		return nil, nil, err
	}
	exponent := new(big.Int).SetBytes(raw)
	clear(raw)
	public := new(big.Int).Exp(group.G, exponent, group.P)
	return exponent, dhPad(public), nil
}

func (group DHGroup) MixServerRandom(exponent *big.Int, serverRandom []byte) error {
	if exponent == nil || len(serverRandom) == 0 {
		return nil
	}
	mixed := dhPad(exponent)
	for index := range mixed {
		mixed[DHKeySize-1-index] ^= serverRandom[len(serverRandom)-1-index%len(serverRandom)]
	}
	combined := new(big.Int).SetBytes(mixed)
	clear(mixed)
	exponent.Set(combined)
	return nil
}

func (group DHGroup) Shared(peerPublic *big.Int, exponent *big.Int) ([]byte, error) {
	if peerPublic == nil || exponent == nil {
		return nil, ErrDHParams
	}
	if err := group.Validate(); err != nil {
		return nil, err
	}
	shared := new(big.Int).Exp(peerPublic, exponent, group.P)
	if shared.Cmp(big.NewInt(1)) <= 0 {
		return nil, ErrDHParams
	}
	return dhPad(shared), nil
}

func (group DHGroup) SharedFromBytes(peerPublic, exponent []byte) ([]byte, error) {
	peer, err := group.ValidatePeer(peerPublic)
	if err != nil {
		return nil, err
	}
	return group.Shared(peer, new(big.Int).SetBytes(exponent))
}

func DHPad(value []byte) []byte {
	padded := make([]byte, DHKeySize)
	copy(padded[DHKeySize-min(DHKeySize, len(value)):], value)
	return padded
}

func dhPad(value *big.Int) []byte {
	return DHPad(value.Bytes())
}

func DHRandomBytes(n int) ([]byte, error) {
	out := make([]byte, n)
	if _, err := rand.Read(out); err != nil {
		return nil, err
	}
	return out, nil
}

func DHFingerprintMatches(a, b [8]byte) bool {
	return subtle.ConstantTimeCompare(a[:], b[:]) == 1
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

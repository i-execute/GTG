package schema

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	_ "embed"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/i-execute/GTG/internal/tlparse"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
)

//go:generate go run pack_gen.go

//go:embed builtin_bundle.dat
var builtinBundle []byte

var (
	builtinRawOnce   sync.Once
	builtinAPITL     string
	builtinMTProtoTL string
	builtinWireTL    string
	builtinRawErr    error

	builtinCount       atomic.Int64
	builtinSchemaReady atomic.Pointer[tl.Schema]

	builtinSHAOnce sync.Once
	builtinSHA256  string
)

func xorBuiltinStream(data, nonce []byte) {
	s0 := binary.LittleEndian.Uint64(nonce[0:8]) ^ 0x9e3779b97f4a7c15
	s1 := binary.LittleEndian.Uint64(nonce[8:16]) ^ 0xbf58476d1ce4e5b9
	i := 0
	for i < len(data) {
		s0 += 0x9e3779b97f4a7c15
		z := s0 ^ s1
		z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
		z = (z ^ (z >> 27)) * 0x94d049bb133111eb
		z ^= z >> 31
		s1 = (s1 << 17) | (s1 >> 47)
		s1 ^= z
		for b := 0; b < 8 && i < len(data); b++ {
			data[i] ^= byte(z >> (8 * b))
			i++
		}
	}
}

func initBuiltinRaw() {
	builtinRawOnce.Do(func() {
		if len(builtinBundle) <= 16 {
			builtinRawErr = fmt.Errorf("%w: truncated embedded schema bundle", ErrValidate)
			return
		}
		masked := make([]byte, len(builtinBundle)-16)
		copy(masked, builtinBundle[16:])
		xorBuiltinStream(masked, builtinBundle[:16])

		zr := flate.NewReader(bytes.NewReader(masked))
		// The embedded TL text expands about fourfold. Keep the three
		// immutable strings in one backing store, including on bundle updates.
		var text strings.Builder
		text.Grow(4 * len(masked))
		_, err := io.Copy(&text, zr)
		_ = zr.Close()
		clear(masked)
		if err != nil {
			builtinRawErr = fmt.Errorf("%w: unpack embedded schema bundle: %v", ErrValidate, err)
			return
		}
		plain := text.String()
		readPart := func(off int) (string, int, bool) {
			if off+4 > len(plain) {
				return "", 0, false
			}
			n := int(binary.LittleEndian.Uint32([]byte(plain[off : off+4])))
			off += 4
			if n < 0 || n > len(plain)-off {
				return "", 0, false
			}
			return plain[off : off+n], off + n, true
		}
		api, off, ok := readPart(0)
		if !ok {
			builtinRawErr = fmt.Errorf("%w: invalid embedded schema part 0", ErrValidate)
			return
		}
		mt, off, ok := readPart(off)
		if !ok {
			builtinRawErr = fmt.Errorf("%w: invalid embedded schema part 1", ErrValidate)
			return
		}
		wire, off, ok := readPart(off)
		if !ok || off != len(plain) {
			builtinRawErr = fmt.Errorf("%w: invalid embedded schema part 2", ErrValidate)
			return
		}
		builtinAPITL = api
		builtinMTProtoTL = mt
		builtinWireTL = wire
	})
	if builtinRawErr != nil {
		panic(builtinRawErr)
	}
}

func parseBuiltinDeclarations() []tl.Declaration {
	initBuiltinRaw()
	var all []tl.Declaration
	for _, source := range []struct{ name, text string }{{"builtin_api.tl", builtinAPITL}, {"builtin_mtproto.tl", builtinMTProtoTL}} {
		decls, err := tlparse.ParseString(source.text)
		if err != nil {
			panic(fmt.Errorf("%w: %s: %v", ErrValidate, source.name, err))
		}
		if all == nil {
			all = decls
		} else {
			all = append(all, decls...)
		}
	}
	var err error
	all, err = tlparse.MergeWire(all, BuiltinWire(), builtinMTProtoTL)
	if err != nil {
		panic(fmt.Errorf("%w: builtin wire: %v", ErrValidate, err))
	}
	builtinCount.Store(int64(len(all)))
	return all
}

var readBuiltinLayer = sync.OnceValue(func() int {
	initBuiltinRaw()
	layer, err := layerFromTL([]byte(builtinAPITL))
	if err != nil {
		panic(fmt.Errorf("%w: embedded builtin_api.tl: %v", ErrValidate, err))
	}
	return layer
})

var readBuiltinSchema = sync.OnceValue(func() *tl.Schema {
	s, err := tl.Build(parseBuiltinDeclarations())
	if err != nil {
		panic(fmt.Errorf("%w: builtin build: %v", ErrValidate, err))
	}
	builtinSchemaReady.Store(s)
	return s
})

var readBuiltinRegistry = sync.OnceValue(func() *tlpack.Registry {
	var ds []tl.Declaration
	if s := builtinSchemaReady.Load(); s != nil {
		ds = s.Declarations()
	} else {
		ds = parseBuiltinDeclarations()
	}
	reg, err := tlpack.Compile(ds)
	if err != nil {
		panic(fmt.Errorf("%w: builtin compile: %v", ErrValidate, err))
	}
	return reg
})

// Builtin returns the embedded pinned TL schema, built on first use.
func Builtin() *tl.Schema { return readBuiltinSchema() }

// BuiltinRegistry compiles the embedded schema without retaining its intermediate declarations.
func BuiltinRegistry() *tlpack.Registry { return readBuiltinRegistry() }

// BuiltinLayer returns the Telegram API layer declared in the embedded snapshot.
func BuiltinLayer() int { return readBuiltinLayer() }

var readBuiltinReport = sync.OnceValue(func() Report {
	s := Builtin()
	layer := BuiltinLayer()
	report := Report{Layer: layer, BuiltinLayer: layer, Declarations: s.Len(), Source: "builtin"}
	for _, name := range s.Names() {
		d, _ := s.Header(name)
		if d.Function {
			report.Methods++
		}
	}
	report.Constructors = report.Declarations - report.Methods
	crc := CheckCRC([]byte(builtinAPITL), []byte(builtinMTProtoTL), []byte(builtinWireTL))
	report.CRCMatches, report.CRCMismatch, report.CRCRatio = crc.Matches, crc.Mismatch, crc.Ratio()
	return report
})

func builtinAccepted() *Accepted {
	return &Accepted{Schema: Builtin(), Registry: BuiltinRegistry(), Layer: BuiltinLayer(), Report: readBuiltinReport()}
}

// BuiltinSHA256 returns the SHA-256 digest of the embedded schema inputs.
func BuiltinSHA256() string {
	initBuiltinRaw()
	builtinSHAOnce.Do(func() {
		h := sha256.New()
		h.Write([]byte(builtinAPITL))
		h.Write([]byte(builtinMTProtoTL))
		h.Write([]byte(builtinWireTL))
		builtinSHA256 = hex.EncodeToString(h.Sum(nil))
	})
	return builtinSHA256
}

// BuiltinWire returns the MTProto wire-level envelope declarations that are
// commented out in upstream mtproto.tl files.
func BuiltinWire() []tl.Declaration {
	initBuiltinRaw()
	decls, err := tlparse.ParseString(builtinWireTL)
	if err != nil {
		panic(err)
	}
	return decls
}

// BuiltinSchema is an alias for Builtin kept for compatibility with callers
// referencing the embedded schema by its older name.
func BuiltinSchema() *tl.Schema {
	return Builtin()
}

// BuiltinDeclarations reports the number of declarations in the embedded schema.
func BuiltinDeclarations() int {
	if n := builtinCount.Load(); n > 0 {
		return int(n)
	}
	return len(parseBuiltinDeclarations())
}

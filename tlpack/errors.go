package tlpack

import (
	"errors"
	"fmt"
	"strings"
)

var ErrCodec = errors.New("gtg/tlpack: invalid TL value")
var ErrLimit = errors.New("gtg/tlpack: decode limit exceeded")
var ErrSchema = errors.New("gtg/tlpack: invalid schema")
var ErrRegistry = errors.New("gtg/tlpack: no registry")
var ErrUnknownConstructor = errors.New("gtg/tlpack: unknown constructor")

type UnknownError struct {
	ID   uint32
	Path []string
	Raw  []byte
}

func (e *UnknownError) Error() string {
	return fmt.Sprintf("gtg/tlpack: unknown constructor %08x at %s", e.ID, strings.Join(e.Path, "."))
}

func (e *UnknownError) Unwrap() error { return ErrUnknownConstructor }

type Unknown struct {
	ID  uint32
	Raw []byte
}

func (u Unknown) Clone() Unknown {
	u.Raw = append([]byte(nil), u.Raw...)
	return u
}

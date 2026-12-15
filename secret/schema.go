package secret

import (
	"embed"
	"sync"

	"github.com/i-execute/GTG/internal/tlparse"
	"github.com/i-execute/GTG/tl"
)

//go:embed decrypted.tl
var decryptedTL embed.FS

var (
	schemaOnce sync.Once
	schemaObj  *tl.Schema
	schemaErr  error
)

const SecretLayer = 143

func Schema() *tl.Schema {
	schemaOnce.Do(func() {
		raw, err := decryptedTL.ReadFile("decrypted.tl")
		if err != nil {
			schemaErr = err
			return
		}
		extra, err := tlparse.ParseString(string(raw))
		if err != nil {
			schemaErr = err
			return
		}
		schemaObj, schemaErr = tl.Build(extra)
	})
	if schemaErr != nil {
		panic(schemaErr)
	}
	return schemaObj
}

package botapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/i-execute/GTG/internal/botdocs"
)

type CatalogSpec = botdocs.Spec
type CatalogFieldSpec = botdocs.FieldSpec
type CatalogTypeSpec = botdocs.TypeSpec
type CatalogMethodSpec = botdocs.MethodSpec

type CatalogMetadata struct {
	SourceURL string
	Digest    string
	Revision  string
	Types     int
	Methods   int
}

func CatalogInfo() CatalogMetadata { return catalog.Load().meta }

func ApplyCatalogJSON(r io.Reader) error {
	ticket := catalogTicket.Add(1)
	const maxBytes = 8 << 20
	if r == nil {
		return botdocs.ErrRejected
	}
	data, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return err
	}
	if len(data) > maxBytes {
		return fmt.Errorf("%w: catalog exceeds %d bytes", botdocs.ErrRejected, maxBytes)
	}
	var spec CatalogSpec
	if err := json.Unmarshal(data, &spec); err != nil {
		return err
	}
	return applySpecAt(context.Background(), ticket, spec, false)
}

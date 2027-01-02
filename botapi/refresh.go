package botapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/i-execute/GTG/internal/botdocs"
	"github.com/i-execute/GTG/internal/sched"
)

const EnvRefreshCron = "GTG_SCHEMA_REFRESH_BOTAPI_CRON"

var catalogSource = botdocs.SourceURL

// ErrCatalogSuperseded indicates that a newer successful update was already published.
var ErrCatalogSuperseded = errors.New("bot API catalog update superseded")

func RefreshCatalog(ctx context.Context, client *http.Client) error {
	ticket := catalogTicket.Add(1)
	spec, err := botdocs.Fetch(ctx, client, catalogSource)
	if err != nil {
		return err
	}
	return applySpecAt(ctx, ticket, spec, true)
}

func ApplySpec(spec CatalogSpec) error {
	return applySpecAt(context.Background(), catalogTicket.Add(1), spec, false)
}

func applySpecAt(ctx context.Context, ticket uint64, spec CatalogSpec, fetched bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := botdocs.Validate(spec); err != nil {
		return err
	}
	variants := make(map[catalogMember]string)
	types := make([]TypeInfo, 0, len(spec.Types))
	for _, value := range spec.Types {
		fields := make([]FieldInfo, len(value.Fields))
		for index, field := range value.Fields {
			if field.Variant != "" {
				variants[catalogMember{owner: value.Name, name: field.Name}] = field.Variant
			}
			fields[index] = FieldInfo{Name: field.Name, Type: field.Type, Optional: field.Optional}
		}
		types = append(types, TypeInfo{Name: value.Name, Fields: fields, Variants: append([]string(nil), value.Variants...)})
	}
	methods := make([]MethodInfo, 0, len(spec.Methods))
	for _, value := range spec.Methods {
		parameters := make([]FieldInfo, len(value.Parameters))
		for index, field := range value.Parameters {
			if field.Variant != "" {
				variants[catalogMember{method: true, owner: value.Name, name: field.Name}] = field.Variant
			}
			parameters[index] = FieldInfo{Name: field.Name, Type: field.Type, Optional: field.Optional}
		}
		methods = append(methods, MethodInfo{Name: value.Name, Parameters: parameters})
	}
	if len(types) == 0 || len(methods) == 0 {
		return botdocs.ErrRejected
	}
	next := newCatalogState(ticket, CatalogMetadata{SourceURL: spec.SourceURL, Digest: spec.Digest, Revision: spec.Revision, Types: len(types), Methods: len(methods)}, types, methods, variants)
	for {
		current := catalog.Load()
		if current.generation >= ticket {
			return ErrCatalogSuperseded
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if fetched {
			if err := botdocs.CheckRevision(spec.Revision, current.meta.Revision); err != nil {
				return fmt.Errorf("%w: %w", ErrCatalogSuperseded, err)
			}
		}
		if catalog.CompareAndSwap(current, next) {
			return nil
		}
	}
}

func StartCatalogRefresh(ctx context.Context, client *http.Client) {
	sched.StartAuto(ctx, EnvRefreshCron, func(ctx context.Context) error {
		return scheduledCatalog.run(ctx, client, RefreshCatalog)
	})
}

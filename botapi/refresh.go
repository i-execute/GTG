package botapi

import (
	"context"
	"net/http"

	"github.com/i-execute/GTG/internal/botdocs"
	"github.com/i-execute/GTG/internal/sched"
)

const EnvRefreshCron = "GTG_SCHEMA_REFRESH_BOTAPI_CRON"

var catalogSource = botdocs.SourceURL

func RefreshCatalog(ctx context.Context, client *http.Client) error {
	spec, err := botdocs.Fetch(ctx, client, catalogSource)
	if err != nil {
		return err
	}
	return ApplySpec(spec)
}

func ApplySpec(spec botdocs.Spec) error {
	if err := botdocs.Validate(spec); err != nil {
		return err
	}
	types := make([]TypeInfo, 0, len(spec.Types))
	for _, value := range spec.Types {
		fields := make([]FieldInfo, len(value.Fields))
		for index, field := range value.Fields {
			fields[index] = FieldInfo{Name: field.Name, Type: field.Type, Optional: field.Optional}
		}
		types = append(types, TypeInfo{Name: value.Name, Fields: fields, Variants: append([]string(nil), value.Variants...)})
	}
	methods := make([]MethodInfo, 0, len(spec.Methods))
	for _, value := range spec.Methods {
		parameters := make([]FieldInfo, len(value.Parameters))
		for index, field := range value.Parameters {
			parameters[index] = FieldInfo{Name: field.Name, Type: field.Type, Optional: field.Optional}
		}
		methods = append(methods, MethodInfo{Name: value.Name, Parameters: parameters})
	}
	if len(types) == 0 || len(methods) == 0 {
		return botdocs.ErrRejected
	}
	catalog.Store(&catalogState{types: types, methods: methods})
	return nil
}

func StartCatalogRefresh(ctx context.Context, client *http.Client) {
	sched.StartAuto(ctx, EnvRefreshCron, func(ctx context.Context) error {
		return RefreshCatalog(ctx, client)
	})
}

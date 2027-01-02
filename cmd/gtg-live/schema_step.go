package main

import (
	"context"
	"fmt"
	"path/filepath"
	"time"

	"github.com/i-execute/GTG/client"
	"github.com/i-execute/GTG/schema"
)

func schemaCacheDir(vaultPath string) string {
	return filepath.Join(filepath.Dir(vaultPath), "schema-cache")
}

func schemaOptions(vaultPath, modeOverride string, refresh bool) (schema.ResolveOptions, schema.Mode) {
	dir := schemaCacheDir(vaultPath)
	configured := schema.ModeFromDirOr(dir, modeOverride)
	effective := configured
	if !refresh && configured == schema.ModeTrack {
		effective = schema.ModeOffline
	}
	return schema.ResolveOptions{Mode: effective, CacheDir: dir}, configured
}
func resolveSchema(ctx context.Context, vaultPath, modeOverride string, refresh bool) (*schema.Accepted, schema.Report, schema.Mode, error) {
	opts, mode := schemaOptions(vaultPath, modeOverride, refresh)
	a, e := schema.Resolve(ctx, opts)
	if e != nil {
		return nil, schema.Report{}, mode, e
	}
	return a, a.Report, mode, nil
}

func runS1(ctx context.Context, rep *report, vaultPath, modeOverride string) {
	start := time.Now()
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	accepted, report, usedMode, err := resolveSchema(ctx, vaultPath, modeOverride, true)
	if err != nil {
		st := fail
		if usedMode == schema.ModePinned {
			st = pass
		}
		rep.add("S1", "schema", st, fmt.Sprintf("mode=%s %v", usedMode, err), time.Since(start))
		return
	}
	detail := fmt.Sprintf("mode=%s layer=%d builtin=%d decls=%d crc=%.3f", usedMode, accepted.Layer, report.BuiltinLayer, report.Declarations, report.CRCRatio)
	if report.TDLibChecked {
		detail += fmt.Sprintf(" tdlib=%d", report.TDLibLayer)
	}
	for _, warning := range report.Warnings {
		rep.note("S1 schema: " + warning)
	}
	if usedMode != schema.ModePinned {
		diff := schema.DiffSchemas(accepted.Schema, schema.Builtin())
		diff.CacheLayer = accepted.Layer
		diff.BuiltinLayer = schema.BuiltinLayer()
		detail += " | " + diff.Summary()
	}

	rep.add("S1", "schema", pass, detail, time.Since(start))
}

func applySchemaToClient(connection *client.Client, vaultPath, modeOverride string, rep *report, step string) int {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	opts, mode := schemaOptions(vaultPath, modeOverride, false)
	accepted, err := connection.SyncSchema(ctx, opts)
	if err != nil || accepted == nil {
		rep.add(step, "schema", skip, fmt.Sprintf("mode=%s active layer=%d (%v)", mode, connection.ActiveLayer(), err), 0)
		return connection.ActiveLayer()
	}
	rep.add(step, "schema", pass, fmt.Sprintf("mode=%s layer=%d", mode, accepted.Layer), 0)
	return connection.ActiveLayer()
}

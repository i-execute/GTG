package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/i-execute/GTG/schema"
)

func main() {
	if len(os.Args) < 2 || os.Args[1] != "schema" || len(os.Args) < 3 {
		usage()
		os.Exit(2)
	}
	command := os.Args[2]
	args := flag.NewFlagSet("gtg schema "+command, flag.ContinueOnError)
	cacheFlag := args.String("cache", defaultCacheDir(), "schema cache directory")
	allowLower := args.Bool("allow-lower", false, "accept a layer below the builtin one")
	timeout := args.Duration("timeout", 45*time.Second, "network timeout for fetch")
	var source, revision, lockFile string
	if command == "fetch" {
		args.StringVar(&source, "source", "tdlib", "schema source: tdlib or desktop")
		args.StringVar(&revision, "revision", "latest", "TDLib revision: latest or a full commit SHA")
		args.StringVar(&lockFile, "lock", "", "write reproducible raw TDLib source lock to this file")
	}
	if err := args.Parse(os.Args[3:]); err != nil {
		os.Exit(2)
	}
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	var err error
	switch command {
	case "fetch":
		err = runFetch(ctx, *cacheFlag, *allowLower, source, revision, lockFile)
	case "diff":
		err = runDiffContext(ctx, *cacheFlag)
	case "verify":
		err = runVerify(ctx, *cacheFlag, *allowLower)
	case "use":
		if args.NArg() != 1 {
			err = fmt.Errorf("usage: gtg schema use <pinned|track|offline>")
			break
		}
		err = runUse(*cacheFlag, args.Arg(0))
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "gtg schema:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: gtg schema fetch|diff|verify|use [flags]")
}

func defaultCacheDir() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return filepath.Join("gtg-schema-cache")
	}
	return filepath.Join(home, ".gtg", "schema-cache")
}

func newStore(cacheDir string) (*schema.DesktopStore, error) {
	return schema.NewDesktop(schema.DesktopOptions{Dir: cacheDir})
}

func validateOptions(allowLower bool) schema.ValidateOptions {
	return schema.ValidateOptions{
		BuiltinLayer: schema.BuiltinLayer(),
		BuiltinDecls: schema.Builtin().Len(),
		AllowLower:   allowLower,
	}
}

func runFetch(ctx context.Context, cacheDir string, allowLower bool, source, revision, lockFile string) error {
	var store *schema.DesktopStore
	var err error
	switch source {
	case "tdlib":
		store, err = schema.NewTDLib(schema.TDLibOptions{Dir: cacheDir, Revision: revision})
	case "desktop":
		if revision != "" && revision != "latest" || lockFile != "" {
			return fmt.Errorf("-revision and -lock require -source tdlib")
		}
		store, err = newStore(cacheDir)
	default:
		return fmt.Errorf("unknown source %q; choose tdlib or desktop", source)
	}
	if err != nil {
		return err
	}
	return runFetchAndLock(ctx, store, cacheDir, validateOptions(allowLower), lockFile)
}

func runFetchStore(ctx context.Context, store *schema.DesktopStore, cacheDir string, opts schema.ValidateOptions) error {
	return runFetchAndLock(ctx, store, cacheDir, opts, "")
}

func runFetchAndLock(ctx context.Context, store *schema.DesktopStore, cacheDir string, opts schema.ValidateOptions, lockFile string) error {
	if lockFile != "" {
		target, e := filepath.Abs(lockFile)
		if e != nil {
			return e
		}
		cache, e := filepath.Abs(cacheDir)
		if e != nil {
			return e
		}
		for _, n := range []string{"api.tl", "mtproto.tl", "meta.json", "mode", "schema.lock", ".gtg-previous-api.tl", ".gtg-previous-mtproto.tl"} {
			if target == filepath.Join(cache, n) {
				return fmt.Errorf("source lock must not overwrite cache files")
			}
		}
	}
	accepted, err := schema.TrackAndPersist(ctx, schema.ResolveOptions{Mode: schema.ModeTrack, Store: store, Validate: opts, AllowLower: opts.AllowLower})
	if err != nil {
		return err
	}
	if lockFile != "" {
		lock, e := accepted.Meta.TDLibLock()
		if e != nil {
			return e
		}
		data, e := json.MarshalIndent(lock, "", "  ")
		if e != nil {
			return e
		}
		f, e := os.CreateTemp(filepath.Dir(lockFile), ".tdlib-source-lock-*")
		if e != nil {
			return e
		}
		defer os.Remove(f.Name())
		if _, e = f.Write(append(data, '\n')); e == nil {
			e = f.Sync()
		}
		closeErr := f.Close()
		if e != nil {
			return e
		}
		if closeErr != nil {
			return closeErr
		}
		if e = os.Rename(f.Name(), lockFile); e != nil {
			return e
		}
	}
	printReport(accepted.Report)
	mode, _ := schema.ReadMode(cacheDir)
	fmt.Printf("mode=%s cache=%s\n", mode, cacheDir)
	return nil
}
func runDiff(cacheDir string) error { return runDiffContext(context.Background(), cacheDir) }
func runDiffContext(ctx context.Context, cacheDir string) error {
	report, err := cachedDiff(ctx, cacheDir)
	if err != nil {
		return err
	}
	fmt.Println(report.Summary())
	for _, line := range report.Examples(10) {
		fmt.Println(line)
	}
	return nil
}

func cachedDiff(ctx context.Context, cacheDir string) (schema.DiffReport, error) {
	accepted, err := schema.Resolve(ctx, schema.ResolveOptions{Mode: schema.ModeOffline, CacheDir: cacheDir, AllowLower: true})
	if err != nil {
		return schema.DiffReport{}, fmt.Errorf("cache unavailable or invalid (run gtg schema fetch): %w", err)
	}
	report := schema.DiffSchemas(accepted.Schema, schema.Builtin())
	report.CacheLayer = accepted.Layer
	report.BuiltinLayer = schema.BuiltinLayer()
	return report, nil
}

func runVerify(ctx context.Context, cacheDir string, allowLower bool) error {
	accepted, err := schema.Resolve(ctx, schema.ResolveOptions{Mode: schema.ModeOffline, CacheDir: cacheDir, AllowLower: allowLower})
	if err != nil {
		return err
	}
	printReport(accepted.Report)
	return nil
}

func runUse(cacheDir, value string) error {
	mode, err := schema.ParseMode(value)
	if err != nil {
		return err
	}
	if err := schema.WriteMode(cacheDir, mode); err != nil {
		return err
	}
	fmt.Printf("schema mode=%s cache=%s\n", mode, cacheDir)
	return nil
}

func printReport(report schema.Report) {
	fmt.Printf("layer=%d builtin=%d declarations=%d constructors=%d methods=%d crc=%.3f (%d/%d)\n",
		report.Layer, report.BuiltinLayer, report.Declarations, report.Constructors, report.Methods,
		report.CRCRatio, report.CRCMatches, report.CRCMismatch)
	if report.TDLibChecked {
		fmt.Printf("tdlib_layer=%d\n", report.TDLibLayer)
	}
	if report.Commit != "" {
		fmt.Printf("commit=%s source=%s\n", report.Commit, report.Source)
	}
	for _, warning := range report.Warnings {
		fmt.Printf("warning: %s\n", warning)
	}
}

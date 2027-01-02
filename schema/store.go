package schema

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/i-execute/GTG/internal/tlparse"
	"github.com/i-execute/GTG/tl"
)

var ErrStore = errors.New("gtg: invalid schema store")

const (
	DefaultCommitURL  = "https://api.github.com/repos/tdlib/td/commits/HEAD"
	DefaultSourceBase = "https://raw.githubusercontent.com/tdlib/td"
	maxLockSize       = 1 << 20
	maxSourceSize     = 32 << 20
)

type Source struct {
	Name   string `json:"name"`
	Source string `json:"source"`
	SHA256 string `json:"sha256"`
}

type Lock struct {
	SchemaRevision string   `json:"schema_revision"`
	Layer          int      `json:"layer"`
	Schemas        []Source `json:"schemas"`
}

type Snapshot struct {
	Lock   Lock
	Schema *tl.Schema
}

type Options struct {
	LockPath      string
	CacheDir      string
	Client        *http.Client
	CommitURL     string
	SourceBase    string
	AllowInsecure bool
}

type Store struct {
	lockPath      string
	cacheDir      string
	client        *http.Client
	commitURL     string
	sourceBase    string
	allowInsecure bool
}

func New(options Options) (*Store, error) {
	if options.LockPath == "" || options.CacheDir == "" {
		return nil, ErrStore
	}
	if options.Client == nil {
		options.Client = &http.Client{Timeout: 60 * time.Second}
	}
	if options.CommitURL == "" {
		options.CommitURL = DefaultCommitURL
	}
	if options.SourceBase == "" {
		options.SourceBase = DefaultSourceBase
	}
	if !validURL(options.CommitURL, options.AllowInsecure) || !validURL(options.SourceBase, options.AllowInsecure) {
		return nil, ErrStore
	}
	return &Store{lockPath: options.LockPath, cacheDir: options.CacheDir, client: options.Client, commitURL: strings.TrimSuffix(options.CommitURL, "/"), sourceBase: strings.TrimSuffix(options.SourceBase, "/"), allowInsecure: options.AllowInsecure}, nil
}

func (x *Store) Load(ctx context.Context) (Snapshot, error) {
	if x == nil || ctx == nil {
		return Snapshot{}, ErrStore
	}
	if err := ctx.Err(); err != nil {
		return Snapshot{}, err
	}
	lock, err := readLock(x.lockPath, x.allowInsecure)
	if err != nil {
		return Snapshot{}, err
	}
	data := make([][]byte, len(lock.Schemas))
	fetched := make([]bool, len(lock.Schemas))
	for index, source := range lock.Schemas {
		data[index], err = x.readCached(lock.SchemaRevision, source)
		if err != nil {
			data[index], err = x.fetch(ctx, source.Source)
			if err != nil {
				clearAll(data)
				return Snapshot{}, err
			}
			if !matches(data[index], source.SHA256) {
				clearAll(data)
				return Snapshot{}, ErrStore
			}
			fetched[index] = true
		}
	}
	snapshot, err := build(lock, data, x.allowInsecure)
	if err != nil {
		clearAll(data)
		return Snapshot{}, err
	}
	for index, source := range lock.Schemas {
		if fetched[index] {
			if err := x.writeCached(lock.SchemaRevision, source.Name, data[index]); err != nil {
				clearAll(data)
				return Snapshot{}, err
			}
		}
	}
	clearAll(data)
	return snapshot, nil
}

func (x *Store) Refresh(ctx context.Context, target string) (Snapshot, error) {
	if x == nil || ctx == nil {
		return Snapshot{}, ErrStore
	}
	if err := ctx.Err(); err != nil {
		return Snapshot{}, err
	}
	current, err := readLock(x.lockPath, x.allowInsecure)
	if err != nil {
		return Snapshot{}, err
	}
	commit, err := x.resolve(ctx, target)
	if err != nil {
		return Snapshot{}, err
	}
	if commit == current.SchemaRevision {
		return x.Load(ctx)
	}
	layer, err := x.layer(ctx, commit)
	if err != nil {
		return Snapshot{}, err
	}
	next := Lock{SchemaRevision: commit, Layer: layer, Schemas: make([]Source, len(current.Schemas))}
	data := make([][]byte, len(current.Schemas))
	for index, source := range current.Schemas {
		location := x.sourceBase + "/" + commit + "/td/generate/scheme/" + source.Name + ".tl"
		data[index], err = x.fetch(ctx, location)
		if err != nil {
			clearAll(data)
			return Snapshot{}, err
		}
		digest := sha256.Sum256(data[index])
		next.Schemas[index] = Source{Name: source.Name, Source: location, SHA256: hex.EncodeToString(digest[:])}
	}
	snapshot, err := build(next, data, x.allowInsecure)
	if err != nil {
		clearAll(data)
		return Snapshot{}, err
	}
	guard, err := lockStoreRefresh(ctx, x.lockPath)
	if err != nil {
		clearAll(data)
		return Snapshot{}, err
	}
	defer guard.Close()
	published, err := readLock(x.lockPath, x.allowInsecure)
	if err != nil {
		clearAll(data)
		return Snapshot{}, err
	}
	if !equalSourceLock(published, current) && !equalSourceLock(published, next) {
		clearAll(data)
		return Snapshot{}, fmt.Errorf("%w: source lock changed from %s to %s during refresh", ErrStaleCache, current.SchemaRevision, published.SchemaRevision)
	}
	for index, source := range next.Schemas {
		if err := ctx.Err(); err != nil {
			clearAll(data)
			return Snapshot{}, err
		}
		if err := x.writeCached(next.SchemaRevision, source.Name, data[index]); err != nil {
			clearAll(data)
			return Snapshot{}, err
		}
	}
	encoded, err := json.MarshalIndent(next, "", "  ")
	clearAll(data)
	if err != nil {
		return Snapshot{}, err
	}
	if err := ctx.Err(); err != nil {
		return Snapshot{}, err
	}
	if equalSourceLock(published, next) {
		return snapshot, nil
	}
	if err := atomicWrite(x.lockPath, append(encoded, '\n'), 0o644); err != nil {
		return Snapshot{}, err
	}
	return snapshot, nil
}

func (x *Store) Watch(ctx context.Context, interval time.Duration, notify func(Snapshot, error)) error {
	if x == nil || ctx == nil || interval <= 0 {
		return ErrStore
	}
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		snapshot, err := x.Refresh(ctx, "latest")
		if err := ctx.Err(); err != nil {
			return err
		}
		if notify != nil {
			notify(snapshot, err)
		}
		if err := wait(ctx, interval); err != nil {
			return err
		}
	}
}

func ReadLock(path string) (Lock, error) {
	return readLock(path, false)
}

func readLock(path string, allowInsecure bool) (Lock, error) {
	data, err := readFile(path, maxLockSize)
	if err != nil {
		return Lock{}, err
	}
	defer clear(data)
	var lock Lock
	if err := json.Unmarshal(data, &lock); err != nil || !validLock(lock, allowInsecure) {
		return Lock{}, ErrStore
	}
	return lock, nil
}

func build(lock Lock, sources [][]byte, allowInsecure bool) (Snapshot, error) {
	if !validLock(lock, allowInsecure) || len(sources) != len(lock.Schemas) {
		return Snapshot{}, ErrStore
	}
	declarations := make([]tl.Declaration, 0, 2048)
	for index, source := range sources {
		if !matches(source, lock.Schemas[index].SHA256) {
			return Snapshot{}, ErrStore
		}
		parsed, err := tlparse.Parse(source)
		if err != nil {
			return Snapshot{}, err
		}
		declarations = append(declarations, parsed...)
	}
	value, err := tl.Build(declarations)
	if err != nil {
		return Snapshot{}, err
	}
	return Snapshot{Lock: cloneLock(lock), Schema: value}, nil
}

func (x *Store) resolve(ctx context.Context, target string) (string, error) {
	if target == "latest" {
		data, err := x.fetch(ctx, x.commitURL)
		if err != nil {
			return "", err
		}
		defer clear(data)
		var result struct {
			SHA string `json:"sha"`
		}
		if err := json.Unmarshal(data, &result); err != nil || !validRevision(result.SHA) {
			return "", ErrStore
		}
		return result.SHA, nil
	}
	if !validRevision(target) {
		return "", ErrStore
	}
	return target, nil
}

func (x *Store) layer(ctx context.Context, revision string) (int, error) {
	data, err := x.fetch(ctx, x.sourceBase+"/"+revision+"/td/telegram/Version.h")
	if err != nil {
		return 0, err
	}
	defer clear(data)
	layer, err := tlparse.Layer(data)
	if err != nil {
		return 0, ErrStore
	}
	return layer, nil
}

func (x *Store) readCached(revision string, source Source) ([]byte, error) {
	data, err := readFile(x.cachePath(revision, source.Name), maxSourceSize)
	if err != nil || !matches(data, source.SHA256) {
		clear(data)
		return nil, ErrStore
	}
	return data, nil
}

func (x *Store) writeCached(revision, name string, data []byte) error {
	if !validRevision(revision) || !validName(name) {
		return ErrStore
	}
	return atomicWrite(x.cachePath(revision, name), data, 0o644)
}

func (x *Store) cachePath(revision, name string) string {
	return filepath.Join(x.cacheDir, revision, name+".tl")
}

func (x *Store) fetch(ctx context.Context, location string) ([]byte, error) {
	if !validURL(location, x.allowInsecure) {
		return nil, ErrStore
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, location, nil)
	if err != nil {
		return nil, err
	}
	response, err := x.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.Request == nil || response.Request.URL == nil || !validURL(response.Request.URL.String(), x.allowInsecure) {
		return nil, ErrStore
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("gtg: schema fetch status %d", response.StatusCode)
	}
	data, err := readLimited(response.Body, maxSourceSize)
	if err != nil || len(data) == 0 {
		clear(data)
		if err != nil {
			return nil, err
		}
		return nil, ErrStore
	}
	return data, nil
}

func readFile(path string, limit int64) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return readLimited(file, limit)
}

func readLimited(source io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(source, limit+1))
	if err != nil {
		clear(data)
		return nil, err
	}
	if int64(len(data)) > limit {
		clear(data)
		return nil, ErrStore
	}
	return data, nil
}

func validLock(lock Lock, allowInsecure bool) bool {
	if !validRevision(lock.SchemaRevision) || lock.Layer <= 0 || len(lock.Schemas) == 0 {
		return false
	}
	seen := make(map[string]struct{}, len(lock.Schemas))
	for _, source := range lock.Schemas {
		if !validName(source.Name) || !validURL(source.Source, allowInsecure) || !validDigest(source.SHA256) {
			return false
		}
		if _, exists := seen[source.Name]; exists {
			return false
		}
		seen[source.Name] = struct{}{}
	}
	return true
}

func validRevision(value string) bool {
	return len(value) == 40 && isHex(value)
}

func validDigest(value string) bool {
	return len(value) == 64 && isHex(value)
}

func validName(value string) bool {
	if value == "" || len(value) > 128 {
		return false
	}
	for _, value := range value {
		if value >= 'a' && value <= 'z' || value >= 'A' && value <= 'Z' || value >= '0' && value <= '9' || value == '_' || value == '-' {
			continue
		}
		return false
	}
	return true
}

func validURL(value string, allowInsecure bool) bool {
	parsed, err := url.Parse(value)
	if err != nil || parsed.Host == "" {
		return false
	}
	return parsed.Scheme == "https" || allowInsecure && parsed.Scheme == "http"
}

func matches(data []byte, digest string) bool {
	value := sha256.Sum256(data)
	return hex.EncodeToString(value[:]) == digest
}

func equalSourceLock(a, b Lock) bool {
	return a.SchemaRevision == b.SchemaRevision && a.Layer == b.Layer && slices.Equal(a.Schemas, b.Schemas)
}

func cloneLock(value Lock) Lock {
	out := value
	out.Schemas = append([]Source(nil), value.Schemas...)
	return out
}

func atomicWrite(path string, data []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".gtg-schema-")
	if err != nil {
		return err
	}
	name := file.Name()
	defer os.Remove(name)
	if err := file.Chmod(mode); err != nil {
		file.Close()
		return err
	}
	if _, err := file.Write(data); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}

func wait(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func clear(data []byte) {
	for index := range data {
		data[index] = 0
	}
}

func clearAll(items [][]byte) {
	for _, item := range items {
		clear(item)
	}
}

func isHex(value string) bool {
	for _, value := range value {
		if value >= '0' && value <= '9' || value >= 'a' && value <= 'f' || value >= 'A' && value <= 'F' {
			continue
		}
		return false
	}
	return true
}

package schema

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestStoreLoadUsesVerifiedCacheAndFallback(t *testing.T) {
	var requests atomic.Int32
	source := []byte("node#01020304 value:int = Node;\n")
	digest := digest(source)
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requests.Add(1)
		if request.URL.Path != "/schema.tl" {
			http.NotFound(writer, request)
			return
		}
		_, _ = writer.Write(source)
	}))
	defer server.Close()
	directory := t.TempDir()
	lockPath := filepath.Join(directory, "telegram.lock.json")
	writeLock(t, lockPath, Lock{SchemaRevision: revision('a'), Layer: 1, Schemas: []Source{{Name: "telegram", Source: server.URL + "/schema.tl", SHA256: digest}}})
	store, err := New(Options{LockPath: lockPath, CacheDir: filepath.Join(directory, "cache"), AllowInsecure: true})
	if err != nil {
		t.Fatal(err)
	}
	first, err := store.Load(context.Background())
	if err != nil || len(first.Schema.Declarations()) != 1 || requests.Load() != 1 {
		t.Fatal(err)
	}
	second, err := store.Load(context.Background())
	if err != nil || len(second.Schema.Declarations()) != 1 || requests.Load() != 1 {
		t.Fatal(err)
	}
	if err := os.WriteFile(store.cachePath(revision('a'), "telegram"), []byte("modified"), 0o644); err != nil {
		t.Fatal(err)
	}
	third, err := store.Load(context.Background())
	if err != nil || len(third.Schema.Declarations()) != 1 || requests.Load() != 2 {
		t.Fatal(err)
	}
}

func TestStoreRejectsInsecureRedirect(t *testing.T) {
	source := []byte("node#01020304 value:int = Node;\n")
	insecure := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		_, _ = writer.Write(source)
	}))
	defer insecure.Close()
	secure := httptest.NewTLSServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		http.Redirect(writer, request, insecure.URL+"/schema.tl", http.StatusFound)
	}))
	defer secure.Close()
	directory := t.TempDir()
	lockPath := filepath.Join(directory, "telegram.lock.json")
	writeLock(t, lockPath, Lock{SchemaRevision: revision('a'), Layer: 1, Schemas: []Source{{Name: "telegram", Source: secure.URL + "/schema.tl", SHA256: digest(source)}}})
	store, err := New(Options{LockPath: lockPath, CacheDir: filepath.Join(directory, "cache"), Client: secure.Client()})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Load(context.Background()); err != ErrStore {
		t.Fatalf("error = %v", err)
	}
}

func TestStoreRejectsInvalidDataWithoutReplacingCache(t *testing.T) {
	source := []byte("node#01020304 value:int = Node;\n")
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		_, _ = writer.Write([]byte("modified"))
	}))
	defer server.Close()
	directory := t.TempDir()
	lockPath := filepath.Join(directory, "telegram.lock.json")
	lock := Lock{SchemaRevision: revision('b'), Layer: 1, Schemas: []Source{{Name: "telegram", Source: server.URL + "/schema.tl", SHA256: digest(source)}}}
	writeLock(t, lockPath, lock)
	store, err := New(Options{LockPath: lockPath, CacheDir: filepath.Join(directory, "cache"), AllowInsecure: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Load(context.Background()); err != ErrStore {
		t.Fatalf("error = %v", err)
	}
	if _, err := os.Stat(store.cachePath(revision('b'), "telegram")); !os.IsNotExist(err) {
		t.Fatalf("cache stat error = %v", err)
	}
}

func TestStoreRefreshIsPinnedAndAtomic(t *testing.T) {
	oldSource := []byte("old#01020304 value:int = Old;\n")
	newSource := []byte("new#05060708 value:long = New;\n")
	oldRevision := revision('c')
	newRevision := revision('d')
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/commit":
			_, _ = writer.Write([]byte(`{"sha":"` + newRevision + `"}`))
		case "/" + newRevision + "/td/telegram/Version.h":
			_, _ = writer.Write([]byte("constexpr int32 MTPROTO_LAYER = 234;\n"))
		case "/" + newRevision + "/td/generate/scheme/telegram.tl":
			_, _ = writer.Write(newSource)
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()
	directory := t.TempDir()
	lockPath := filepath.Join(directory, "telegram.lock.json")
	writeLock(t, lockPath, Lock{SchemaRevision: oldRevision, Layer: 1, Schemas: []Source{{Name: "telegram", Source: server.URL + "/old", SHA256: digest(oldSource)}}})
	store, err := New(Options{LockPath: lockPath, CacheDir: filepath.Join(directory, "cache"), CommitURL: server.URL + "/commit", SourceBase: server.URL, AllowInsecure: true})
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := store.Refresh(context.Background(), "latest")
	if err != nil || snapshot.Lock.SchemaRevision != newRevision || snapshot.Lock.Layer != 234 || len(snapshot.Schema.Declarations()) != 1 {
		t.Fatal(err)
	}
	updated, err := readLock(lockPath, true)
	if err != nil || updated.SchemaRevision != newRevision || updated.Schemas[0].SHA256 != digest(newSource) {
		t.Fatal(err)
	}
	if _, err := os.Stat(store.cachePath(newRevision, "telegram")); err != nil {
		t.Fatal(err)
	}
}

func TestStoreRefreshDoesNotChangeLockOnFailure(t *testing.T) {
	oldSource := []byte("old#01020304 value:int = Old;\n")
	oldRevision := revision('e')
	newRevision := revision('f')
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/" + newRevision + "/td/telegram/Version.h":
			_, _ = writer.Write([]byte("#define MTPROTO_LAYER 234\n"))
		case "/" + newRevision + "/td/generate/scheme/telegram.tl":
			_, _ = writer.Write([]byte("not a schema"))
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()
	directory := t.TempDir()
	lockPath := filepath.Join(directory, "telegram.lock.json")
	initial := Lock{SchemaRevision: oldRevision, Layer: 1, Schemas: []Source{{Name: "telegram", Source: server.URL + "/old", SHA256: digest(oldSource)}}}
	writeLock(t, lockPath, initial)
	store, err := New(Options{LockPath: lockPath, CacheDir: filepath.Join(directory, "cache"), SourceBase: server.URL, AllowInsecure: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Refresh(context.Background(), newRevision); err == nil {
		t.Fatal("accepted invalid schema")
	}
	actual, err := readLock(lockPath, true)
	if err != nil || actual.SchemaRevision != oldRevision || actual.Schemas[0].SHA256 != initial.Schemas[0].SHA256 {
		t.Fatal(err)
	}
}

func TestStoreWatchStopsWithContext(t *testing.T) {
	directory := t.TempDir()
	lockPath := filepath.Join(directory, "telegram.lock.json")
	writeLock(t, lockPath, Lock{SchemaRevision: revision('a'), Layer: 1, Schemas: []Source{{Name: "telegram", Source: "https://example.invalid/schema.tl", SHA256: digest([]byte("x"))}}})
	store, err := New(Options{LockPath: lockPath, CacheDir: filepath.Join(directory, "cache")})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- store.Watch(ctx, time.Millisecond, nil) }()
	cancel()
	select {
	case err := <-done:
		if err != context.Canceled {
			t.Fatalf("error = %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("watch did not stop")
	}
}

func TestReadLimited(t *testing.T) {
	data, err := readLimited(bytes.NewBufferString("abc"), 3)
	if err != nil || string(data) != "abc" {
		t.Fatalf("data = %q, error = %v", data, err)
	}
	if _, err := readLimited(bytes.NewBufferString("abcd"), 3); err != ErrStore {
		t.Fatalf("error = %v", err)
	}
}

func TestStoreRejectsInsecureRemoteByDefault(t *testing.T) {
	if _, err := New(Options{LockPath: "lock.json", CacheDir: "cache", SourceBase: "http://example.invalid"}); err != ErrStore {
		t.Fatalf("error = %v", err)
	}
}

func TestReadLockRejectsUnsafeValues(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lock.json")
	if err := os.WriteFile(path, []byte(`{"schema_revision":"bad","layer":0,"schemas":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadLock(path); err != ErrStore {
		t.Fatalf("error = %v", err)
	}
}

func writeLock(t *testing.T, path string, lock Lock) {
	t.Helper()
	data, err := json.Marshal(lock)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func digest(data []byte) string {
	value := sha256.Sum256(data)
	return hex.EncodeToString(value[:])
}

func revision(character byte) string {
	return string(bytesOf(character, 40))
}

func bytesOf(character byte, count int) []byte {
	value := make([]byte, count)
	for index := range value {
		value[index] = character
	}
	return value
}

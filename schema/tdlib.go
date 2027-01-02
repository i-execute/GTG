package schema

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/i-execute/GTG/internal/tlparse"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
)

const tdlibSource = "tdlib/td"

// ErrStaleCache marks an already committed verified revision newer than the
// candidate, or conflicting content purporting to be the same immutable commit.
var ErrStaleCache = errors.New("gtg: schema cache revision conflict")

func sameSourceRevision(a, b DesktopMeta) bool {
	if a.Layer != b.Layer {
		return false
	}
	for _, name := range []string{"Version.h", "telegram_api.tl", "mtproto.tl"} {
		if a.Files[name].SHA256 != b.Files[name].SHA256 {
			return false
		}
	}
	return true
}

func supersededRevision(old, candidate DesktopMeta, allowLower bool) bool {
	if old.Source != tdlibSource || candidate.Source != tdlibSource {
		return false
	}
	if old.Commit == candidate.Commit {
		return !sameSourceRevision(old, candidate)
	}
	return candidate.Layer < old.Layer && !allowLower ||
		candidate.Layer == old.Layer && !candidate.FetchedAt.After(old.FetchedAt)
}

func revisionConflict(old, candidate DesktopMeta) error {
	return fmt.Errorf("%w: %s/%d supersedes or conflicts with candidate %s/%d", ErrStaleCache, old.Commit, old.Layer, candidate.Commit, candidate.Layer)
}

type TDLibOptions struct {
	Dir      string
	Revision string
	Client   *http.Client
	MaxBytes int64
}

// NewTDLib tracks the official server-side TL schema, not TDLib's local JSON API.
// Revision may be empty, "latest", or an exact 40-character commit.
func NewTDLib(o TDLibOptions) (*DesktopStore, error) {
	rev := o.Revision
	if rev == "" {
		rev = "latest"
	}
	if rev != "latest" && !validRevision(rev) {
		return nil, fmt.Errorf("%w: invalid TDLib revision", ErrDesktop)
	}
	s, err := NewDesktop(DesktopOptions{Dir: o.Dir, Client: o.Client, MaxBytes: o.MaxBytes})
	if err == nil {
		s.tdlibRevision = strings.ToLower(rev)
	}
	return s, err
}

type TDLibSourceLock struct {
	Source string                     `json:"source"`
	Commit string                     `json:"commit"`
	Layer  int                        `json:"layer"`
	Files  map[string]DesktopFileMeta `json:"files"`
}

func tdlibURL(commit, name string) string {
	path := "td/generate/scheme/" + name
	if name == "Version.h" {
		path = "td/telegram/Version.h"
	}
	return DefaultSourceBase + "/" + commit + "/" + path
}

func tdlibPrefix(layer int) []byte { return []byte("// LAYER " + strconv.Itoa(layer) + "\n") }

func tdlibInfo(url string, data []byte) DesktopFileMeta {
	sum := sha256.Sum256(data)
	return DesktopFileMeta{URL: url, SHA256: hex.EncodeToString(sum[:]), Size: int64(len(data))}
}

// TDLibLock records reproducible source identities, excluding cache-local time and ETags.
// The cached api.tl has one local layer marker; telegram_api.tl in this lock is raw upstream.
func (m DesktopMeta) TDLibLock() (TDLibSourceLock, error) {
	if m.Source != tdlibSource || !validRevision(m.Commit) || m.Commit != strings.ToLower(m.Commit) || m.Layer < 1 || m.Layer > math.MaxInt32 || len(m.Files) != 4 {
		return TDLibSourceLock{}, fmt.Errorf("%w: invalid TDLib source manifest", ErrDesktop)
	}
	out := TDLibSourceLock{Source: tdlibSource, Commit: m.Commit, Layer: m.Layer, Files: make(map[string]DesktopFileMeta, 3)}
	for _, name := range []string{"telegram_api.tl", "mtproto_api.tl", "Version.h"} {
		key := name
		if name == "mtproto_api.tl" {
			key = "mtproto.tl"
		}
		f := m.Files[key]
		if f.URL != tdlibURL(m.Commit, name) || f.Size <= 0 || !validDigest(f.SHA256) {
			return TDLibSourceLock{}, fmt.Errorf("%w: incomplete source identity for %s", ErrDesktop, name)
		}
		f.ETag = ""
		out.Files[name] = f
	}
	raw := m.Files["telegram_api.tl"]
	cache := m.Files["api.tl"]
	if raw.Size > math.MaxInt64-int64(len(tdlibPrefix(m.Layer))) || cache.URL != raw.URL || cache.Size != raw.Size+int64(len(tdlibPrefix(m.Layer))) || !validDigest(cache.SHA256) {
		return TDLibSourceLock{}, fmt.Errorf("%w: invalid TDLib cache identity", ErrDesktop)
	}
	return out, nil
}

func verifyTDLibBody(bundle DesktopBundle) error {
	if bundle.Meta.Source != tdlibSource {
		return nil
	}
	if err := verifyTDLibOriginalAPI(bundle); err != nil {
		return err
	}
	if !matches(bundle.API, bundle.Meta.Files["api.tl"].SHA256) {
		return fmt.Errorf("%w: normalized API digest mismatch", ErrDesktop)
	}
	if m := bundle.Meta.Files["mtproto.tl"]; int64(len(bundle.MTProto)) != m.Size || !matches(bundle.MTProto, m.SHA256) {
		return fmt.Errorf("%w: upstream MTProto digest mismatch", ErrDesktop)
	}
	return nil
}

// The cache paths have already checked both on-disk files against their
// metadata. The raw upstream API is the distinct third digest to verify.
func verifyTDLibOriginalAPI(bundle DesktopBundle) error {
	if bundle.Meta.Source != tdlibSource {
		return nil
	}
	lock, err := bundle.Meta.TDLibLock()
	if err != nil {
		return err
	}
	raw, ok := bytes.CutPrefix(bundle.API, tdlibPrefix(lock.Layer))
	expected := lock.Files["telegram_api.tl"]
	if !ok || int64(len(raw)) != expected.Size || !matches(raw, expected.SHA256) {
		return fmt.Errorf("%w: upstream API digest mismatch", ErrDesktop)
	}
	return nil
}

func (x *DesktopStore) tdlibRead(ctx context.Context, url string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	client := http.Client{Transport: x.client.Transport, Timeout: x.client.Timeout, Jar: x.client.Jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %s returned HTTP %d", ErrDesktop, url, resp.StatusCode)
	}
	if resp.Request == nil || resp.Request.URL == nil || resp.Request.URL.String() != url {
		return nil, fmt.Errorf("%w: unexpected source identity for %s", ErrDesktop, url)
	}
	data, err := readLimited(resp.Body, limit)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("%w: empty TDLib source file", ErrDesktop)
	}
	return data, ctx.Err()
}

func (x *DesktopStore) fetchTDLib(ctx context.Context, persist bool) (DesktopBundle, error) {
	observed := x.now().UTC()
	rev := x.tdlibRevision
	if rev == "latest" {
		data, e := x.tdlibRead(ctx, DefaultCommitURL, maxLockSize)
		if e != nil {
			return DesktopBundle{}, e
		}
		var v struct {
			SHA string `json:"sha"`
		}
		if json.Unmarshal(data, &v) != nil || !validRevision(v.SHA) {
			return DesktopBundle{}, fmt.Errorf("%w: TDLib HEAD returned no full commit", ErrDesktop)
		}
		rev = strings.ToLower(v.SHA)
	}
	if b, e := x.LoadContext(ctx); e == nil && b.Meta.Source == tdlibSource && b.Meta.Commit == rev {
		if x.tdlibRevision == "latest" && observed.After(b.Meta.FetchedAt) {
			b.Meta.FetchedAt = observed
			if persist {
				if e := x.restore(ctx, b, true, false); e != nil {
					return DesktopBundle{}, e
				}
			}
		}
		return b, ctx.Err()
	}
	if e := ctx.Err(); e != nil {
		return DesktopBundle{}, e
	}
	header, e := x.tdlibRead(ctx, tdlibURL(rev, "Version.h"), maxLockSize)
	if e != nil {
		return DesktopBundle{}, e
	}
	layer, e := tlparse.Layer(header)
	if e != nil || layer > math.MaxInt32 {
		return DesktopBundle{}, fmt.Errorf("%w: invalid TDLib Version.h layer", ErrDesktop)
	}
	prefix := tdlibPrefix(layer)
	if int64(len(prefix)) >= x.maxBytes {
		return DesktopBundle{}, fmt.Errorf("%w: size limit too small", ErrDesktop)
	}
	api, e := x.tdlibRead(ctx, tdlibURL(rev, "telegram_api.tl"), x.maxBytes-int64(len(prefix)))
	if e != nil {
		return DesktopBundle{}, e
	}
	if embedded, err := layerFromTL(api); err != nil && !errors.Is(err, errNoLayerMarker) || err == nil && embedded != layer {
		return DesktopBundle{}, fmt.Errorf("%w: upstream layer disagrees with Version.h", ErrDesktop)
	}
	mt, e := x.tdlibRead(ctx, tdlibURL(rev, "mtproto_api.tl"), x.maxBytes)
	if e != nil {
		return DesktopBundle{}, e
	}
	normalized := append(prefix, api...)
	m := DesktopMeta{Layer: layer, Commit: rev, Source: tdlibSource, FetchedAt: observed, Files: map[string]DesktopFileMeta{
		"api.tl":          tdlibInfo(tdlibURL(rev, "telegram_api.tl"), normalized),
		"telegram_api.tl": tdlibInfo(tdlibURL(rev, "telegram_api.tl"), api),
		"mtproto.tl":      tdlibInfo(tdlibURL(rev, "mtproto_api.tl"), mt),
		"Version.h":       tdlibInfo(tdlibURL(rev, "Version.h"), header),
	}}
	b := DesktopBundle{API: normalized, MTProto: mt, Meta: m}
	if e := ctx.Err(); e != nil {
		return DesktopBundle{}, e
	}
	if persist {
		parsed, e := BuildSchema(b.API, b.MTProto)
		if e != nil {
			return DesktopBundle{}, e
		}
		merged, e := assembleTrackedSchema(parsed, b)
		if e != nil {
			return DesktopBundle{}, e
		}
		if _, e = compileTrackedSchema(merged, tdlibSource); e != nil {
			return DesktopBundle{}, e
		}
		if e := x.restore(ctx, b, true, false); e != nil {
			return DesktopBundle{}, e
		}
	}
	return b, nil
}

func assembleTrackedSchema(parsed *tl.Schema, bundle DesktopBundle) (*tl.Schema, error) {
	if bundle.Meta.Source != tdlibSource {
		return Merge(parsed, Builtin())
	}
	if e := verifyTDLibBody(bundle); e != nil {
		return nil, e
	}
	raw := parsed.Declarations()
	if err := checkTDLibResults(raw); err != nil {
		return nil, err
	}
	decls, err := tlparse.MergeWire(raw, BuiltinWire(), string(bundle.MTProto))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrValidate, err)
	}
	return tl.Build(decls)
}

// Compile can intentionally omit bare-wire declarations that have no single
// target. Only msg_container, consumed by the core envelope reader, may be
// omitted by a tracked TDLib runtime; other missing plans reject the revision.
func compileTrackedSchema(s *tl.Schema, source string) (*tlpack.Registry, error) {
	return verifyTrackedRegistry(s, nil, source)
}
func verifyTrackedRegistry(s *tl.Schema, supplied *tlpack.Registry, source string) (*tlpack.Registry, error) {
	reg, e := tlpack.RegistryForSchema(s, supplied)
	if e != nil {
		return nil, e
	}
	if source == tdlibSource && reg.Len() != s.Len() {
		for _, name := range s.Names() {
			if _, ok := reg.PlanByName(name); ok {
				continue
			}
			d, _ := s.Declaration(name)
			if name != "msg_container" || d.Constructor != 0x73f1f8dc {
				return nil, fmt.Errorf("%w: no compiled wire plan for %s#%08x", ErrValidate, name, d.Constructor)
			}
		}
	}
	return reg, nil
}

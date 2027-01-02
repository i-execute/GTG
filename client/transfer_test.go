package client

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.uber.org/goleak"

	"github.com/i-execute/GTG/core"
	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/views"
)

func TestTurboUploadAndDownloadParallelLanes(t *testing.T) {
	defer goleak.VerifyNone(t)

	// Generate deterministic 64 KiB payload split into 16 parts of 4 KiB across 4 lanes.
	payload := make([]byte, 64*1024)
	if _, err := rand.Read(payload); err != nil {
		t.Fatal(err)
	}
	wantSHA := sha256.Sum256(payload)

	var mu sync.Mutex
	storedParts := map[int32][]byte{}
	var uploadCalls atomic.Int32
	var downloadCalls atomic.Int32

	server, primary := startFakeManaged(t, func(req tl.Dynamic) ([]byte, error) {
		switch req.Name {
		case "upload.saveFilePart":
			uploadCalls.Add(1)
			part, _ := req.Fields["file_part"].(int32)
			data, _ := req.Fields["bytes"].([]byte)
			mu.Lock()
			storedParts[part] = append([]byte(nil), data...)
			mu.Unlock()
			return schema.Builtin().Encode(tl.Dynamic{Name: "boolTrue", Fields: map[string]any{}})
		case "upload.getFile":
			downloadCalls.Add(1)
			offset, _ := req.Fields["offset"].(int64)
			limit, _ := req.Fields["limit"].(int32)
			var chunk []byte
			if int(offset) < len(payload) {
				end := int(offset) + int(limit)
				if end > len(payload) {
					end = len(payload)
				}
				chunk = payload[offset:end]
			}
			return schema.Builtin().Encode(tl.Dynamic{
				Name: "upload.file",
				Fields: map[string]any{
					"type":  tl.Dynamic{Name: "storage.filePartial", Fields: map[string]any{}},
					"mtime": int32(1700000000),
					"bytes": chunk,
				},
			})
		default:
			return bootstrap.FakeDefaultResult(req.Name)
		}
	}, nil)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Parallel upload across 4 lanes.
	upRes, err := TurboUpload(ctx, primary, "test.bin", bytes.NewReader(payload), int64(len(payload)), TransferOptions{
		Lanes:    4,
		PartSize: 4096,
	})
	if err != nil {
		t.Fatalf("TurboUpload: %v", err)
	}
	if upRes.Parts != 16 || upRes.Size != int64(len(payload)) || upRes.SHA256 != wantSHA {
		t.Fatalf("unexpected upload result: %+v", upRes)
	}
	if upRes.InputFile == nil || upRes.InputFile.Plan().Name != "inputFile" {
		t.Fatalf("unexpected InputFile: %v", upRes.InputFile)
	}
	if uploadCalls.Load() != 16 {
		t.Fatalf("uploadCalls = %d, want 16", uploadCalls.Load())
	}
	// Verify every part landed accurately on server.
	mu.Lock()
	var reassembled []byte
	for i := int32(0); i < 16; i++ {
		reassembled = append(reassembled, storedParts[i]...)
	}
	mu.Unlock()
	if !bytes.Equal(reassembled, payload) {
		t.Fatal("uploaded parts do not match original payload")
	}

	// Parallel download across 4 lanes.
	loc, err := views.InputDocumentFileLocation(primary.ActiveRegistry(), 1, 2, []byte{9, 8, 7}, "")
	if err != nil {
		t.Fatal(err)
	}
	gotBytes, dlRes, err := TurboDownloadBytes(ctx, primary, loc, int64(len(payload)), TransferOptions{
		Lanes:    4,
		PartSize: 4096,
	})
	if err != nil {
		t.Fatalf("TurboDownloadBytes: %v", err)
	}
	if dlRes.Size != int64(len(payload)) || dlRes.SHA256 != wantSHA || !bytes.Equal(gotBytes, payload) {
		t.Fatalf("download mismatch: size=%d shaMatch=%v", dlRes.Size, dlRes.SHA256 == wantSHA)
	}
	if downloadCalls.Load() != 16 {
		t.Fatalf("downloadCalls = %d, want 16", downloadCalls.Load())
	}

	_ = primary.Close()
	_ = server.Close()
}

func TestTurboDownloadFileMigrateExportImportAuth(t *testing.T) {
	defer goleak.VerifyNone(t)

	payload := make([]byte, 24*1024+123) // unaligned tail
	if _, err := rand.Read(payload); err != nil {
		t.Fatal(err)
	}
	wantSHA := sha256.Sum256(payload)

	key := make([]byte, 256)
	for i := range key {
		key[i] = byte(i + 3)
	}
	var salt [8]byte
	salt[0] = 9

	var exported atomic.Int32
	var imported atomic.Int32

	// DC 2 (primary): responds FILE_MIGRATE_4 to upload.getFile, serves auth.exportAuthorization.
	primarySrv, err := bootstrap.StartFake(bootstrap.FakeConfig{
		AuthKey: key,
		Salt:    salt,
		Handler: func(req tl.Dynamic) ([]byte, error) {
			switch req.Name {
			case "upload.getFile":
				return schema.Builtin().Encode(tl.Dynamic{
					Name: "rpc_error",
					Fields: map[string]any{
						"error_code":    int32(303),
						"error_message": "FILE_MIGRATE_4",
					},
				})
			case "auth.exportAuthorization":
				exported.Add(1)
				return schema.Builtin().Encode(tl.Dynamic{
					Name: "auth.exportedAuthorization",
					Fields: map[string]any{
						"id":    int64(777),
						"bytes": []byte("dc4-transfer-token"),
					},
				})
			default:
				return bootstrap.FakeDefaultResult(req.Name)
			}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer primarySrv.Close()

	fileKey := bytes.Repeat([]byte{0x71}, 256)
	// DC 4 (file DC): requires one auth.importAuthorization, then serves chunks.
	fileSrv, err := bootstrap.StartFake(bootstrap.FakeConfig{
		AuthKey: fileKey,
		Salt:    salt,
		Handler: func(req tl.Dynamic) ([]byte, error) {
			switch req.Name {
			case "auth.importAuthorization":
				if imported.Add(1) != 1 {
					t.Error("repeated authorization import")
				}
				user, _ := bootstrap.FakeDynamic("user", map[string]any{"id": int64(777)})
				authz, _ := bootstrap.FakeDynamic("auth.authorization", map[string]any{"user": user})
				return schema.Builtin().Encode(authz)
			case "upload.getFile":
				offset, _ := req.Fields["offset"].(int64)
				limit, _ := req.Fields["limit"].(int32)
				var chunk []byte
				if int(offset) < len(payload) {
					end := int(offset) + int(limit)
					if end > len(payload) {
						end = len(payload)
					}
					chunk = payload[offset:end]
				}
				return schema.Builtin().Encode(tl.Dynamic{
					Name: "upload.file",
					Fields: map[string]any{
						"type":  tl.Dynamic{Name: "storage.filePartial", Fields: map[string]any{}},
						"mtime": int32(1700000000),
						"bytes": chunk,
					},
				})
			default:
				return bootstrap.FakeDefaultResult(req.Name)
			}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer fileSrv.Close()

	primary, err := DialManaged(Config{
		Endpoint:      primarySrv.Addr(),
		Transport:     Intermediate,
		AuthKey:       key,
		ServerSalt:    salt,
		APIID:         7,
		APIHash:       []byte("api-hash"),
		DeviceModel:   "test",
		SystemVersion: "test",
		AppVersion:    "test",
		Language:      "en",
		DC:            2,
	},
		func(context.Context, Config, int) (Config, error) {
			return Config{}, errors.New("FILE_MIGRATE should not replace the primary connection")
		}, RetryPolicy{MaxAttempts: 2, Backoff: 10 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	defer primary.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	loc, err := views.InputDocumentFileLocation(primary.ActiveRegistry(), 11, 22, []byte{1, 2, 3}, "")
	if err != nil {
		t.Fatal(err)
	}

	got, res, err := TurboDownloadBytes(ctx, primary, loc, 0, TransferOptions{
		Lanes:    3,
		PartSize: 4096,
		DCResolver: func(ctx context.Context, cfg Config, dc int) (Config, error) {
			if dc != 4 {
				t.Fatalf("resolved unexpected dc %d", dc)
			}
			cfg.Endpoint = fileSrv.Addr()
			cfg.AuthKey = fileKey
			cfg.DC = dc
			return cfg, nil
		},
	})
	if err != nil {
		t.Fatalf("TurboDownloadBytes across DC: %v", err)
	}
	if res.DC != 4 || res.Size != int64(len(payload)) || res.SHA256 != wantSHA || !bytes.Equal(got, payload) {
		t.Fatalf("cross-DC download mismatch: dc=%d size=%d want=%d shaMatch=%v", res.DC, res.Size, len(payload), res.SHA256 == wantSHA)
	}
	if primary.Config().DC != 2 {
		t.Fatalf("file relocation changed primary DC to %d", primary.Config().DC)
	}
	if exported.Load() != 1 {
		t.Fatalf("exported = %d, want 1", exported.Load())
	}
	if imported.Load() != 1 {
		t.Fatalf("imported = %d, want 1 (one per target authorization key)", imported.Load())
	}
	_ = primary.Close()
	_ = fileSrv.Close()
	_ = primarySrv.Close()
}

func TestTurboUploadPartValidationStreamingAndMultiplexed(t *testing.T) {
	defer goleak.VerifyNone(t)

	var parts sync.Map
	server, managed := startFakeManaged(t, func(req tl.Dynamic) ([]byte, error) {
		if req.Name == "upload.saveFilePart" {
			part, _ := req.Fields["file_part"].(int32)
			data, _ := req.Fields["bytes"].([]byte)
			parts.Store(part, append([]byte(nil), data...))
			return schema.Builtin().Encode(tl.Dynamic{Name: "boolTrue", Fields: map[string]any{}})
		}
		return bootstrap.FakeDefaultResult(req.Name)
	}, nil)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Invalid part size (12 KiB does not divide 512 KiB) must be rejected.
	if _, err := TurboUpload(ctx, managed, "bad.bin", bytes.NewReader([]byte{1, 2, 3}), 3, TransferOptions{PartSize: 12 * 1024}); !errors.Is(err, ErrTransfer) {
		t.Fatalf("invalid upload part size accepted: %v", err)
	}
	// Unknown-size upload (> 10 MiB) must stream and fail at ceiling without unbounded io.ReadAll.
	oversized := io.LimitReader(zeroReader{}, bigFileThreshold+64*1024)
	if _, err := TurboUpload(ctx, managed, "too_big.bin", oversized, -1, TransferOptions{ConnectionsPerDC: 1, PartSize: 512 * 1024}); !errors.Is(err, ErrTransfer) {
		t.Fatalf("unknown-size >10MiB upload was not rejected: %v", err)
	}
	// Unknown-size small upload streams cleanly with multiplexed InFlightPerConnection=4.
	payload := make([]byte, 32*1024)
	_, _ = rand.Read(payload)
	wantSHA := sha256.Sum256(payload)
	up, err := TurboUpload(ctx, managed, "stream.bin", bytes.NewReader(payload), -1, TransferOptions{
		ConnectionsPerDC:      2,
		InFlightPerConnection: 4,
		PartSize:              4096,
		MaxBufferedBytes:      16 * 1024,
	})
	if err != nil {
		t.Fatalf("streaming multiplexed upload: %v", err)
	}
	if up.Big || up.Parts != 8 || up.Size != int64(len(payload)) || up.SHA256 != wantSHA {
		t.Fatalf("upload mismatch: %+v", up)
	}
	_ = managed.Close()
	_ = server.Close()
}

type zeroReader struct{}

func (zeroReader) Read(p []byte) (int, error) {
	clear(p)
	return len(p), nil
}

func TestTurboDownloadCDNVerifiedReuploadAndTamperRejection(t *testing.T) {
	defer goleak.VerifyNone(t)

	payload := make([]byte, 24*1024) // 6 chunks of 4 KiB
	_, _ = rand.Read(payload)
	wantSHA := sha256.Sum256(payload)

	encKey := make([]byte, 32)
	encIV := make([]byte, 16)
	_, _ = rand.Read(encKey)
	_, _ = rand.Read(encIV)
	fileToken := []byte("cdn-file-token-1")
	reqToken := []byte("reupload-req-1")

	ciphertext := make([]byte, len(payload))
	if err := core.CTRCDN(ciphertext, encKey, encIV, payload, 0); err != nil {
		t.Fatal(err)
	}

	makeHashObj := func(off, lim int) tl.Dynamic {
		sum := sha256.Sum256(payload[off : off+lim])
		return tl.Dynamic{
			Name: "fileHash",
			Fields: map[string]any{
				"offset": int64(off),
				"limit":  int32(lim),
				"hash":   append([]byte(nil), sum[:]...),
			},
		}
	}

	key := make([]byte, 256)
	for i := range key {
		key[i] = byte(i + 51)
	}
	var salt [8]byte
	salt[0] = 9

	var hashSpan atomic.Int32
	hashSpan.Store(4096)
	hashObjects := func(start, count int) []tl.Dynamic {
		span := int(hashSpan.Load())
		var items []tl.Dynamic
		for off := start; off < len(payload) && len(items) < count; off += span {
			items = append(items, makeHashObj(off, min(span, len(payload)-off)))
		}
		return items
	}

	var reuploads atomic.Int32
	var hashFetches atomic.Int32
	var tamperCDN atomic.Bool
	var forceReuploadOnce atomic.Bool
	forceReuploadOnce.Store(true)

	// Primary DC: returns upload.fileCdnRedirect (with only first 2 hashes) and
	// handles upload.reuploadCdnFile + upload.getCdnFileHashes.
	primarySrv, err := bootstrap.StartFake(bootstrap.FakeConfig{
		AuthKey: key,
		Salt:    salt,
		Handler: func(req tl.Dynamic) ([]byte, error) {
			switch req.Name {
			case "auth.importAuthorization":
				user, _ := bootstrap.FakeDynamic("user", map[string]any{"id": int64(777)})
				auth, _ := bootstrap.FakeDynamic("auth.authorization", map[string]any{"user": user})
				return schema.Builtin().Encode(auth)
			case "upload.getFile":
				hashes := hashObjects(0, 2)
				return schema.Builtin().Encode(tl.Dynamic{
					Name: "upload.fileCdnRedirect",
					Fields: map[string]any{
						"dc_id":          int32(203),
						"file_token":     fileToken,
						"encryption_key": encKey,
						"encryption_iv":  encIV,
						"file_hashes":    []any{hashes[0], hashes[1]},
					},
				})
			case "upload.reuploadCdnFile":
				reuploads.Add(1)
				return encodeVectorOf(t, []tl.Dynamic{makeHashObj(8192, 4096), makeHashObj(12288, 4096)})
			case "upload.getCdnFileHashes":
				hashFetches.Add(1)
				off, _ := req.Fields["offset"].(int64)
				return encodeVectorOf(t, hashObjects(int(off), 100))

			default:
				return bootstrap.FakeDefaultResult(req.Name)
			}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer primarySrv.Close()

	// CDN DC: anonymous connection, serves encrypted chunks via upload.getCdnFile.
	cdnKey := make([]byte, 256)
	for i := range cdnKey {
		cdnKey[i] = byte(255 - i)
	}
	cdnSrv, err := bootstrap.StartFake(bootstrap.FakeConfig{
		AuthKey: cdnKey,
		Salt:    salt,
		Handler: func(req tl.Dynamic) ([]byte, error) {
			if req.Name == "upload.getCdnFile" {
				offset, _ := req.Fields["offset"].(int64)
				limit, _ := req.Fields["limit"].(int32)
				if offset == 8192 && forceReuploadOnce.Swap(false) {
					return schema.Builtin().Encode(tl.Dynamic{
						Name:   "upload.cdnFileReuploadNeeded",
						Fields: map[string]any{"request_token": reqToken},
					})
				}
				var chunk []byte
				if int(offset) < len(ciphertext) {
					end := int(offset) + int(limit)
					if end > len(ciphertext) {
						end = len(ciphertext)
					}
					chunk = append([]byte(nil), ciphertext[offset:end]...)
					if tamperCDN.Load() && offset == 4096 && len(chunk) > 0 {
						chunk[0] ^= 0xff
					}
				}
				return schema.Builtin().Encode(tl.Dynamic{
					Name:   "upload.cdnFile",
					Fields: map[string]any{"bytes": chunk},
				})
			}
			t.Errorf("unexpected CDN method: %s", req.Name)
			return nil, ErrParam
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer cdnSrv.Close()

	primary, err := DialManaged(Config{
		Endpoint:      primarySrv.Addr(),
		Transport:     Intermediate,
		AuthKey:       key,
		ServerSalt:    salt,
		APIID:         7,
		APIHash:       []byte("api-hash"),
		DeviceModel:   "test",
		SystemVersion: "test",
		AppVersion:    "test",
		Language:      "en",
		DC:            2,
		UpdateBuffer:  32,
	}, nil, RetryPolicy{MaxAttempts: 2, Backoff: 10 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	defer primary.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	loc, err := views.InputDocumentFileLocation(primary.ActiveRegistry(), 99, 88, []byte{4, 5}, "")
	if err != nil {
		t.Fatal(err)
	}

	cdnResolver := func(ctx context.Context, cfg Config, dc int) (Config, error) {
		if dc != 203 {
			t.Fatalf("unexpected CDN dc %d", dc)
		}
		if cfg.DeviceModel != "" || cfg.SystemVersion != "" || cfg.AppVersion != "" || cfg.Language != "" {
			t.Error("source client metadata passed to CDN resolver")
		}
		cfg.Endpoint = cdnSrv.Addr()
		cfg.ServerSalt = salt
		cfg.AuthKey = append([]byte(nil), cdnKey...)
		cfg.DC = dc
		return cfg, nil
	}

	// 1. Clean CDN download with reupload + extra hash fetch + AES-CTR + SHA-256 verification.
	got, res, err := TurboDownloadBytes(ctx, primary, loc, 0, TransferOptions{
		ConnectionsPerDC:      2,
		InFlightPerConnection: 2,
		PartSize:              4096,
		CDNResolver:           cdnResolver,
	})
	if err != nil {
		t.Fatalf("CDN TurboDownloadBytes: %v", err)
	}
	if !res.CDNVerified || res.DC != 203 || res.Size != int64(len(payload)) || res.SHA256 != wantSHA || !bytes.Equal(got, payload) {
		t.Fatalf("CDN download mismatch: verified=%v dc=%d size=%d shaMatch=%v", res.CDNVerified, res.DC, res.Size, res.SHA256 == wantSHA)
	}
	if reuploads.Load() < 1 || hashFetches.Load() < 1 {
		t.Fatalf("expected reupload and extra hash fetch: reuploads=%d hashFetches=%d", reuploads.Load(), hashFetches.Load())
	}

	// 2. Tampered CDN ciphertext must fail with ErrCDNHashMismatch and never write corrupt bytes.
	tamperCDN.Store(true)
	_, _, err = TurboDownloadBytes(ctx, primary, loc, 0, TransferOptions{
		ConnectionsPerDC: 1,
		PartSize:         4096,
		CDNResolver:      cdnResolver,
	})
	if !errors.Is(err, ErrCDNHashMismatch) {
		t.Fatalf("expected ErrCDNHashMismatch on tampered CDN bytes, got %v", err)
	}

	t.Run("different-hash-and-transfer-boundaries", func(t *testing.T) {
		tamperCDN.Store(false)
		hashSpan.Store(6145)
		defer hashSpan.Store(4096)
		for _, declaredSize := range []int64{-1, int64(len(payload))} {
			raw, result, err := TurboDownloadBytes(ctx, primary, loc, declaredSize, TransferOptions{
				ConnectionsPerDC: 2, InFlightPerConnection: 2, PartSize: 4096, CDNResolver: cdnResolver,
			})
			if err != nil || !bytes.Equal(raw, payload) || result == nil || !result.CDNVerified || result.Size != int64(len(payload)) {
				t.Fatalf("size=%d: %v %v", declaredSize, result, err)
			}
		}
		var dst sliceWriterAt
		_, err := TurboDownload(ctx, primary, loc, -1, &dst, TransferOptions{PartSize: 4096, MaxBufferedBytes: 4096, CDNResolver: cdnResolver})
		if !errors.Is(err, ErrTransfer) || len(dst.buf) != 0 {
			t.Fatalf("over-budget range: written=%d, err=%v", len(dst.buf), err)
		}
	})

	t.Run("external-file-dc-owns-cdn-control", func(t *testing.T) {
		tamperCDN.Store(false)
		forceReuploadOnce.Store(true)
		var homeControl atomic.Int32
		homeKey := bytes.Repeat([]byte{0x63}, 256)
		homeSrv, err := bootstrap.StartFake(bootstrap.FakeConfig{AuthKey: homeKey, Salt: salt, Handler: func(req tl.Dynamic) ([]byte, error) {
			switch req.Name {
			case "upload.getFile":
				return schema.Builtin().Encode(tl.Dynamic{Name: "rpc_error", Fields: map[string]any{"error_code": int32(303), "error_message": "FILE_MIGRATE_4"}})
			case "auth.exportAuthorization":
				return schema.Builtin().Encode(tl.Dynamic{Name: "auth.exportedAuthorization", Fields: map[string]any{"id": int64(777), "bytes": []byte("file-dc-4")}})
			case "upload.reuploadCdnFile", "upload.getCdnFileHashes":
				homeControl.Add(1)
				return schema.Builtin().Encode(tl.Dynamic{Name: "rpc_error", Fields: map[string]any{"error_code": int32(400), "error_message": "WRONG_FILE_DC"}})
			default:
				return bootstrap.FakeDefaultResult(req.Name)
			}
		}})
		if err != nil {
			t.Fatal(err)
		}
		defer homeSrv.Close()
		homeCfg := primary.Config()
		homeCfg.Endpoint = homeSrv.Addr()
		homeCfg.AuthKey = homeKey
		homeCfg.DC = 2
		home, err := DialManaged(homeCfg, nil, RetryPolicy{})
		if err != nil {
			t.Fatal(err)
		}
		defer home.Close()
		got, res, err := TurboDownloadBytes(ctx, home, loc, int64(len(payload)), TransferOptions{PartSize: 4096, ConnectionsPerDC: 1,
			DCResolver: func(_ context.Context, cfg Config, dc int) (Config, error) {
				if dc != 4 {
					return Config{}, fmt.Errorf("file DC = %d", dc)
				}
				cfg.Endpoint = primarySrv.Addr()
				cfg.AuthKey = key
				cfg.DC = 4
				return cfg, nil
			},
			CDNResolver: func(ctx context.Context, cfg Config, dc int) (Config, error) {
				if cfg.DC != 4 {
					return Config{}, fmt.Errorf("redirect attributed to DC %d, want file DC 4", cfg.DC)
				}
				if len(cfg.AuthKey) != 0 || len(cfg.APIHash) != 0 {
					return Config{}, errors.New("CDN resolver unexpectedly got source DC credentials")
				}
				return cdnResolver(ctx, cfg, dc)
			}})
		if err != nil || !bytes.Equal(got, payload) || res == nil || !res.CDNVerified || homeControl.Load() != 0 || home.Config().DC != 2 {
			t.Fatalf("homeControl=%d result=%+v err=%v", homeControl.Load(), res, err)
		}
	})
	_ = primary.Close()
	_ = cdnSrv.Close()
	_ = primarySrv.Close()
}

func encodeVectorOf(t *testing.T, items []tl.Dynamic) ([]byte, error) {
	t.Helper()
	s := schema.Builtin()
	var buf []byte
	buf = append(buf, 0x15, 0xc4, 0xb5, 0x1c) // vector constructor 0x1cb5c415
	n := uint32(len(items))
	buf = append(buf, byte(n), byte(n>>8), byte(n>>16), byte(n>>24))
	for _, it := range items {
		b, err := s.Encode(it)
		if err != nil {
			return nil, err
		}
		buf = append(buf, b...)
	}
	return buf, nil
}

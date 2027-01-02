package webapp

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/i-execute/GTG-MTProto-template/internal/cache"
	"github.com/i-execute/GTG-MTProto-template/internal/domain"
	"github.com/i-execute/GTG-MTProto-template/internal/observability"
	"github.com/i-execute/GTG-MTProto-template/internal/supervisor"
)

//go:embed static/index.html
var staticFS embed.FS

type PoolView interface {
	Snapshots() []supervisor.AccountSnapshot
}

type Server struct {
	httpServer *http.Server
}

type Dependencies struct {
	Addr       string
	BotToken   string // Optional companion bot token for Telegram Mini App initData HMAC
	InitMaxAge time.Duration
	Repo       domain.Repository
	Cache      cache.Store
	Pool       PoolView
	Metrics    *observability.Metrics
}

func NewServer(deps Dependencies) (*Server, error) {
	mux := http.NewServeMux()
	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		return nil, err
	}
	mux.Handle("/webapp/", http.StripPrefix("/webapp/", http.FileServer(http.FS(sub))))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if deps.Repo != nil && deps.Repo.Ping(ctx) != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "db_unavailable"})
			return
		}
		if deps.Cache != nil && deps.Cache.Ping(ctx) != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "cache_unavailable"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})
	if deps.Metrics != nil {
		mux.Handle("/metrics", deps.Metrics.Handler())
	}

	mux.HandleFunc("/api/pool", func(w http.ResponseWriter, r *http.Request) {
		if deps.BotToken != "" {
			if err := verifyInitData(r.Header.Get("X-Telegram-Init-Data"), deps.BotToken, deps.InitMaxAge); err != nil {
				writeJSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
				return
			}
		}
		var stats domain.Stats
		if deps.Repo != nil {
			stats, _ = deps.Repo.Stats(r.Context())
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"accounts": deps.Pool.Snapshots(),
			"stats":    stats,
		})
	})

	return &Server{
		httpServer: &http.Server{
			Addr:              deps.Addr,
			Handler:           mux,
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       10 * time.Second,
			WriteTimeout:      15 * time.Second,
		},
	}, nil
}

func (s *Server) Start() error                       { return s.httpServer.ListenAndServe() }
func (s *Server) Shutdown(ctx context.Context) error { return s.httpServer.Shutdown(ctx) }

func verifyInitData(raw, botToken string, maxAge time.Duration) error {
	if strings.TrimSpace(raw) == "" {
		return errors.New("missing initData")
	}
	vals, err := url.ParseQuery(raw)
	if err != nil || vals.Get("hash") == "" {
		return errors.New("invalid initData")
	}
	keys := make([]string, 0, len(vals))
	for k := range vals {
		if k != "hash" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	var b strings.Builder
	for i, k := range keys {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(k + "=" + vals.Get(k))
	}
	sMAC := hmac.New(sha256.New, []byte("WebAppData"))
	sMAC.Write([]byte(botToken))
	cMAC := hmac.New(sha256.New, sMAC.Sum(nil))
	cMAC.Write([]byte(b.String()))
	if !hmac.Equal([]byte(strings.ToLower(vals.Get("hash"))), []byte(hex.EncodeToString(cMAC.Sum(nil)))) {
		return errors.New("invalid initData signature")
	}
	authSec, err := strconv.ParseInt(vals.Get("auth_date"), 10, 64)
	if err != nil || (maxAge > 0 && time.Since(time.Unix(authSec, 0)) > maxAge) {
		return errors.New("expired initData")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

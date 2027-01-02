package supervisor

import (
	"context"
	"fmt"
	"github.com/i-execute/GTG-MTProto-template/internal/schemasource"
	"log/slog"
	"sort"
	"sync"

	"github.com/i-execute/GTG-MTProto-template/internal/config"
	"github.com/i-execute/GTG-MTProto-template/internal/observability"
	"github.com/i-execute/GTG/schema"
)

// Runner represents one isolated account lifecycle managed by Manager.
type Runner interface {
	AccountID() string
	Snapshot() AccountSnapshot
	Run(ctx context.Context)
}

// EnvelopeHandler processes fan-in events coming from any account in the pool.
type EnvelopeHandler func(ctx context.Context, env *Envelope) error

// Manager orchestrates N isolated MTProto userbots inside a single Go process,
// multiplexing their incoming events into a bounded fan-in worker pool.
type Manager struct {
	log          *slog.Logger
	metrics      *observability.Metrics
	handler      EnvelopeHandler
	queue        chan *Envelope
	workerCount  int
	onChatSync   ChatSyncFunc
	schemaLoader *schema.Loader

	mu      sync.RWMutex
	runners map[string]Runner
}

func NewManager(queueSize, workerCount int, log *slog.Logger, metrics *observability.Metrics, handler EnvelopeHandler) *Manager {
	if queueSize <= 0 {
		queueSize = 4096
	}
	if workerCount <= 0 {
		workerCount = 8
	}
	return &Manager{
		log:         log,
		metrics:     metrics,
		handler:     handler,
		queue:       make(chan *Envelope, queueSize),
		workerCount: workerCount,
		runners:     make(map[string]Runner),
	}
}

// SetChatSyncHook registers a callback invoked when accounts discover active
// groups/channels during startup dialog warmup.
func (m *Manager) SetChatSyncHook(fn ChatSyncFunc) {
	m.onChatSync = fn
}

// SetSchemaLoader configures a shared GTG dynamic TL schema loader across all
// userbot workers in the pool.
func (m *Manager) SetSchemaLoader(loader *schema.Loader) {
	m.schemaLoader = loader
}

// NewSchemaLoader creates a shared schema.Loader configured for track/offline/pinned mode.
func NewSchemaLoader(modeStr, cacheDir string, log *slog.Logger) *schema.Loader {
	mode, err := schema.ParseMode(modeStr)
	if err != nil {
		log.Warn("invalid TG_SCHEMA_MODE, falling back to track", "mode", modeStr, "err", err)
		mode = schema.ModeTrack
	}
	var store *schema.DesktopStore
	if mode != schema.ModePinned {
		if cacheDir == "" {
			cacheDir = "./data/schema"
		}
		store, err = schemasource.Open(cacheDir)
		if err != nil {
			log.Warn("schema cache init failed, falling back to pinned builtin layer", "dir", cacheDir, "err", err)
			mode = schema.ModePinned
		}
	}
	loader, err := schema.NewLoader(schema.LoaderOptions{Mode: mode, Store: store})
	if err != nil {
		log.Warn("schema loader init failed, using builtin layer", "err", err)
		return nil
	}
	return loader
}

// RegisterAccount creates and registers a real MTProto AccountWorker.
func (m *Manager) RegisterAccount(cfg config.AccountConfig) *AccountWorker {
	w := NewAccountWorker(cfg, m.log, m.metrics, m.queue)
	if m.onChatSync != nil {
		w.SetChatSyncHook(m.onChatSync)
	}
	if m.schemaLoader != nil {
		w.SetSchemaLoader(m.schemaLoader)
	}
	m.RegisterRunner(w)
	return w
}

// SetCommandPrefix updates the live command prefix of an account in the pool.
func (m *Manager) SetCommandPrefix(accountID, prefix string) error {
	m.mu.RLock()
	r, ok := m.runners[accountID]
	m.mu.RUnlock()
	if !ok {
		return fmt.Errorf("account %q not found in pool", accountID)
	}
	aw, ok := r.(*AccountWorker)
	if !ok {
		return fmt.Errorf("account %q does not support runtime prefix updates", accountID)
	}
	aw.SetCommandPrefix(prefix)
	return nil
}

// RegisterRunner allows injecting custom/mock runners in unit tests.
func (m *Manager) RegisterRunner(r Runner) {
	m.mu.Lock()
	m.runners[r.AccountID()] = r
	m.mu.Unlock()
}

// Queue returns the shared fan-in channel for runners.
func (m *Manager) Queue() chan<- *Envelope {
	return m.queue
}

// Snapshots returns sorted live status snapshots of all accounts in the pool.
func (m *Manager) Snapshots() []AccountSnapshot {
	m.mu.RLock()
	out := make([]AccountSnapshot, 0, len(m.runners))
	for _, r := range m.runners {
		out = append(out, r.Snapshot())
	}
	m.mu.RUnlock()
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// FanOut executes fn concurrently across all currently online AccountWorkers.
func (m *Manager) FanOut(ctx context.Context, fn func(ctx context.Context, c AccountClient) error) map[string]error {
	m.mu.RLock()
	var active []AccountClient
	for _, r := range m.runners {
		if aw, ok := r.(*AccountWorker); ok && aw.Snapshot().Status == StatusOnline {
			active = append(active, aw)
		}
	}
	m.mu.RUnlock()

	results := make(map[string]error, len(active))
	var resMu sync.Mutex
	var wg sync.WaitGroup
	for _, cli := range active {
		wg.Add(1)
		go func(c AccountClient) {
			defer wg.Done()
			err := fn(ctx, c)
			resMu.Lock()
			results[c.AccountID()] = err
			resMu.Unlock()
		}(cli)
	}
	wg.Wait()
	return results
}

// Run starts all registered account runners and the shared fan-in worker pool,
// blocking until ctx is canceled and all goroutines drain cleanly.
func (m *Manager) Run(ctx context.Context) error {
	var dispatchWG sync.WaitGroup
	for i := 0; i < m.workerCount; i++ {
		dispatchWG.Add(1)
		go func() {
			defer dispatchWG.Done()
			for env := range m.queue {
				if m.metrics != nil {
					m.metrics.QueueDepth.Set(float64(len(m.queue)))
				}
				if m.handler != nil {
					if err := m.handler(ctx, env); err != nil && m.log != nil {
						m.log.Error("envelope handler error", "account_id", env.AccountID, "kind", env.Kind, "err", err)
					}
				}
			}
		}()
	}

	m.mu.RLock()
	runners := make([]Runner, 0, len(m.runners))
	for _, r := range m.runners {
		runners = append(runners, r)
	}
	m.mu.RUnlock()

	var accountWG sync.WaitGroup
	for _, r := range runners {
		accountWG.Add(1)
		go func(runner Runner) {
			defer accountWG.Done()
			runner.Run(ctx)
		}(r)
	}

	<-ctx.Done()
	accountWG.Wait()
	close(m.queue)
	dispatchWG.Wait()
	return nil
}

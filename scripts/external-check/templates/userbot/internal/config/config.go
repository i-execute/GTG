package config

import (
	"bufio"
	"crypto/rand"
	"errors"
	"fmt"
	"math"
	"math/big"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/i-execute/GTG/session"
	"gopkg.in/yaml.v3"
)

// AccountConfig defines one isolated MTProto userbot inside the shared process.
type AccountConfig struct {
	ID            string        `yaml:"id"`
	Enabled       bool          `yaml:"enabled"`
	APIID         int           `yaml:"api_id"`
	APIHash       string        `yaml:"api_hash"`
	VaultPath     string        `yaml:"vault_path"`
	VaultKey      string        `yaml:"vault_key"`
	SessionName   string        `yaml:"session_name"`
	DC            int           `yaml:"dc"`
	DeviceModel   string        `yaml:"device_model"`
	SystemVersion string        `yaml:"system_version"`
	AppVersion    string        `yaml:"app_version"`
	Language      string        `yaml:"language"`
	ProxyAddr     string        `yaml:"proxy_addr"`
	ProxySecret   string        `yaml:"proxy_secret"`
	CommandPrefix string        `yaml:"command_prefix"`
	OwnerIDs      []int64       `yaml:"owner_ids"`
	ThrottleBurst int           `yaml:"throttle_burst"`
	ThrottleWin   time.Duration `yaml:"throttle_window"`
}

type AccountsFile struct {
	Accounts []AccountConfig `yaml:"accounts"`
}

type Config struct {
	AppName string
	Env     string
	LogJSON bool

	AccountsPath   string
	Accounts       []AccountConfig
	SchemaMode     string // track | offline | pinned
	SchemaCacheDir string

	// Default throttling applied per (account_id, user_id)
	ThrottleWindow    time.Duration
	ThrottleBurst     int
	ThrottleCacheSize int

	// Database: memory | postgres | mysql | mongo
	DBDriver    string
	PostgresDSN string
	MySQLDSN    string
	MongoURI    string
	MongoDB     string

	// Cache / distributed throttling: memory | redis
	CacheDriver string
	RedisAddr   string
	RedisPass   string
	RedisDB     int

	// Event broker: noop | kafka
	BrokerDriver  string
	KafkaBrokers  []string
	KafkaTopic    string
	KafkaClientID string

	// Mini App / Ops Control Panel + Prometheus
	HTTPAddr         string
	WebAppBotToken   string
	WebAppPublicURL  string
	WebAppInitMaxAge time.Duration
	EventQueueSize   int
	WorkerCount      int
	ShutdownBudget   time.Duration

	// AI module (isolated OAuth HOME for Codex/AGY + Decisions + Gemini Embeddings)
	AIHomesDir         string
	AIDefaultBackend   string // codex | agy
	CodexBin           string
	CodexModel         string
	CodexEffort        string
	AGYBin             string
	AGYModel           string
	AGYEffort          string
	AIMaxLiveSessions  int
	AITimeout          time.Duration
	AIDecisionProvider string // off | luna | jev | gemini | laya
	OpenAIAPIKey       string
	JevBaseURL         string
	JevAPIKey          string
	JevKillSwitch      string
	LayaBaseURL        string
	LayaModel          string
	LayaAPIKey         string
	GeminiAPIKey       string
	GeminiModel        string
	GeminiEmbedModel   string
	GeminiEmbedDim     int
}

func Load() (Config, error) {
	_ = LoadDotEnv(".env")

	cfg := Config{
		AppName:            envStr("APP_NAME", "gtg-mtproto-userbot-pool"),
		Env:                envStr("APP_ENV", "dev"),
		LogJSON:            envBool("LOG_JSON", false),
		AccountsPath:       envStr("ACCOUNTS_FILE", "./accounts.yaml"),
		SchemaMode:         strings.ToLower(envStr("TG_SCHEMA_MODE", "track")),
		SchemaCacheDir:     envStr("TG_SCHEMA_CACHE_DIR", "./data/schema"),
		ThrottleWindow:     envDuration("THROTTLE_WINDOW", 1500*time.Millisecond),
		ThrottleBurst:      envInt("THROTTLE_BURST", 4),
		ThrottleCacheSize:  envInt("THROTTLE_CACHE_SIZE", 20000),
		DBDriver:           strings.ToLower(envStr("DB_DRIVER", "memory")),
		PostgresDSN:        strings.TrimSpace(os.Getenv("POSTGRES_DSN")),
		MySQLDSN:           strings.TrimSpace(os.Getenv("MYSQL_DSN")),
		MongoURI:           strings.TrimSpace(os.Getenv("MONGO_URI")),
		MongoDB:            envStr("MONGO_DB", "gtg_userbot"),
		CacheDriver:        strings.ToLower(envStr("CACHE_DRIVER", "memory")),
		RedisAddr:          envStr("REDIS_ADDR", "127.0.0.1:6379"),
		RedisPass:          os.Getenv("REDIS_PASSWORD"),
		RedisDB:            envInt("REDIS_DB", 0),
		BrokerDriver:       strings.ToLower(envStr("BROKER_DRIVER", "noop")),
		KafkaBrokers:       splitCSV(envStr("KAFKA_BROKERS", "127.0.0.1:9092")),
		KafkaTopic:         envStr("KAFKA_TOPIC", "tg.userbot.events"),
		KafkaClientID:      envStr("KAFKA_CLIENT_ID", "gtg-mtproto-template"),
		HTTPAddr:           envStr("HTTP_ADDR", ":8081"),
		WebAppBotToken:     strings.TrimSpace(os.Getenv("WEBAPP_BOT_TOKEN")),
		WebAppPublicURL:    envStr("WEBAPP_PUBLIC_URL", "https://example.com/webapp"),
		WebAppInitMaxAge:   envDuration("WEBAPP_INIT_MAX_AGE", 24*time.Hour),
		EventQueueSize:     envInt("EVENT_QUEUE_SIZE", 4096),
		WorkerCount:        envInt("EVENT_WORKERS", 8),
		ShutdownBudget:     envDuration("SHUTDOWN_BUDGET", 10*time.Second),
		AIHomesDir:         envStr("AI_HOMES_DIR", "./data/ai-homes"),
		AIDefaultBackend:   strings.ToLower(envStr("AI_DEFAULT_BACKEND", "codex")),
		CodexBin:           envStr("CODEX_BIN", "codex"),
		CodexModel:         envStr("CODEX_MODEL", "gpt-6-luna"),
		CodexEffort:        envStr("CODEX_REASONING_EFFORT", "medium"),
		AGYBin:             envStr("AGY_BIN", "agy"),
		AGYModel:           envStr("AGY_MODEL", "gemini-4-hydrogen-medium"),
		AGYEffort:          envStr("AGY_REASONING_EFFORT", "medium"),
		AIMaxLiveSessions:  envInt("AI_MAX_LIVE_SESSIONS", 4),
		AITimeout:          envDuration("AI_TIMEOUT", 180*time.Second),
		AIDecisionProvider: strings.ToLower(envStr("AI_DECISION_PROVIDER", "off")),
		OpenAIAPIKey:       strings.TrimSpace(os.Getenv("OPENAI_API_KEY")),
		JevBaseURL:         envStr("JEV_BASE_URL", "http://127.0.0.1:4319"),
		JevAPIKey:          strings.TrimSpace(os.Getenv("JEV_API_KEY")),
		JevKillSwitch:      strings.TrimSpace(os.Getenv("JEV_KILL_SWITCH")),
		LayaBaseURL:        envStr("LAYA_BASE_URL", "http://127.0.0.1:8000"),
		LayaModel:          envStr("LAYA_MODEL", "multilingual"),
		LayaAPIKey:         strings.TrimSpace(os.Getenv("LAYA_API_KEY")),
		GeminiAPIKey:       strings.TrimSpace(os.Getenv("GEMINI_API_KEY")),
		GeminiModel:        envStr("GEMINI_DECISION_MODEL", "gemini-2.5-flash"),
		GeminiEmbedModel:   envStr("GEMINI_EMBED_MODEL", "gemini-embedding-001"),
		GeminiEmbedDim:     envInt("GEMINI_EMBED_DIM", 768),
	}

	accounts, err := LoadAccounts(cfg.AccountsPath, cfg.ThrottleBurst, cfg.ThrottleWindow)
	if err != nil {
		return Config{}, err
	}
	cfg.Accounts = accounts
	return cfg, nil
}

// LoadAccounts reads accounts.yaml with ${VAR} / ${VAR:-default} env expansion
// and applies per-account defaults (including a randomized iPhone device
// identity when device_model is omitted or set to "random").
func LoadAccounts(path string, defaultBurst int, defaultWindow time.Duration) ([]AccountConfig, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("config: read %s: %w", path, err)
	}
	expanded := ExpandEnv(string(raw))
	var af AccountsFile
	if err := yaml.Unmarshal([]byte(expanded), &af); err != nil {
		return nil, fmt.Errorf("config: parse %s: %w", path, err)
	}

	var out []AccountConfig
	seen := make(map[string]struct{})
	for _, acc := range af.Accounts {
		if !acc.Enabled {
			continue
		}
		if acc.ID == "" {
			return nil, errors.New("config: enabled account missing id")
		}
		if _, dup := seen[acc.ID]; dup {
			return nil, fmt.Errorf("config: duplicate account id %q", acc.ID)
		}
		seen[acc.ID] = struct{}{}
		if acc.APIID <= 0 || acc.APIID > math.MaxInt32 || acc.APIHash == "" || acc.VaultPath == "" {
			return nil, fmt.Errorf("config: account %q requires api_id, api_hash, and vault_path", acc.ID)
		}
		if acc.SessionName == "" {
			acc.SessionName = acc.ID
		}
		if acc.DC <= 0 {
			acc.DC = 2
		}
		if acc.DeviceModel == "" || strings.EqualFold(acc.DeviceModel, "random") {
			acc.DeviceModel = RandomIPhoneModel()
		}
		if acc.SystemVersion == "" || strings.EqualFold(acc.SystemVersion, "random") {
			acc.SystemVersion = acc.DeviceModel
		}
		if acc.AppVersion == "" {
			acc.AppVersion = "1.0.0 x64"
		}
		if acc.Language == "" {
			acc.Language = "en"
		}
		if acc.CommandPrefix == "" {
			acc.CommandPrefix = "."
		}
		if acc.ThrottleBurst <= 0 {
			acc.ThrottleBurst = defaultBurst
		}
		if acc.ThrottleWin <= 0 {
			acc.ThrottleWin = defaultWindow
		}
		out = append(out, acc)
	}
	if len(out) == 0 {
		return nil, errors.New("config: at least one enabled account is required in accounts.yaml")
	}
	return out, nil
}

// ProductionDCs returns verified Telegram production DC 1..5 endpoints
// (DC 3 is 149.154.175.100, DC 4 is 149.154.167.91 — correcting the swapped
// DC3/DC4 entries in GTG's default session.ProductionDCs).
func ProductionDCs() []session.DC {
	return []session.DC{
		{ID: 1, Address: "149.154.175.50", Port: 443},
		{ID: 2, Address: "149.154.167.51", Port: 443},
		{ID: 3, Address: "149.154.175.100", Port: 443},
		{ID: 4, Address: "149.154.167.91", Port: 443},
		{ID: 5, Address: "91.108.56.130", Port: 443},
	}
}

// RandomIPhoneModel generates a random iPhone model string
// ("iPhone 11..18", "Pro", "Pro Max").
func RandomIPhoneModel() string {
	nBig, err := rand.Int(rand.Reader, big.NewInt(8))
	num := 15
	if err == nil {
		num = 11 + int(nBig.Int64())
	}
	vBig, err := rand.Int(rand.Reader, big.NewInt(3))
	variant := 0
	if err == nil {
		variant = int(vBig.Int64())
	}
	switch variant {
	case 1:
		return fmt.Sprintf("iPhone %d Pro", num)
	case 2:
		return fmt.Sprintf("iPhone %d Pro Max", num)
	default:
		return fmt.Sprintf("iPhone %d", num)
	}
}

// LoadDotEnv loads KEY=VALUE pairs from path into the process environment
// without overwriting variables that are already set. Missing files are ignored.
func LoadDotEnv(path string) error {
	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "export ") {
			line = strings.TrimSpace(strings.TrimPrefix(line, "export "))
		}
		idx := strings.IndexByte(line, '=')
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		if len(val) >= 2 && ((val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'')) {
			val = val[1 : len(val)-1]
		} else if hash := strings.Index(val, " #"); hash >= 0 {
			val = strings.TrimSpace(val[:hash])
		}
		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, val)
		}
	}
	return sc.Err()
}

// ExpandEnv expands ${VAR} and ${VAR:-default} placeholders against process env.
func ExpandEnv(src string) string {
	var b strings.Builder
	b.Grow(len(src))
	for i := 0; i < len(src); {
		if src[i] == '$' && i+1 < len(src) && src[i+1] == '{' {
			end := strings.IndexByte(src[i+2:], '}')
			if end >= 0 {
				expr := src[i+2 : i+2+end]
				name, def, hasDef := strings.Cut(expr, ":-")
				if v, ok := os.LookupEnv(name); ok && v != "" {
					b.WriteString(v)
				} else if hasDef {
					b.WriteString(def)
				}
				i += end + 3
				continue
			}
		}
		b.WriteByte(src[i])
		i++
	}
	return b.String()
}

// UpdateAccountPrefix updates command_prefix for accountID in accounts.yaml
// in-place without expanding ${VAR} placeholders or stripping comments.
func UpdateAccountPrefix(path, accountID, newPrefix string) error {
	if path == "" || accountID == "" || newPrefix == "" {
		return errors.New("config: path, accountID, and newPrefix are required")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("config: read %s: %w", path, err)
	}
	lines := strings.Split(string(raw), "\n")
	inTarget := false
	updated := false
	insertIdx := -1
	indent := "    "
	quoted := strconv.Quote(newPrefix)

	for i, line := range lines {
		clean := strings.TrimRight(line, "\r")
		trimmed := strings.TrimSpace(clean)
		if strings.HasPrefix(trimmed, "- id:") {
			idVal := strings.Trim(strings.TrimSpace(strings.TrimPrefix(trimmed, "- id:")), `"'`)
			if inTarget {
				break
			}
			if idVal == accountID {
				inTarget = true
				insertIdx = i
			}
			continue
		}
		if !inTarget {
			continue
		}
		if strings.HasPrefix(trimmed, "command_prefix:") {
			leadLen := len(clean) - len(strings.TrimLeft(clean, " \t"))
			lines[i] = clean[:leadLen] + "command_prefix: " + quoted
			updated = true
			break
		}
		if trimmed != "" && !strings.HasPrefix(trimmed, "#") {
			leadLen := len(clean) - len(strings.TrimLeft(clean, " \t"))
			if leadLen > 0 {
				indent = clean[:leadLen]
			}
			insertIdx = i
		}
	}
	if !inTarget {
		return fmt.Errorf("config: account %q not found in %s", accountID, path)
	}
	if !updated && insertIdx >= 0 {
		inserted := make([]string, 0, len(lines)+1)
		inserted = append(inserted, lines[:insertIdx+1]...)
		inserted = append(inserted, indent+"command_prefix: "+quoted)
		inserted = append(inserted, lines[insertIdx+1:]...)
		lines = inserted
	}
	out := strings.Join(lines, "\n")
	return os.WriteFile(path, []byte(out), 0o600)
}

func envStr(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return def
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return def
	}
	return v
}

func envBool(key string, def bool) bool {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return def
	}
	v, err := strconv.ParseBool(raw)
	if err != nil {
		return def
	}
	return v
}

func envDuration(key string, def time.Duration) time.Duration {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return def
	}
	v, err := time.ParseDuration(raw)
	if err != nil {
		return def
	}
	return v
}

func splitCSV(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

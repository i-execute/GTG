package main

import (
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/i-execute/GTG-MTProto-template/internal/config"
	"github.com/i-execute/GTG-MTProto-template/internal/vault"
	"github.com/i-execute/GTG/client"
	"github.com/i-execute/GTG/session"
	"github.com/i-execute/GTG/tl"
)

// cmd/login creates or imports an encrypted GTG vault session referenced by accounts.yaml.
//
// Supported modes:
//   - import:         import Telethon/Pyrogram StringSession into encrypted vault
//   - send-code:      negotiate a fresh MTProto auth_key, call auth.sendCode, persist PendingLogin
//   - sign-in:        resume PendingLogin on the same auth_key, call auth.signIn (+ optional 2FA)
//   - check-password: complete 2FA SRP check on an existing auth_key after SESSION_PASSWORD_NEEDED
func main() {
	_ = config.LoadDotEnv(".env")

	mode := flag.String("mode", "", "login mode: import | send-code | sign-in | check-password")
	accountsFile := flag.String("accounts-file", envOr("ACCOUNTS_FILE", "./accounts.yaml"), "accounts.yaml path for defaults")
	accountID := flag.String("account", "primary", "account id matching accounts.yaml")
	sessionName := flag.String("session-name", "", "session key inside vault (defaults to accounts.yaml or -account)")
	vaultPath := flag.String("vault", "", "encrypted vault file path")
	vaultKey := flag.String("vault-key", "", "vault passphrase")
	apiID := flag.Int("api-id", 0, "Telegram API ID")
	apiHash := flag.String("api-hash", "", "Telegram API Hash")
	dc := flag.Int("dc", 0, "initial Telegram DC (1..5)")
	deviceModel := flag.String("device-model", "", "MTProto device_model ('random' generates a random iPhone 11..18 model)")
	systemVersion := flag.String("system-version", "", "MTProto system_version (defaults to device_model)")
	appVersion := flag.String("app-version", "", "MTProto app_version")
	language := flag.String("lang", "", "MTProto language code")
	phone := flag.String("phone", "", "phone number in international format (or TG_PHONE env)")
	code := flag.String("code", "", "Telegram login code (or TG_LOGIN_CODE env)")
	password := flag.String("password", "", "Telegram 2FA cloud password (or TG_2FA_PASSWORD env)")
	format := flag.String("format", "telethon", "StringSession format for import: telethon | pyrogram")
	stringSessionFile := flag.String("stringsession-file", "", "path to file containing a Telethon or Pyrogram StringSession")
	force := flag.Bool("force", false, "replace an existing non-pending session on send-code")
	timeout := flag.Duration("timeout", 45*time.Second, "network operation timeout")
	flag.Parse()

	resolvedMode := strings.ToLower(strings.TrimSpace(*mode))
	if resolvedMode == "" {
		if *stringSessionFile != "" {
			resolvedMode = "import"
		} else {
			fmt.Fprintln(os.Stderr, "usage: login -mode send-code|sign-in|check-password|import -account primary ...")
			os.Exit(2)
		}
	}

	accCfg, err := resolveAccountDefaults(*accountsFile, *accountID)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if *sessionName != "" {
		accCfg.SessionName = *sessionName
	}
	if accCfg.SessionName == "" {
		accCfg.SessionName = accCfg.ID
	}
	if *vaultPath != "" {
		accCfg.VaultPath = *vaultPath
	}
	if accCfg.VaultPath == "" {
		accCfg.VaultPath = filepath.Join("./data", accCfg.ID+".bin")
	}
	if *vaultKey != "" {
		accCfg.VaultKey = *vaultKey
	}
	if accCfg.VaultKey == "" {
		accCfg.VaultKey = os.Getenv("TG_VAULT_KEY")
	}
	if *apiID != 0 {
		accCfg.APIID = *apiID
	}
	if *apiHash != "" {
		accCfg.APIHash = *apiHash
	}
	if accCfg.APIHash == "" {
		accCfg.APIHash = os.Getenv("TG_API_HASH")
	}
	if *dc > 0 {
		accCfg.DC = *dc
	}
	if accCfg.DC <= 0 {
		accCfg.DC = 2
	}
	if *deviceModel != "" {
		accCfg.DeviceModel = *deviceModel
	}
	if accCfg.DeviceModel == "" || strings.EqualFold(accCfg.DeviceModel, "random") {
		accCfg.DeviceModel = config.RandomIPhoneModel()
	}
	if *systemVersion != "" {
		accCfg.SystemVersion = *systemVersion
	}
	if accCfg.SystemVersion == "" || strings.EqualFold(accCfg.SystemVersion, "random") {
		accCfg.SystemVersion = accCfg.DeviceModel
	}
	if *appVersion != "" {
		accCfg.AppVersion = *appVersion
	}
	if accCfg.AppVersion == "" {
		accCfg.AppVersion = "1.0.0 x64"
	}
	if *language != "" {
		accCfg.Language = *language
	}
	if accCfg.Language == "" {
		accCfg.Language = "en"
	}

	if err := run(accCfg, resolvedMode, *format, *stringSessionFile, *phone, *code, *password, *force, *timeout); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		var exitErr *exitCodeError
		if errors.As(err, &exitErr) {
			os.Exit(exitErr.code)
		}
		os.Exit(1)
	}
}

type exitCodeError struct {
	code int
	msg  string
}

func (e *exitCodeError) Error() string { return e.msg }

func run(accCfg config.AccountConfig, resolvedMode, format, stringSessionFile, phoneFlag, codeFlag, passwordFlag string, force bool, timeout time.Duration) error {
	lock, err := vault.Acquire(accCfg.VaultPath)
	if err != nil {
		return fmt.Errorf("vault lock: %w", err)
	}
	defer func() { _ = lock.Release() }()

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	switch resolvedMode {
	case "import":
		if stringSessionFile == "" {
			return errors.New("-stringsession-file is required in import mode")
		}
		return runImport(accCfg, format, stringSessionFile)
	case "send-code":
		p := strings.TrimSpace(phoneFlag)
		if p == "" {
			p = strings.TrimSpace(os.Getenv("TG_PHONE"))
		}
		if p == "" {
			return errors.New("phone is required (-phone or TG_PHONE)")
		}
		return runSendCode(ctx, accCfg, p, force)
	case "sign-in":
		c := strings.TrimSpace(codeFlag)
		if c == "" {
			c = strings.TrimSpace(os.Getenv("TG_LOGIN_CODE"))
		}
		if c == "" {
			return errors.New("login code is required (-code or TG_LOGIN_CODE)")
		}
		pw := passwordFlag
		if pw == "" {
			pw = os.Getenv("TG_2FA_PASSWORD")
		}
		return runSignIn(ctx, accCfg, c, pw)
	case "check-password":
		pw := passwordFlag
		if pw == "" {
			pw = os.Getenv("TG_2FA_PASSWORD")
		}
		if pw == "" {
			return errors.New("2FA password is required (-password or TG_2FA_PASSWORD)")
		}
		return runCheckPassword(ctx, accCfg, pw)
	default:
		return fmt.Errorf("unknown -mode %q (expected import | send-code | sign-in | check-password)", resolvedMode)
	}
}

func runImport(accCfg config.AccountConfig, format, stringSessionFile string) error {
	if accCfg.APIID < 0 || accCfg.APIID > math.MaxInt32 {
		return errors.New("api_id is outside the supported int32 range")
	}
	format = strings.ToLower(strings.TrimSpace(format))
	if format != "telethon" && format != "pyrogram" {
		return fmt.Errorf("unsupported stringsession format %q", format)
	}
	file, err := os.Open(stringSessionFile)
	if err != nil {
		return fmt.Errorf("read stringsession: %w", err)
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, 4097))
	if err != nil {
		return fmt.Errorf("read stringsession: %w", err)
	}
	defer clear(raw)
	if len(raw) > 4096 {
		return errors.New("stringsession is too long")
	}
	trimmed := strings.TrimSpace(string(raw))
	var account session.Account
	if format == "pyrogram" {
		account, err = session.ParsePyrogram(trimmed)
		if err == nil && account.APIID == 0 {
			account.APIID = int32(accCfg.APIID)
		}
	} else {
		account, err = session.ImportTelethon(trimmed, int32(accCfg.APIID), nil)
	}
	if err != nil {
		return fmt.Errorf("parse %s stringsession: %w", format, err)
	}
	defer account.Destroy()

	if err := saveVaultAccount(accCfg, account); err != nil {
		return fmt.Errorf("save vault: %w", err)
	}
	fmt.Printf("imported session %q (dc=%d) into %s\n", accCfg.SessionName, account.DCID, accCfg.VaultPath)
	return nil
}

func runSendCode(ctx context.Context, accCfg config.AccountConfig, phone string, force bool) error {
	if accCfg.APIID <= 0 || accCfg.APIID > math.MaxInt32 || accCfg.APIHash == "" {
		return errors.New("api_id and api_hash are required for send-code")
	}
	if err := checkLoginDestination(accCfg, force); err != nil {
		return err
	}

	targetDC := accCfg.DC
	var cli *client.Client
	var authRes client.AuthKeyResult
	var codeHash, delivery string

	for attempt := 0; attempt < 2; attempt++ {
		ep, err := dcEndpoint(targetDC)
		if err != nil {
			return fmt.Errorf("dc endpoint: %w", err)
		}
		authRes, err = client.CreateAuthKey(ctx, ep, client.Intermediate, false, targetDC)
		if err != nil {
			return fmt.Errorf("create auth key on dc%d: %w", targetDC, err)
		}
		cliCfg, err := buildClientConfig(accCfg, ep, targetDC, authRes.AuthKey, authRes.ServerSalt, authRes.TimeOffset)
		if err != nil {
			authRes.Clear()
			return fmt.Errorf("client config: %w", err)
		}
		cli, err = client.Dial(ctx, cliCfg)
		if err != nil {
			authRes.Clear()
			return fmt.Errorf("dial dc%d: %w", targetDC, err)
		}
		codeHash, delivery, err = cli.SendCode(ctx, phone)
		if err == nil {
			break
		}
		var rpcErr *client.RPCError
		if errors.As(err, &rpcErr) && rpcErr.MigrateDC > 0 && attempt == 0 {
			_ = cli.Close()
			authRes.Clear()
			targetDC = rpcErr.MigrateDC
			continue
		}
		_ = cli.Close()
		authRes.Clear()
		return fmt.Errorf("auth.sendCode failed on dc%d: %w", targetDC, err)
	}
	defer func() {
		_ = cli.Close()
		authRes.Clear()
	}()

	salt, offset, ok := cli.SessionState()
	if !ok {
		salt = authRes.ServerSalt
		offset = authRes.TimeOffset
	}
	acc := session.Account{
		Kind:       session.UserAccount,
		DCID:       int32(targetDC),
		DCs:        config.ProductionDCs(),
		AuthKey:    append([]byte(nil), authRes.AuthKey...),
		AuthKeyID:  computeAuthKeyID(authRes.AuthKey),
		ServerSalt: salt,
		TimeOffset: offset,
		APIID:      int32(accCfg.APIID),
		Updates:    session.Updates{Channels: make(map[int64]int32)},
		PendingLogin: &session.PendingLogin{
			PhoneNumber: phone,
			CodeHash:    codeHash,
			SentAt:      time.Now().Unix(),
		},
	}
	defer acc.Destroy()

	if err := savePendingLogin(accCfg, acc, force); err != nil {
		return fmt.Errorf("save pending vault: %w", err)
	}
	fmt.Printf("code sent via %s (dc=%d, device=%q, vault=%s)\n", delivery, targetDC, accCfg.DeviceModel, accCfg.VaultPath)
	return nil
}

func runSignIn(ctx context.Context, accCfg config.AccountConfig, code, password string) error {
	if accCfg.APIID <= 0 || accCfg.APIID > math.MaxInt32 || accCfg.APIHash == "" {
		return errors.New("api_id and api_hash are required for sign-in")
	}
	acc, err := loadVaultAccount(accCfg)
	if err != nil {
		return fmt.Errorf("load pending vault: %w", err)
	}
	defer acc.Destroy()
	if acc.PendingLogin == nil || acc.PendingLogin.CodeHash == "" {
		return fmt.Errorf("vault %s has no pending login (run -mode send-code first)", accCfg.VaultPath)
	}

	cliCfg, err := client.ConfigFromAccount(acc, accCfg.APIID, []byte(accCfg.APIHash))
	if err != nil {
		return fmt.Errorf("config from account: %w", err)
	}
	applyDeviceAndProxy(&cliCfg, accCfg)

	cli, err := client.Dial(ctx, cliCfg)
	if err != nil {
		return fmt.Errorf("dial dc%d: %w", acc.DCID, err)
	}
	defer func() { _ = cli.Close() }()

	err = cli.SignIn(ctx, acc.PendingLogin.PhoneNumber, acc.PendingLogin.CodeHash, code)
	if err != nil {
		if !client.IsPasswordNeeded(err) {
			return fmt.Errorf("auth.signIn failed: %w", err)
		}
		if password == "" {
			if salt, offset, ok := cli.SessionState(); ok {
				acc.ServerSalt = salt
				acc.TimeOffset = offset
				if err := saveVaultAccount(accCfg, acc); err != nil {
					return fmt.Errorf("save pending password checkpoint: %w", err)
				}
			}
			return &exitCodeError{code: 3, msg: "SESSION_PASSWORD_NEEDED: code accepted, re-run with -mode check-password (or TG_2FA_PASSWORD)"}
		}
		if err := cli.CheckPassword(ctx, password); err != nil {
			return fmt.Errorf("auth.checkPassword failed: %w", err)
		}
	}

	return finalizeAuthorizedVault(ctx, cli, accCfg, &acc)
}

func runCheckPassword(ctx context.Context, accCfg config.AccountConfig, password string) error {
	if accCfg.APIID <= 0 || accCfg.APIID > math.MaxInt32 || accCfg.APIHash == "" {
		return errors.New("api_id and api_hash are required for check-password")
	}
	acc, err := loadVaultAccount(accCfg)
	if err != nil {
		return fmt.Errorf("load vault: %w", err)
	}
	defer acc.Destroy()

	cliCfg, err := client.ConfigFromAccount(acc, accCfg.APIID, []byte(accCfg.APIHash))
	if err != nil {
		return fmt.Errorf("config from account: %w", err)
	}
	applyDeviceAndProxy(&cliCfg, accCfg)

	cli, err := client.Dial(ctx, cliCfg)
	if err != nil {
		return fmt.Errorf("dial dc%d: %w", acc.DCID, err)
	}
	defer func() { _ = cli.Close() }()

	if err := cli.CheckPassword(ctx, password); err != nil {
		return fmt.Errorf("auth.checkPassword failed: %w", err)
	}

	return finalizeAuthorizedVault(ctx, cli, accCfg, &acc)
}

func finalizeAuthorizedVault(ctx context.Context, cli *client.Client, accCfg config.AccountConfig, acc *session.Account) error {
	acc.PendingLogin = nil
	if salt, offset, ok := cli.SessionState(); ok {
		acc.ServerSalt = salt
		acc.TimeOffset = offset
	}
	if selfID, username, err := fetchSelf(ctx, cli); err == nil && selfID != 0 {
		acc.UserID = selfID
		if err := saveVaultAccount(accCfg, *acc); err != nil {
			return fmt.Errorf("save authorized vault: %w", err)
		}
		fmt.Printf("authorized session %q (dc=%d, user_id=%d, username=%q, device=%q, vault=%s)\n",
			accCfg.SessionName, acc.DCID, selfID, username, accCfg.DeviceModel, accCfg.VaultPath)
		return nil
	}
	if err := saveVaultAccount(accCfg, *acc); err != nil {
		return fmt.Errorf("save authorized vault: %w", err)
	}
	fmt.Printf("authorized session %q (dc=%d, device=%q, vault=%s)\n",
		accCfg.SessionName, acc.DCID, accCfg.DeviceModel, accCfg.VaultPath)
	return nil
}

func fetchSelf(ctx context.Context, cli *client.Client) (int64, string, error) {
	val, err := cli.Call(ctx, tl.Dynamic{
		Name:   "users.getUsers",
		Fields: map[string]any{"id": []any{tl.Dynamic{Name: "inputUserSelf", Fields: map[string]any{}}}},
	})
	if err != nil {
		return 0, "", err
	}
	items, _ := val.Fields["items"].([]any)
	for _, raw := range items {
		u, ok := raw.(tl.Dynamic)
		if !ok {
			continue
		}
		var id int64
		switch n := u.Fields["id"].(type) {
		case int64:
			id = n
		case int32:
			id = int64(n)
		}
		username, _ := u.Fields["username"].(string)
		if id != 0 {
			return id, username, nil
		}
	}
	return 0, "", errors.New("users.getUsers returned empty")
}

func resolveAccountDefaults(accountsPath, accountID string) (config.AccountConfig, error) {
	if strings.TrimSpace(accountID) == "" || accountID == "." || accountID == ".." ||
		strings.ContainsAny(accountID, "/\\\x00") || !filepath.IsLocal(accountID) {
		return config.AccountConfig{}, errors.New("account ID must be a non-empty local name")
	}
	fallback := config.AccountConfig{ID: accountID, SessionName: accountID, DC: 2}
	if accountsPath == "" {
		return fallback, nil
	}
	accs, err := config.LoadAccounts(accountsPath, 4, 1500*time.Millisecond)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) && filepath.Clean(accountsPath) == "accounts.yaml" {
			return fallback, nil
		}
		return config.AccountConfig{}, fmt.Errorf("cannot load accounts file %q; check the path, syntax and required fields", accountsPath)
	}
	for _, acc := range accs {
		if acc.ID == accountID {
			return acc, nil
		}
	}
	return config.AccountConfig{}, fmt.Errorf("account %q is not enabled in %q", accountID, accountsPath)
}

func buildClientConfig(accCfg config.AccountConfig, ep string, dc int, authKey []byte, salt [8]byte, offset int64) (client.Config, error) {
	cliCfg := client.Config{
		Endpoint:      ep,
		Transport:     client.Intermediate,
		AuthKey:       append([]byte(nil), authKey...),
		ServerSalt:    salt,
		TimeOffset:    offset,
		APIID:         accCfg.APIID,
		APIHash:       []byte(accCfg.APIHash),
		DeviceModel:   accCfg.DeviceModel,
		SystemVersion: accCfg.SystemVersion,
		AppVersion:    accCfg.AppVersion,
		Language:      accCfg.Language,
		DC:            dc,
	}
	if accCfg.ProxyAddr != "" && accCfg.ProxySecret != "" {
		sec, err := hex.DecodeString(accCfg.ProxySecret)
		if err != nil {
			return client.Config{}, fmt.Errorf("invalid proxy_secret: %w", err)
		}
		cliCfg.Proxy = &client.ProxyConfig{Address: accCfg.ProxyAddr, Secret: sec}
	}
	return cliCfg, nil
}

func applyDeviceAndProxy(cliCfg *client.Config, accCfg config.AccountConfig) {
	if accCfg.DeviceModel != "" {
		cliCfg.DeviceModel = accCfg.DeviceModel
	}
	if accCfg.SystemVersion != "" {
		cliCfg.SystemVersion = accCfg.SystemVersion
	}
	if accCfg.AppVersion != "" {
		cliCfg.AppVersion = accCfg.AppVersion
	}
	if accCfg.Language != "" {
		cliCfg.Language = accCfg.Language
	}
	if accCfg.ProxyAddr != "" && accCfg.ProxySecret != "" {
		if sec, err := hex.DecodeString(accCfg.ProxySecret); err == nil {
			cliCfg.Proxy = &client.ProxyConfig{Address: accCfg.ProxyAddr, Secret: sec}
		}
	}
}

func vaultCredential(accCfg config.AccountConfig) (session.Credential, error) {
	seed := accCfg.VaultKey
	if seed == "" {
		seed = accCfg.APIHash
	}
	if strings.TrimSpace(seed) == "" {
		return session.Credential{}, errors.New("vault: configure a storage credential before using this file")
	}
	sum := sha256.Sum256([]byte("gtg-mtproto-template-vault\x00" + seed))
	return session.NewMachineCredential(sum[:], []byte(accCfg.ID))
}

func checkLoginDestination(cfg config.AccountConfig, force bool) error {
	cred, err := vaultCredential(cfg)
	if err != nil {
		return err
	}
	defer cred.Destroy()
	if _, err = os.Lstat(cfg.VaultPath); errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	store, err := session.LoadFile(cfg.VaultPath, cred)
	if err != nil {
		return fmt.Errorf("load destination vault: %w", err)
	}
	defer store.Destroy()
	return allowPendingLogin(store, cfg.SessionName, force)
}

func allowPendingLogin(store *session.Store, name string, force bool) error {
	if force {
		return nil
	}
	names, err := store.Names()
	if err != nil || !slices.Contains(names, name) {
		return err
	}
	acc, err := store.Get(name)
	if err != nil {
		return err
	}
	defer acc.Destroy()
	if acc.PendingLogin == nil {
		return errors.New("existing session has no pending login; pass -force to replace it")
	}
	return nil
}

func savePendingLogin(cfg config.AccountConfig, acc session.Account, force bool) error {
	c, err := vaultCredential(cfg)
	if err != nil {
		return err
	}
	defer c.Destroy()
	return session.UpdateFile(cfg.VaultPath, c, func(store *session.Store) error {
		if err := allowPendingLogin(store, cfg.SessionName, force); err != nil {
			return err
		}
		return store.Put(cfg.SessionName, acc)
	})
}

func loadVaultAccount(accCfg config.AccountConfig) (session.Account, error) {
	cred, err := vaultCredential(accCfg)
	if err != nil {
		return session.Account{}, err
	}
	defer cred.Destroy()
	store, err := session.LoadFile(accCfg.VaultPath, cred)
	if err != nil {
		return session.Account{}, err
	}
	defer store.Destroy()
	return store.Get(accCfg.SessionName)
}

func saveVaultAccount(accCfg config.AccountConfig, acc session.Account) error {
	cred, err := vaultCredential(accCfg)
	if err != nil {
		return err
	}
	defer cred.Destroy()
	return session.UpdateFile(accCfg.VaultPath, cred, func(store *session.Store) error {
		return store.Put(accCfg.SessionName, acc)
	})
}

func dcEndpoint(dc int) (string, error) {
	for _, d := range config.ProductionDCs() {
		if int(d.ID) == dc {
			return net.JoinHostPort(d.Address, strconv.Itoa(int(d.Port))), nil
		}
	}
	return "", fmt.Errorf("unsupported dc %d", dc)
}

func computeAuthKeyID(authKey []byte) [8]byte {
	var id [8]byte
	sum := sha1.Sum(authKey)
	copy(id[:], sum[12:20])
	return id
}

func envOr(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

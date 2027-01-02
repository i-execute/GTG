package supervisor

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/i-execute/GTG-MTProto-template/internal/config"
	"github.com/i-execute/GTG-MTProto-template/internal/observability"
	"github.com/i-execute/GTG-MTProto-template/internal/rich"
	"github.com/i-execute/GTG-MTProto-template/internal/vault"
	"github.com/i-execute/GTG/client"
	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/session"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
)

const maxTrackedChats = 65536

type chatInfo struct {
	Kind       string
	Title      string
	Username   string
	AccessHash int64
}

// ChatSyncFunc receives existing groups/channels discovered during initial
// dialogs warmup so storage layers can persist active chats immediately.
type ChatSyncFunc func(ctx context.Context, accountID string, chatID, accessHash int64, kind, title, username string)

// AccountWorker runs one isolated MTProto userbot inside the shared process.
type AccountWorker struct {
	cfg          config.AccountConfig
	owners       map[int64]struct{}
	log          *slog.Logger
	metrics      *observability.Metrics
	sink         chan<- *Envelope
	entities     *entities.Cache
	onChatSync   ChatSyncFunc
	schemaLoader *schema.Loader

	mu          sync.RWMutex
	managed     *client.Managed
	selfID      int64
	username    string
	displayName string
	prefix      string
	status      AccountStatus
	lastErr     string
	startedAt   time.Time
	updatedAt   time.Time
	chats       map[int64]chatInfo
	events      atomic.Int64
}

func NewAccountWorker(cfg config.AccountConfig, log *slog.Logger, metrics *observability.Metrics, sink chan<- *Envelope) *AccountWorker {
	owners := make(map[int64]struct{}, len(cfg.OwnerIDs))
	for _, id := range cfg.OwnerIDs {
		owners[id] = struct{}{}
	}
	now := time.Now().UTC()
	return &AccountWorker{
		cfg:       cfg,
		owners:    owners,
		log:       log.With("account_id", cfg.ID),
		metrics:   metrics,
		sink:      sink,
		entities:  entities.New(),
		prefix:    cfg.CommandPrefix,
		status:    StatusStarting,
		startedAt: now,
		updatedAt: now,
		chats:     make(map[int64]chatInfo),
	}
}

func (w *AccountWorker) AccountID() string { return w.cfg.ID }

func (w *AccountWorker) SetSchemaLoader(loader *schema.Loader) {
	w.schemaLoader = loader
}

func (w *AccountWorker) CommandPrefix() string {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.prefix
}

func (w *AccountWorker) SetCommandPrefix(prefix string) {
	w.mu.Lock()
	w.prefix = prefix
	w.mu.Unlock()
}

func (w *AccountWorker) SetChatSyncHook(fn ChatSyncFunc) {
	w.onChatSync = fn
}

func (w *AccountWorker) SelfID() int64 {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.selfID
}

func (w *AccountWorker) IsOwner(userID int64) bool {
	if userID == w.SelfID() && userID != 0 {
		return true
	}
	_, ok := w.owners[userID]
	return ok
}

func (w *AccountWorker) Snapshot() AccountSnapshot {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return AccountSnapshot{
		ID:            w.cfg.ID,
		SelfID:        w.selfID,
		Username:      w.username,
		DisplayName:   w.displayName,
		CommandPrefix: w.prefix,
		DC:            w.cfg.DC,
		Status:        w.status,
		LastError:     w.lastErr,
		StartedAt:     w.startedAt,
		UpdatedAt:     w.updatedAt,
		EventsCount:   w.events.Load(),
	}
}

func (w *AccountWorker) ChatMeta(chatID int64) (title, username string, accessHash int64, kind string) {
	w.mu.RLock()
	defer w.mu.RUnlock()
	c := w.chats[chatID]
	return c.Title, c.Username, c.AccessHash, c.Kind
}

func (w *AccountWorker) setState(st AccountStatus, err error) {
	w.mu.Lock()
	w.status = st
	w.updatedAt = time.Now().UTC()
	if err != nil {
		w.lastErr = err.Error()
	} else {
		w.lastErr = ""
	}
	w.mu.Unlock()
	if w.metrics != nil {
		if st == StatusOnline {
			w.metrics.AccountState.WithLabelValues(w.cfg.ID).Set(1)
		} else {
			w.metrics.AccountState.WithLabelValues(w.cfg.ID).Set(0)
		}
	}
}

// Run owns the exclusive vault lock and supervises one userbot connection with
// exponential backoff. Fatal session errors immediately quarantine only this
// account without disturbing sibling accounts in the same process.
func (w *AccountWorker) Run(ctx context.Context) {
	lock, err := vault.Acquire(w.cfg.VaultPath)
	if err != nil {
		w.log.Error("vault lock rejected, quarantining account", "err", err)
		w.setState(StatusQuarantined, err)
		return
	}
	defer func() {
		_ = lock.Release()
	}()

	backoff := time.Second
	const maxBackoff = 60 * time.Second

	for {
		if ctx.Err() != nil {
			w.setState(StatusStopped, nil)
			return
		}
		err := w.runOnce(ctx)
		if ctx.Err() != nil {
			w.setState(StatusStopped, nil)
			return
		}
		if isFatalSessionError(err) {
			w.log.Error("fatal MTProto session error — quarantining account", "err", err)
			w.setState(StatusQuarantined, err)
			if w.metrics != nil {
				w.metrics.ErrorsTotal.WithLabelValues(w.cfg.ID, "quarantine").Inc()
			}
			return
		}

		w.log.Warn("account worker disconnected, scheduling reconnect", "backoff", backoff, "err", err)
		w.setState(StatusReconnecting, err)
		if w.metrics != nil {
			w.metrics.ErrorsTotal.WithLabelValues(w.cfg.ID, "reconnect").Inc()
		}

		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			timer.Stop()
			w.setState(StatusStopped, nil)
			return
		case <-timer.C:
		}
		if backoff < maxBackoff {
			backoff *= 2
			if backoff > maxBackoff {
				backoff = maxBackoff
			}
		}
	}
}

func (w *AccountWorker) runOnce(ctx context.Context) error {
	saved, err := w.loadClientConfig()
	if err != nil {
		return err
	}
	cliCfg := saved.config
	cliCfg.UpdateBuffer = 4096
	cliCfg.SchemaLoader = w.schemaLoader
	if w.cfg.ProxyAddr != "" && w.cfg.ProxySecret != "" {
		sec, err := hex.DecodeString(w.cfg.ProxySecret)
		if err != nil {
			return fmt.Errorf("invalid proxy_secret: %w", err)
		}
		cliCfg.Proxy = &client.ProxyConfig{Address: w.cfg.ProxyAddr, Secret: sec}
	}

	resolver := client.DCMapResolver(saved.dcs, client.Intermediate, saved.test)
	managed, err := client.DialManaged(cliCfg, resolver, client.RetryPolicy{
		MaxAttempts:  5,
		Backoff:      300 * time.Millisecond,
		MaxFloodWait: 30 * time.Second,
	})
	if err != nil {
		return err
	}
	w.mu.Lock()
	w.managed = managed
	w.mu.Unlock()
	defer func() {
		_ = w.saveVaultSalt(managed)
		_ = managed.Close()
		w.mu.Lock()
		w.managed = nil
		w.mu.Unlock()
	}()

	if err := w.loadSelf(ctx, managed); err != nil {
		return err
	}
	if err := w.initUpdatesAndPeers(ctx, managed); err != nil {
		w.log.Warn("initial updates/dialogs warmup failed", "err", err)
	}
	w.setState(StatusOnline, nil)
	w.log.Info("userbot account online", "self_id", w.SelfID(), "dc", cliCfg.DC)

	return runUpdates(ctx, managed, func(uCtx context.Context, res *client.ObjectResult) error {
		if res == nil || res.Object() == nil {
			return nil
		}
		obj := res.Object()
		// Zero-Dynamic fast-path: ingest peers from tlpack.Object directly and skip
		// noisy updates (typing, status, read receipts) with zero map allocations.
		_ = w.entities.IngestObject(obj)
		w.ingestChatsFromObject(obj)
		return w.visitUpdates(obj, func(ev *Envelope) error {
			select {
			case w.sink <- ev:
				w.events.Add(1)
				if w.metrics != nil {
					w.metrics.QueueDepth.Set(float64(len(w.sink)))
				}
				return nil
			case <-uCtx.Done():
				return uCtx.Err()
			}
		})
	})
}

type savedClientConfig struct {
	config client.Config
	dcs    []session.DC
	test   bool
}

func (w *AccountWorker) loadClientConfig() (savedClientConfig, error) {
	cred, err := w.vaultCredential()
	if err != nil {
		return savedClientConfig{}, err
	}
	defer cred.Destroy()

	store, err := session.LoadFile(w.cfg.VaultPath, cred)
	if err != nil {
		return savedClientConfig{}, fmt.Errorf("load vault %s (run cmd/login first): %w", w.cfg.VaultPath, err)
	}
	defer store.Destroy()

	acc, err := store.Get(w.cfg.SessionName)
	if err != nil {
		return savedClientConfig{}, fmt.Errorf("session %q not found in vault: %w", w.cfg.SessionName, err)
	}
	defer acc.Destroy()

	cliCfg, err := client.ConfigFromAccount(acc, w.cfg.APIID, []byte(w.cfg.APIHash))
	if err != nil {
		return savedClientConfig{}, err
	}
	if w.cfg.DeviceModel != "" {
		cliCfg.DeviceModel = w.cfg.DeviceModel
	}
	if w.cfg.SystemVersion != "" {
		cliCfg.SystemVersion = w.cfg.SystemVersion
	}
	if w.cfg.AppVersion != "" {
		cliCfg.AppVersion = w.cfg.AppVersion
	}
	if w.cfg.Language != "" {
		cliCfg.Language = w.cfg.Language
	}
	dcs := append([]session.DC(nil), acc.DCs...)
	if !acc.Test {
		for _, dc := range config.ProductionDCs() {
			found := false
			for _, existing := range dcs {
				if existing.ID == dc.ID {
					found = true
					break
				}
			}
			if !found {
				dcs = append(dcs, dc)
			}
		}
	}
	return savedClientConfig{config: cliCfg, dcs: dcs, test: acc.Test}, nil
}

func (w *AccountWorker) saveVaultSalt(m *client.Managed) error {
	salt, offset, ok := m.SessionState()
	if !ok {
		return nil
	}
	return w.storeTransportState(m.Config(), salt, offset)
}

func (w *AccountWorker) storeTransportState(active client.Config, salt [8]byte, offset int64) error {
	cred, err := w.vaultCredential()
	if err != nil {
		return err
	}
	defer cred.Destroy()
	return session.UpdateFile(w.cfg.VaultPath, cred, func(store *session.Store) error {
		acc, err := store.Get(w.cfg.SessionName)
		if err != nil {
			return err
		}
		defer acc.Destroy()
		if acc.DCID != int32(active.DC) || !bytes.Equal(acc.AuthKey, active.AuthKey) {
			return errors.New("userbot: session changed before transport checkpoint")
		}
		acc.ServerSalt = salt
		acc.TimeOffset = offset
		return store.Put(w.cfg.SessionName, acc)
	})
}

func (w *AccountWorker) vaultCredential() (session.Credential, error) {
	seed := w.cfg.VaultKey
	if seed == "" {
		seed = w.cfg.APIHash
	}
	if strings.TrimSpace(seed) == "" {
		return session.Credential{}, errors.New("vault: configure a storage credential before using this file")
	}
	sum := sha256.Sum256([]byte("gtg-mtproto-template-vault\x00" + seed))
	return session.NewMachineCredential(sum[:], []byte(w.cfg.ID))
}

func (w *AccountWorker) loadSelf(ctx context.Context, m *client.Managed) error {
	val, err := m.Call(ctx, tl.Dynamic{
		Name:   "users.getUsers",
		Fields: map[string]any{"id": []any{tl.Dynamic{Name: "inputUserSelf", Fields: map[string]any{}}}},
	})
	if err != nil {
		return err
	}
	_ = w.entities.Ingest(val)
	items, _ := val.Fields["items"].([]any)
	for _, raw := range items {
		u, ok := raw.(tl.Dynamic)
		if !ok {
			continue
		}
		id, _ := asInt64(u.Fields["id"])
		username, _ := u.Fields["username"].(string)
		firstName, _ := u.Fields["first_name"].(string)
		lastName, _ := u.Fields["last_name"].(string)
		displayName := strings.TrimSpace(firstName + " " + lastName)
		if id != 0 {
			w.mu.Lock()
			w.selfID = id
			w.username = username
			w.displayName = displayName
			w.mu.Unlock()
			return nil
		}
	}
	return errors.New("users.getUsers returned no self user")
}

// initUpdatesAndPeers calls updates.getState (required by Telegram MTProto
// before pushing real-time updates on a connection) and warms entities.Cache
// from recent dialogs so PeerByID succeeds on existing chats/DMs immediately.
func (w *AccountWorker) initUpdatesAndPeers(ctx context.Context, m *client.Managed) error {
	if _, err := m.Call(ctx, tl.Dynamic{Name: "updates.getState", Fields: map[string]any{}}); err != nil {
		return fmt.Errorf("updates.getState: %w", err)
	}
	dialogs, err := m.Call(ctx, tl.Dynamic{
		Name: "messages.getDialogs",
		Fields: map[string]any{
			"flags":       int32(0),
			"offset_date": int32(0),
			"offset_id":   int32(0),
			"offset_peer": tl.Dynamic{Name: "inputPeerEmpty", Fields: map[string]any{}},
			"limit":       int32(100),
			"hash":        int64(0),
		},
	})
	if err != nil {
		return fmt.Errorf("messages.getDialogs: %w", err)
	}
	_ = w.entities.Ingest(dialogs)
	w.ingestChatsFromDynamic(ctx, dialogs)
	return nil
}

func (w *AccountWorker) resolvePeer(chatID int64) (tl.Dynamic, bool) {
	if chatID != 0 && chatID == w.SelfID() {
		return tl.Dynamic{Name: "inputPeerSelf", Fields: map[string]any{}}, true
	}
	return w.entities.PeerByID(chatID)
}

func (w *AccountWorker) resolveInputUser(userID int64) (tl.Dynamic, bool) {
	if userID == 0 {
		return tl.Dynamic{}, false
	}
	if userID == w.SelfID() {
		return tl.Dynamic{Name: "inputUserSelf", Fields: map[string]any{}}, true
	}
	ent, ok := w.entities.GetID(userID)
	if !ok || ent.Kind != entities.User || ent.AccessHash == 0 {
		return tl.Dynamic{}, false
	}
	return tl.Dynamic{
		Name: "inputUser",
		Fields: map[string]any{
			"user_id":     ent.ID,
			"access_hash": ent.AccessHash,
		},
	}, true
}

// upgradeMentionEntities converts read-only messageEntityMentionName entities
// produced by HTML parsing (<a href="tg://user?id=...">) into MTProto's
// sendable inputMessageEntityMentionName#208e68c9 with InputUser.
func (w *AccountWorker) upgradeMentionEntities(ents []any) []any {
	if len(ents) == 0 {
		return ents
	}
	out := make([]any, len(ents))
	for i, raw := range ents {
		ent, ok := raw.(tl.Dynamic)
		if !ok || ent.Name != "messageEntityMentionName" {
			out[i] = raw
			continue
		}
		uid, ok := asInt64(ent.Fields["user_id"])
		if !ok {
			out[i] = raw
			continue
		}
		if iu, ok := w.resolveInputUser(uid); ok {
			out[i] = tl.Dynamic{
				Name: "inputMessageEntityMentionName",
				Fields: map[string]any{
					"offset":  ent.Fields["offset"],
					"length":  ent.Fields["length"],
					"user_id": iu,
				},
			}
			continue
		}
		out[i] = raw
	}
	return out
}

// --- AccountClient methods ---

func (w *AccountWorker) Call(ctx context.Context, req tl.Dynamic) (tl.Dynamic, error) {
	w.mu.RLock()
	m := w.managed
	w.mu.RUnlock()
	if m == nil {
		return tl.Dynamic{}, errors.New("account worker is offline")
	}
	return m.Call(ctx, req)
}

func (w *AccountWorker) SendRichMessage(ctx context.Context, chatID int64, rm *rich.Message) error {
	peer, ok := w.resolvePeer(chatID)
	if !ok {
		return fmt.Errorf("unknown peer %d on account %s", chatID, w.cfg.ID)
	}
	fields := map[string]any{
		"flags":        int32(1 << 23),
		"peer":         peer,
		"message":      "",
		"random_id":    randomInt64(),
		"rich_message": rm.BuildTL(),
	}
	_, err := w.Call(ctx, tl.Dynamic{Name: "messages.sendMessage", Fields: fields})
	if err != nil && strings.Contains(err.Error(), "RICH_MESSAGE_") {
		w.log.Warn("send rich message rejected, falling back to HTML", "err", err)
		if fb := rm.RawFallbackHTML(); fb != "" {
			return w.SendHTML(ctx, chatID, fb)
		}
	}
	return err
}

func (w *AccountWorker) EditRichMessage(ctx context.Context, chatID int64, msgID int32, rm *rich.Message) error {
	peer, ok := w.resolvePeer(chatID)
	if !ok {
		return fmt.Errorf("unknown peer %d on account %s", chatID, w.cfg.ID)
	}
	fields := map[string]any{
		"flags":        int32((1 << 11) | (1 << 23)),
		"peer":         peer,
		"id":           msgID,
		"message":      "",
		"rich_message": rm.BuildTL(),
	}
	_, err := w.Call(ctx, tl.Dynamic{Name: "messages.editMessage", Fields: fields})
	if err != nil && strings.Contains(err.Error(), "RICH_MESSAGE_") {
		w.log.Warn("edit rich message rejected, falling back to HTML", "err", err)
		if fb := rm.RawFallbackHTML(); fb != "" {
			return w.EditHTML(ctx, chatID, msgID, fb)
		}
	}
	return err
}

func (w *AccountWorker) EditHTML(ctx context.Context, chatID int64, msgID int32, htmlText string) error {
	peer, ok := w.resolvePeer(chatID)
	if !ok {
		return fmt.Errorf("unknown peer %d on account %s", chatID, w.cfg.ID)
	}
	text, ents, err := rich.ParseHTML(htmlText)
	if err != nil {
		return err
	}
	ents = w.upgradeMentionEntities(ents)
	flags := int32(1 << 11)
	fields := map[string]any{"peer": peer, "id": msgID, "message": text}
	if len(ents) > 0 {
		flags |= 1 << 3
		fields["entities"] = ents
	}
	fields["flags"] = flags
	_, err = w.Call(ctx, tl.Dynamic{Name: "messages.editMessage", Fields: fields})
	return err
}

func (w *AccountWorker) SendHTML(ctx context.Context, chatID int64, htmlText string) error {
	peer, ok := w.resolvePeer(chatID)
	if !ok {
		return fmt.Errorf("unknown peer %d on account %s", chatID, w.cfg.ID)
	}
	text, ents, err := rich.ParseHTML(htmlText)
	if err != nil {
		return err
	}
	ents = w.upgradeMentionEntities(ents)
	flags := int32(0)
	fields := map[string]any{"peer": peer, "message": text, "random_id": randomInt64()}
	if len(ents) > 0 {
		flags |= 1 << 3
		fields["entities"] = ents
	}
	fields["flags"] = flags
	_, err = w.Call(ctx, tl.Dynamic{Name: "messages.sendMessage", Fields: fields})
	return err
}

// StreamRichDraft pushes a live Layer 236 RichMessage draft update via
// messages.setTyping + inputSendMessageRichMessageDraftAction#a937c7be.
func (w *AccountWorker) StreamRichDraft(ctx context.Context, chatID int64, topMsgID int32, draftID int64, canStop, keepOnStop bool, rm *rich.Message) error {
	peer, ok := w.resolvePeer(chatID)
	if !ok {
		return fmt.Errorf("unknown peer %d on account %s", chatID, w.cfg.ID)
	}
	actionFlags := int32(0)
	actionFields := map[string]any{
		"random_id":    draftID,
		"rich_message": rm.BuildTL(),
	}
	if canStop {
		actionFlags |= 1 << 0
		actionFields["can_stop"] = true
	}
	if keepOnStop {
		actionFlags |= 1 << 1
		actionFields["keep_on_stop"] = true
	}
	actionFields["flags"] = actionFlags

	typingFlags := int32(0)
	typingFields := map[string]any{
		"peer":   peer,
		"action": tl.Dynamic{Name: "inputSendMessageRichMessageDraftAction", Fields: actionFields},
	}
	if topMsgID > 0 {
		typingFlags |= 1 << 0
		typingFields["top_msg_id"] = topMsgID
	}
	typingFields["flags"] = typingFlags
	_, err := w.Call(ctx, tl.Dynamic{Name: "messages.setTyping", Fields: typingFields})
	return err
}

// StreamAIResponse consumes a token stream from Codex/AGY/Gemini, emits
// throttled RichMessage drafts with pageBlockThinking, and sends the finalized
// RichMessage upon completion.
func (w *AccountWorker) StreamAIResponse(ctx context.Context, chatID int64, topMsgID int32, title string, tokens <-chan string) (string, error) {
	draftID := randomInt64()
	var buf strings.Builder
	ticker := time.NewTicker(300 * time.Millisecond)
	defer ticker.Stop()

	dirty := false
	flushDraft := func() {
		if !dirty || buf.Len() == 0 {
			return
		}
		dirty = false
		rm := rich.NewMessage().
			Title(rich.Emoji(rich.Icons.Sparkle), rich.Plain(" "+title)).
			Thinking(rich.Plain("Streaming live response via Layer 236 RichMessage draft...")).
			Paragraph(rich.Plain(buf.String()))
		_ = w.StreamRichDraft(ctx, chatID, topMsgID, draftID, true, true, rm)
	}

	for {
		select {
		case <-ctx.Done():
			goto finalize
		case tok, ok := <-tokens:
			if !ok {
				goto finalize
			}
			buf.WriteString(tok)
			dirty = true
		case <-ticker.C:
			flushDraft()
		}
	}

finalize:
	finalText := strings.TrimSpace(buf.String())
	if finalText == "" {
		finalText = "(empty response)"
	}
	finalRM := rich.NewMessage().
		Title(rich.Emoji(rich.Icons.Sparkle), rich.Plain(" "+title)).
		Paragraph(rich.Plain(finalText)).
		FallbackHTML(fmt.Sprintf("%s <b>%s</b>\n\n%s", rich.Icons.Sparkle.HTML(), title, finalText))
	return finalText, w.SendRichMessage(ctx, chatID, finalRM)
}

func (w *AccountWorker) ingestChatsFromObject(obj *tlpack.Object) {
	if obj == nil {
		return
	}
	chatsVal, ok := obj.Field("chats")
	if !ok {
		return
	}
	items, ok := chatsVal.List()
	if !ok || len(items) == 0 {
		return
	}
	w.mu.Lock()
	if len(w.chats) >= maxTrackedChats {
		clear(w.chats)
	}
	for _, item := range items {
		c, ok := item.Object()
		if !ok || c == nil || c.Plan() == nil {
			continue
		}
		idVal, ok := c.Field("id")
		if !ok {
			continue
		}
		id, ok := idVal.Int64()
		if !ok || id == 0 {
			continue
		}
		var title, username string
		var hash int64
		if v, ok := c.Field("title"); ok {
			title, _ = v.String()
		}
		if v, ok := c.Field("username"); ok {
			username, _ = v.String()
		}
		if v, ok := c.Field("access_hash"); ok {
			hash, _ = v.Int64()
		}
		kind := "group"
		if c.Plan().Name == "channel" {
			if v, ok := c.Field("megagroup"); ok {
				if mega, _ := v.True(); mega {
					kind = "supergroup"
				} else {
					kind = "channel"
				}
			} else {
				kind = "channel"
			}
		}
		w.chats[id] = chatInfo{Kind: kind, Title: title, Username: username, AccessHash: hash}
	}
	w.mu.Unlock()
}

func (w *AccountWorker) ingestChatsFromDynamic(ctx context.Context, val tl.Dynamic) {
	items, _ := val.Fields["chats"].([]any)
	if len(items) == 0 {
		return
	}
	type synced struct {
		id   int64
		info chatInfo
	}
	var discovered []synced
	w.mu.Lock()
	if len(w.chats) >= maxTrackedChats {
		clear(w.chats)
	}
	for _, raw := range items {
		c, ok := raw.(tl.Dynamic)
		if !ok {
			continue
		}
		if c.Name != "chat" && c.Name != "channel" {
			continue
		}
		if left, _ := c.Fields["left"].(bool); left {
			continue
		}
		if deactivated, _ := c.Fields["deactivated"].(bool); deactivated {
			continue
		}
		id, ok := asInt64(c.Fields["id"])
		if !ok || id == 0 {
			continue
		}
		title, _ := c.Fields["title"].(string)
		username, _ := c.Fields["username"].(string)
		hash, _ := asInt64(c.Fields["access_hash"])
		kind := "group"
		if c.Name == "channel" {
			if mega, _ := c.Fields["megagroup"].(bool); mega {
				kind = "supergroup"
			} else {
				kind = "channel"
			}
		}
		info := chatInfo{Kind: kind, Title: title, Username: username, AccessHash: hash}
		w.chats[id] = info
		if title != "" {
			discovered = append(discovered, synced{id: id, info: info})
		}
	}
	w.mu.Unlock()

	if w.onChatSync != nil {
		for _, d := range discovered {
			w.onChatSync(ctx, w.cfg.ID, d.id, d.info.AccessHash, d.info.Kind, d.info.Title, d.info.Username)
		}
	}
}

// visitUpdates walks the decoded container once. Peer lists were already
// ingested above. Only materialize the raw updates that handlers can use.
func (w *AccountWorker) visitUpdates(obj *tlpack.Object, emit func(*Envelope) error) error {
	if obj == nil || obj.Plan() == nil {
		return nil
	}
	switch obj.Plan().Name {
	case "updateShort":
		v, _ := obj.Field("update")
		obj, _ = v.Object()
	case "updates", "updatesCombined":
		v, _ := obj.Field("updates")
		items, _ := v.List()
		for _, item := range items {
			sub, _ := item.Object()
			if ev := w.extractEnvelope(sub); ev != nil {
				if err := emit(ev); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if ev := w.extractEnvelope(obj); ev != nil {
		return emit(ev)
	}
	return nil
}

func (w *AccountWorker) extractEnvelope(obj *tlpack.Object) *Envelope {
	if obj.Plan() == nil {
		return nil
	}
	switch obj.Plan().Name {
	case "updateShortMessage":
		val := tlpack.ObjectToDynamic(obj)
		outFlag, _ := val.Fields["out"].(bool)
		chatID, _ := asInt64(val.Fields["user_id"])
		userID := chatID
		if outFlag {
			userID = w.SelfID()
		}
		msgID, _ := asInt32(val.Fields["id"])
		text, _ := val.Fields["message"].(string)
		return &Envelope{
			AccountID: w.cfg.ID,
			SelfID:    w.SelfID(),
			Kind:      KindMessage,
			UserID:    userID,
			ChatID:    chatID,
			MessageID: msgID,
			Outgoing:  outFlag,
			Text:      text,
			Raw:       val,
			Client:    w,
		}
	case "updateShortChatMessage":
		val := tlpack.ObjectToDynamic(obj)
		outFlag, _ := val.Fields["out"].(bool)
		chatID, _ := asInt64(val.Fields["chat_id"])
		userID, _ := asInt64(val.Fields["from_id"])
		if outFlag && userID == 0 {
			userID = w.SelfID()
		}
		msgID, _ := asInt32(val.Fields["id"])
		text, _ := val.Fields["message"].(string)
		return &Envelope{
			AccountID: w.cfg.ID,
			SelfID:    w.SelfID(),
			Kind:      KindMessage,
			UserID:    userID,
			ChatID:    chatID,
			MessageID: msgID,
			Outgoing:  outFlag,
			Text:      text,
			Raw:       val,
			Client:    w,
		}
	case "updateNewMessage", "updateNewChannelMessage":
		field, _ := obj.Field("message")
		child, ok := field.Object()
		if !ok || child == nil {
			return nil
		}
		msg := tlpack.ObjectToDynamic(child)
		outFlag, _ := msg.Fields["out"].(bool)
		chatID := peerID(msg.Fields["peer_id"])
		userID := peerID(msg.Fields["from_id"])
		if outFlag && userID == 0 {
			userID = w.SelfID()
		}
		if userID == 0 {
			userID = chatID
		}
		msgID, _ := asInt32(msg.Fields["id"])
		text, _ := msg.Fields["message"].(string)
		return &Envelope{
			AccountID: w.cfg.ID,
			SelfID:    w.SelfID(),
			Kind:      KindMessage,
			UserID:    userID,
			ChatID:    chatID,
			MessageID: msgID,
			Outgoing:  outFlag,
			Text:      text,
			Raw:       msg,
			Client:    w,
		}
	case "updateChatParticipant", "updateChannelParticipant":
		val := tlpack.ObjectToDynamic(obj)
		chatID, _ := asInt64(val.Fields["chat_id"])
		if chatID == 0 {
			chatID, _ = asInt64(val.Fields["channel_id"])
		}
		uid, _ := asInt64(val.Fields["user_id"])
		return &Envelope{
			AccountID: w.cfg.ID,
			SelfID:    w.SelfID(),
			Kind:      KindChatMember,
			UserID:    uid,
			ChatID:    chatID,
			Raw:       val,
			Client:    w,
		}
	}
	return nil
}

func isFatalSessionError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	for _, fatal := range []string{"AUTH_KEY_DUPLICATED", "AUTH_KEY_UNREGISTERED", "SESSION_REVOKED", "USER_DEACTIVATED"} {
		if strings.Contains(msg, fatal) {
			return true
		}
	}
	return false
}

func peerID(raw any) int64 {
	p, ok := raw.(tl.Dynamic)
	if !ok {
		return 0
	}
	for _, k := range []string{"user_id", "chat_id", "channel_id"} {
		if v, ok := asInt64(p.Fields[k]); ok && v != 0 {
			return v
		}
	}
	return 0
}

func asInt64(v any) (int64, bool) {
	switch n := v.(type) {
	case int64:
		return n, true
	case int32:
		return int64(n), true
	case int:
		return int64(n), true
	default:
		return 0, false
	}
}

func asInt32(v any) (int32, bool) {
	switch n := v.(type) {
	case int32:
		return n, true
	case int64:
		return int32(n), true
	case int:
		return int32(n), true
	default:
		return 0, false
	}
}

func randomInt64() int64 {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return int64(binary.LittleEndian.Uint64(b[:]))
}

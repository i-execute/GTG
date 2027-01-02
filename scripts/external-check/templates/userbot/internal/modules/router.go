package modules

import (
	"context"
	"fmt"
	"html"
	"log/slog"
	"strings"
	"time"
	"unicode"

	"github.com/i-execute/GTG-MTProto-template/internal/ai"
	"github.com/i-execute/GTG-MTProto-template/internal/broker"
	"github.com/i-execute/GTG-MTProto-template/internal/config"
	"github.com/i-execute/GTG-MTProto-template/internal/domain"
	"github.com/i-execute/GTG-MTProto-template/internal/rich"
	"github.com/i-execute/GTG-MTProto-template/internal/supervisor"
	"github.com/i-execute/GTG/tl"
)

type PoolInspector interface {
	Snapshots() []supervisor.AccountSnapshot
	SetCommandPrefix(accountID, prefix string) error
}

type Router struct {
	log        *slog.Logger
	repo       domain.Repository
	broker     broker.Publisher
	pool       PoolInspector
	cfg        config.Config
	webAppURL  string
	aiRunner   *ai.AgentRunner
	decider    *ai.DecisionClient
	embeddings *ai.GeminiEmbeddings
	vecIndex   *ai.VectorIndex
}

func NewRouter(
	log *slog.Logger,
	repo domain.Repository,
	pub broker.Publisher,
	pool PoolInspector,
	cfg config.Config,
	aiRunner *ai.AgentRunner,
	decider *ai.DecisionClient,
	embeddings *ai.GeminiEmbeddings,
) *Router {
	return &Router{
		log:        log,
		repo:       repo,
		broker:     pub,
		pool:       pool,
		cfg:        cfg,
		webAppURL:  cfg.WebAppPublicURL,
		aiRunner:   aiRunner,
		decider:    decider,
		embeddings: embeddings,
		vecIndex:   ai.NewVectorIndex(10000),
	}
}

func (r *Router) Handle(ctx context.Context, env *supervisor.Envelope) error {
	switch env.Kind {
	case supervisor.KindChatMember:
		return r.handleChatMember(ctx, env)
	case supervisor.KindMessage:
		if action, ok := env.Raw.Fields["action"].(tl.Dynamic); ok {
			return r.handleServiceAction(ctx, env, action)
		}
		return r.handleMessage(ctx, env)
	default:
		return nil
	}
}

func (r *Router) handleMessage(ctx context.Context, env *supervisor.Envelope) error {
	if env.Client == nil {
		return nil
	}
	// Only process commands sent by the account itself or configured owners.
	if !env.Outgoing && !env.Client.IsOwner(env.UserID) {
		return nil
	}
	cmd, args := parseUserbotCommand(env.Text, env.Client.CommandPrefix())
	switch cmd {
	case "start":
		return r.cmdStart(ctx, env, args)
	case "help":
		return r.cmdHelp(ctx, env)
	case "status":
		return r.cmdStatus(ctx, env)
	case "chats":
		return r.cmdChats(ctx, env)
	case "ai":
		return r.cmdAI(ctx, env, args)
	case "decide":
		return r.cmdDecide(ctx, env, args)
	case "embed":
		return r.cmdEmbed(ctx, env, args)
	case "models":
		return r.cmdModels(ctx, env, args)
	case "prefix":
		return r.cmdPrefix(ctx, env, args)
	default:
		return nil
	}
}

func (r *Router) cmdStart(ctx context.Context, env *supervisor.Envelope, _ string) error {
	snaps := r.pool.Snapshots()
	online := 0
	for _, s := range snaps {
		if s.Status == supervisor.StatusOnline {
			online++
		}
	}
	stats, _ := r.repo.Stats(ctx)

	rm := rich.NewMessage().
		Title(rich.Emoji(rich.Icons.Sparkle), rich.Plain(" GTG Multi-Userbot Runtime")).
		Paragraph(
			rich.Emoji(rich.Icons.Account),
			rich.Plain(" Active account: "),
			rich.Code(rich.Plain(env.AccountID)),
			rich.Plain(fmt.Sprintf(" (pool: %d/%d online)", online, len(snaps))),
		).
		List(
			rich.Concat(rich.Emoji(rich.Icons.Group), rich.Plain(fmt.Sprintf(" Tracked active chats: %d", stats.ActiveChats))),
			rich.Concat(rich.Emoji(rich.Icons.Rocket), rich.Plain(" Native Layer 236 InputRichMessage + Premium Emoji")),
			rich.Concat(rich.Emoji(rich.Icons.Shield), rich.Plain(" Isolated per-account quarantine + vault file lock")),
		).
		Blockquote(
			true,
			rich.Plain("Mini App Ops Panel"),
			rich.Plain("Open control panel: "),
			rich.Code(rich.Plain(r.webAppURL)),
		).
		FallbackHTML(fmt.Sprintf(
			"%s <b>GTG Multi-Userbot Runtime</b>\n%s Account: <code>%s</code> (%d/%d online)\n%s Active chats in DB: <b>%d</b>",
			rich.Icons.Sparkle.HTML(), rich.Icons.Account.HTML(), env.AccountID, online, len(snaps), rich.Icons.Group.HTML(), stats.ActiveChats,
		))

	return r.replyOrEditRich(ctx, env, rm)
}

func (r *Router) cmdHelp(ctx context.Context, env *supervisor.Envelope) error {
	p := formatCommandLead(env.Client.CommandPrefix())
	rm := rich.NewMessage().
		Title(rich.Emoji(rich.Icons.Terminal), rich.Plain(" Userbot Commands")).
		List(
			rich.Concat(rich.Code(rich.Plain(p+"start")), rich.Plain(" — Pool summary, RichMessage & Mini App URL")),
			rich.Concat(rich.Code(rich.Plain(p+"help")), rich.Plain(" — Command guide with Premium Emoji")),
			rich.Concat(rich.Code(rich.Plain(p+"status")), rich.Plain(" — Live status of all userbots in this process")),
			rich.Concat(rich.Code(rich.Plain(p+"prefix")), rich.Plain(" — Show or change account prefixes (.<prefix> <cmd>)")),
			rich.Concat(rich.Code(rich.Plain(p+"chats")), rich.Plain(" — Active groups stored in DB for this account")),
			rich.Concat(rich.Code(rich.Plain(p+"ai")), rich.Plain(" — Stream Codex/AGY OAuth (isolated per-account HOME)")),
			rich.Concat(rich.Code(rich.Plain(p+"decide")), rich.Plain(" — Calibrated Jev/Luna/Gemini/Laya decision table")),
			rich.Concat(rich.Code(rich.Plain(p+"embed")), rich.Plain(" — Gemini Embeddings index + cosine search")),
			rich.Concat(rich.Code(rich.Plain(p+"models")), rich.Plain(" — Discover live Codex & AGY CLI models")),
		).
		CodeBlock("text", fmt.Sprintf("%sstart   # also accepts /start on primary\n%shelp\n%sstatus\n%sprefix [account_id] <new_prefix>\n%schats\n%sai [codex|agy] <prompt>\n%smodels [codex|agy|all] [refresh]\n%sdecide <text>\n%sembed <add|search> <text>", p, p, p, p, p, p, p, p, p)).
		FallbackHTML(fmt.Sprintf(
			"%s <b>Userbot Commands</b>\n• <code>%sstart</code> — Pool summary\n• <code>%shelp</code> — This guide\n• <code>%sstatus</code> — All accounts health\n• <code>%sprefix</code> — Show/set account prefixes\n• <code>%schats</code> — Tracked groups\n• <code>%sai</code> — Codex/AGY OAuth stream\n• <code>%smodels</code> — Live Codex/AGY models\n• <code>%sdecide</code> — Calibrated decision\n• <code>%sembed</code> — Gemini Embeddings",
			rich.Icons.Terminal.HTML(), html.EscapeString(p), html.EscapeString(p), html.EscapeString(p), html.EscapeString(p), html.EscapeString(p), html.EscapeString(p), html.EscapeString(p), html.EscapeString(p), html.EscapeString(p),
		))

	return r.replyOrEditRich(ctx, env, rm)
}

func (r *Router) cmdStatus(ctx context.Context, env *supervisor.Envelope) error {
	snaps := r.pool.Snapshots()
	items := make([]tl.Dynamic, 0, len(snaps))
	var fb strings.Builder
	fb.WriteString(rich.Icons.Shield.HTML() + " <b>Multi-Account Pool Status</b>\n")
	for _, s := range snaps {
		icon := rich.Icons.Check
		if s.Status != supervisor.StatusOnline {
			icon = rich.Icons.Warning
		}
		mentionRich, mentionHTML := formatAccountMention(s)
		suffix := ""
		if s.ID == "primary" {
			suffix = "(primary)"
		}
		pref := s.CommandPrefix
		if pref == "" {
			pref = "."
		}
		tail := fmt.Sprintf("%s — %s (dc%d, prefix=%s, events=%d)", suffix, s.Status, s.DC, pref, s.EventsCount)
		items = append(items, rich.Concat(rich.Emoji(icon), rich.Plain(" "), mentionRich, rich.Plain(tail)))
		fb.WriteString(fmt.Sprintf("\n• %s%s — <b>%s</b> (dc%d, prefix=<code>%s</code>, events=%d)",
			mentionHTML, suffix, s.Status, s.DC, html.EscapeString(pref), s.EventsCount))
	}
	const prefixCmd = ".prefix [account_id] <new_prefix>"
	fb.WriteString("\n\n<blockquote><code>" + html.EscapeString(prefixCmd) + "</code></blockquote>")
	rm := rich.NewMessage().
		Title(rich.Emoji(rich.Icons.Shield), rich.Plain(" Multi-Account Pool Status")).
		List(items...).
		Blockquote(false, rich.Plain("Prefix"), rich.Code(rich.Plain(prefixCmd))).
		FallbackHTML(fb.String())
	return r.replyOrEditRich(ctx, env, rm)
}

func formatAccountMention(s supervisor.AccountSnapshot) (tl.Dynamic, string) {
	label := strings.TrimSpace(s.DisplayName)
	if label == "" && s.Username != "" {
		label = "@" + strings.TrimPrefix(strings.TrimSpace(s.Username), "@")
	}
	if label == "" {
		label = s.ID
	}
	if s.SelfID != 0 {
		href := fmt.Sprintf("tg://openmessage?user_id=%d", s.SelfID)
		return rich.URL(rich.Plain(label), href), fmt.Sprintf(`<a href="%s">%s</a>`, href, html.EscapeString(label))
	}
	return rich.Plain(label), "<code>" + html.EscapeString(label) + "</code>"
}

func (r *Router) cmdChats(ctx context.Context, env *supervisor.Envelope) error {
	chats, err := r.repo.ListActiveChats(ctx, env.AccountID, 15)
	if err != nil {
		return err
	}
	if len(chats) == 0 {
		return env.Client.SendHTML(ctx, env.ChatID, rich.Icons.Group.HTML()+" No active groups recorded yet for <code>"+env.AccountID+"</code>.")
	}
	items := make([]tl.Dynamic, 0, len(chats))
	for _, c := range chats {
		items = append(items, rich.Concat(
			rich.Code(rich.Plain(fmt.Sprintf("%d", c.ChatID))),
			rich.Plain(fmt.Sprintf(" · %s (%s)", c.Title, c.Kind)),
		))
	}
	rm := rich.NewMessage().
		Title(rich.Emoji(rich.Icons.Group), rich.Plain(" Active Chats ("+env.AccountID+")")).
		List(items...).
		FallbackHTML(fmt.Sprintf("%s <b>Active Chats (%s)</b>: %d recorded", rich.Icons.Group.HTML(), env.AccountID, len(chats)))
	return r.replyOrEditRich(ctx, env, rm)
}

func (r *Router) handleChatMember(ctx context.Context, env *supervisor.Envelope) error {
	if env.SelfID != 0 && env.UserID != env.SelfID {
		return nil
	}
	newPart, hasNew := env.Raw.Fields["new_participant"].(tl.Dynamic)
	if !hasNew || newPart.Name == "channelParticipantLeft" || newPart.Name == "channelParticipantBanned" {
		status := domain.ChatStatusLeft
		if hasNew && newPart.Name == "channelParticipantBanned" {
			status = domain.ChatStatusKicked
		}
		if err := r.repo.SetChatStatus(ctx, env.AccountID, env.ChatID, status); err != nil {
			return err
		}
		_ = r.broker.Publish(ctx, domain.AuditEvent{
			Type:      "userbot.chat.left",
			AccountID: env.AccountID,
			ChatID:    env.ChatID,
			Payload:   map[string]any{"status": status},
			Timestamp: time.Now().UTC(),
		})
		return nil
	}
	return r.recordJoinedChat(ctx, env)
}

func (r *Router) handleServiceAction(ctx context.Context, env *supervisor.Envelope, action tl.Dynamic) error {
	switch action.Name {
	case "messageActionChatAddUser":
		users, _ := action.Fields["users"].([]any)
		for _, raw := range users {
			if uid, ok := asInt64(raw); ok && uid == env.SelfID {
				return r.recordJoinedChat(ctx, env)
			}
		}
	case "messageActionChatJoinedByLink":
		if env.UserID == env.SelfID {
			return r.recordJoinedChat(ctx, env)
		}
	}
	return nil
}

func (r *Router) recordJoinedChat(ctx context.Context, env *supervisor.Envelope) error {
	title, username, hash, kindStr := env.Client.ChatMeta(env.ChatID)
	kind := domain.ChatKind(kindStr)
	if kind == "" {
		kind = domain.ChatGroup
	}
	chat := domain.Chat{
		AccountID:  env.AccountID,
		ChatID:     env.ChatID,
		AccessHash: hash,
		Kind:       kind,
		Title:      title,
		Username:   username,
		Status:     domain.ChatStatusActive,
		AddedBy:    env.UserID,
	}
	if err := r.repo.UpsertChat(ctx, chat); err != nil {
		return err
	}
	_ = r.broker.Publish(ctx, domain.AuditEvent{
		Type:      "userbot.chat.joined",
		AccountID: env.AccountID,
		ChatID:    env.ChatID,
		Payload:   map[string]any{"title": title, "kind": kind},
		Timestamp: time.Now().UTC(),
	})
	r.log.Info("userbot joined chat, saved to DB", "account_id", env.AccountID, "chat_id", env.ChatID, "title", title)
	return nil
}

func (r *Router) replyOrEditRich(ctx context.Context, env *supervisor.Envelope, rm *rich.Message) error {
	if env.Outgoing && env.MessageID != 0 {
		if err := env.Client.EditRichMessage(ctx, env.ChatID, env.MessageID, rm); err == nil {
			return nil
		}
	}
	return env.Client.SendRichMessage(ctx, env.ChatID, rm)
}

func (r *Router) cmdPrefix(ctx context.Context, env *supervisor.Envelope, args string) error {
	fields := strings.Fields(strings.TrimSpace(args))
	if len(fields) == 0 {
		snaps := r.pool.Snapshots()
		items := make([]tl.Dynamic, 0, len(snaps))
		var fb strings.Builder
		fb.WriteString(rich.Icons.Terminal.HTML() + " <b>Account Prefixes</b>\n")
		for _, s := range snaps {
			mentionRich, mentionHTML := formatAccountMention(s)
			suffix := ""
			if s.ID == "primary" {
				suffix = "(primary)"
			}
			ex := formatCommandLead(s.CommandPrefix) + "status"
			items = append(items, rich.Concat(
				mentionRich,
				rich.Plain(suffix+" ("+s.ID+"): "),
				rich.Code(rich.Plain(s.CommandPrefix)),
				rich.Plain(" → "),
				rich.Code(rich.Plain(ex)),
			))
			fb.WriteString(fmt.Sprintf("\n• %s%s (<code>%s</code>): <code>%s</code> → <code>%s</code>",
				mentionHTML, suffix, html.EscapeString(s.ID), html.EscapeString(s.CommandPrefix), html.EscapeString(ex)))
		}
		fb.WriteString("\n\nUsage: <code>.prefix [account_id] &lt;new_prefix&gt;</code>")
		rm := rich.NewMessage().
			Title(rich.Emoji(rich.Icons.Terminal), rich.Plain(" Account Prefixes")).
			List(items...).
			Paragraph(rich.Plain("Usage: "), rich.Code(rich.Plain(".prefix [account_id] <new_prefix>"))).
			FallbackHTML(fb.String())
		return r.replyOrEditRich(ctx, env, rm)
	}

	targetID := env.AccountID
	newPrefix := fields[0]
	if len(fields) >= 2 {
		targetID = fields[0]
		newPrefix = fields[1]
	}
	if len(newPrefix) == 0 || len(newPrefix) > 16 || strings.ContainsAny(newPrefix, " \t\r\n\"'") {
		return env.Client.SendHTML(ctx, env.ChatID, rich.Icons.Warning.HTML()+" Invalid prefix (1..16 chars, no whitespace or quotes).")
	}
	if err := r.pool.SetCommandPrefix(targetID, newPrefix); err != nil {
		return env.Client.SendHTML(ctx, env.ChatID, fmt.Sprintf("%s %s", rich.Icons.Warning.HTML(), html.EscapeString(err.Error())))
	}
	persistNote := "saved to accounts.yaml"
	if r.cfg.AccountsPath != "" {
		if err := config.UpdateAccountPrefix(r.cfg.AccountsPath, targetID, newPrefix); err != nil {
			r.log.Warn("persist command_prefix failed", "account_id", targetID, "err", err)
			persistNote = "updated in memory (disk save failed: " + err.Error() + ")"
		}
	}
	ex := formatCommandLead(newPrefix) + "status"
	rm := rich.NewMessage().
		Title(rich.Emoji(rich.Icons.Check), rich.Plain(" Prefix Updated")).
		Paragraph(
			rich.Plain("Account "), rich.Code(rich.Plain(targetID)),
			rich.Plain(" → prefix "), rich.Code(rich.Plain(newPrefix)),
			rich.Plain(" (example: "), rich.Code(rich.Plain(ex)),
			rich.Plain(") · "+persistNote),
		).
		FallbackHTML(fmt.Sprintf("%s Account <code>%s</code> prefix → <code>%s</code> (example: <code>%s</code>, %s)",
			rich.Icons.Check.HTML(), html.EscapeString(targetID), html.EscapeString(newPrefix), html.EscapeString(ex), html.EscapeString(persistNote)))
	return r.replyOrEditRich(ctx, env, rm)
}

func formatCommandLead(prefix string) string {
	if prefix == "" || prefix == "." {
		return "."
	}
	return "." + prefix + " "
}

func parseUserbotCommand(text, prefix string) (string, string) {
	text = strings.TrimSpace(text)
	if text == "" || prefix == "" {
		return "", ""
	}
	var trimmed string
	switch {
	// Targeted dot-prefix syntax: ".<prefix> <cmd> [args]" (e.g. ".a2 status", ".! status")
	case prefix != "." && len(text) > 1+len(prefix) && text[0] == '.' && strings.EqualFold(text[1:1+len(prefix)], prefix):
		rest := text[1+len(prefix):]
		if rest == "" {
			return "", ""
		}
		if strings.ContainsRune(" \t\r\n", rune(rest[0])) {
			trimmed = strings.TrimSpace(rest)
		} else if isSymbolPrefix(prefix) {
			trimmed = strings.TrimSpace(rest)
		} else {
			return "", ""
		}
	// Primary dot prefix: ".status" or ". status", plus "/cmd"
	case prefix == "." && strings.HasPrefix(text, "."):
		trimmed = strings.TrimSpace(strings.TrimPrefix(text, "."))
	case prefix == "." && strings.HasPrefix(text, "/"):
		trimmed = strings.TrimSpace(strings.TrimPrefix(text, "/"))
	// Direct non-alphanumeric symbol prefix: "!status" or "! status"
	case prefix != "." && isSymbolPrefix(prefix) && strings.HasPrefix(text, prefix):
		trimmed = strings.TrimSpace(strings.TrimPrefix(text, prefix))
	default:
		return "", ""
	}
	if trimmed == "" {
		return "", ""
	}
	head, args := trimmed, ""
	if i := strings.IndexAny(head, " \t\r\n"); i >= 0 {
		head, args = head[:i], head[i+1:]
	}
	return strings.ToLower(strings.TrimSpace(head)), strings.TrimSpace(args)
}

func isSymbolPrefix(prefix string) bool {
	if prefix == "" {
		return false
	}
	for _, r := range prefix {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return false
		}
	}
	return true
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

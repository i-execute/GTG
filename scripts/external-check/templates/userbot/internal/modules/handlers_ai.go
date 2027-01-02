package modules

import (
	"context"
	"fmt"
	"html"
	"strings"
	"time"

	"github.com/i-execute/GTG-MTProto-template/internal/ai"
	"github.com/i-execute/GTG-MTProto-template/internal/rich"
	"github.com/i-execute/GTG-MTProto-template/internal/supervisor"
)

// cmdAI runs Codex OAuth or AGY OAuth inside an isolated per-(account_id, chat_id)
// HOME directory so multiple userbots in one process never mix OAuth chats,
// streaming live output through Layer 236 RichMessage drafts.
// Usage: .ai [codex|agy] <prompt>
func (r *Router) cmdAI(ctx context.Context, env *supervisor.Envelope, args string) error {
	args = strings.TrimSpace(args)
	if args == "" {
		return env.Client.SendHTML(ctx, env.ChatID, rich.Icons.Sparkle.HTML()+" Usage: <code>.ai [codex|agy] &lt;prompt&gt;</code>")
	}
	if r.aiRunner == nil {
		return env.Client.SendHTML(ctx, env.ChatID, rich.Icons.Warning.HTML()+" AI runner is disabled.")
	}

	backend := r.cfg.AIDefaultBackend
	prompt := args
	lower := strings.ToLower(args)
	if strings.HasPrefix(lower, "codex ") {
		backend = "codex"
		prompt = strings.TrimSpace(args[len("codex "):])
	} else if strings.HasPrefix(lower, "agy ") {
		backend = "agy"
		prompt = strings.TrimSpace(args[len("agy "):])
	}

	profile := fmt.Sprintf("%s_chat_%d", env.AccountID, env.ChatID)
	var (
		stream <-chan string
		err    error
		title  string
	)
	switch backend {
	case "agy":
		title = fmt.Sprintf("AGY OAuth (%s)", env.AccountID)
		stream, err = r.aiRunner.StreamAGY(ctx, profile, prompt, nil)
	default:
		title = fmt.Sprintf("Codex OAuth (%s)", env.AccountID)
		stream, err = r.aiRunner.StreamCodex(ctx, profile, prompt)
	}
	if err != nil {
		return env.Client.SendHTML(ctx, env.ChatID, fmt.Sprintf("%s <b>%s unavailable:</b> <code>%s</code>", rich.Icons.Warning.HTML(), title, err.Error()))
	}

	_, err = env.Client.StreamAIResponse(ctx, env.ChatID, 0, title, stream)
	return err
}

// cmdDecide classifies arbitrary text with the configured calibrated decision
// provider (Luna / Jev / Gemini / Laya) and renders a Layer 236 pageBlockTable.
func (r *Router) cmdDecide(ctx context.Context, env *supervisor.Envelope, text string) error {
	text = strings.TrimSpace(text)
	if text == "" {
		return env.Client.SendHTML(ctx, env.ChatID, rich.Icons.Terminal.HTML()+" Usage: <code>.decide &lt;text&gt;</code>")
	}
	if r.decider == nil || !r.decider.Enabled() {
		return env.Client.SendHTML(ctx, env.ChatID, rich.Icons.Warning.HTML()+" Decision provider is off (set <code>AI_DECISION_PROVIDER=luna|jev|gemini|laya</code>).")
	}

	ans, err := r.decider.Ask(ctx, "userbot_decide", text, []ai.Question{
		{
			Type:         "choice",
			Name:         "intent",
			Instructions: "Classify message intent.",
			Choices: []ai.ChoiceOption{
				{Value: "question", Description: "Information request"},
				{Value: "task", Description: "Action or automation request"},
				{Value: "noise", Description: "Spam or irrelevant message"},
			},
		},
		{
			Type:         "predicate",
			Name:         "urgent",
			Instructions: "Is this message urgent?",
		},
	})
	if err != nil {
		return env.Client.SendHTML(ctx, env.ChatID, fmt.Sprintf("%s Decision failed (fail-open): <code>%s</code>", rich.Icons.Warning.HTML(), err.Error()))
	}

	rm := rich.NewMessage().
		Title(rich.Emoji(rich.Icons.Sparkle), rich.Plain(" Calibrated Decision")).
		Table("Judgment", true, true, true, [][]rich.TableCell{
			{{Text: rich.Bold(rich.Plain("Metric")), Header: true}, {Text: rich.Bold(rich.Plain("Value")), Header: true}},
			{{Text: rich.Plain("Account")}, {Text: rich.Code(rich.Plain(env.AccountID))}},
			{{Text: rich.Plain("Provider")}, {Text: rich.Code(rich.Plain(r.cfg.AIDecisionProvider))}},
			{{Text: rich.Plain("Intent")}, {Text: rich.Bold(rich.Plain(ans["intent"].Choice))}},
			{{Text: rich.Plain("Urgent p")}, {Text: rich.Code(rich.Plain(fmt.Sprintf("%.2f", ans["urgent"].Probability)))}},
		}).
		FallbackHTML(fmt.Sprintf("%s <b>Decision (%s)</b>: intent=<code>%s</code>, urgent=%.2f",
			rich.Icons.Sparkle.HTML(), r.cfg.AIDecisionProvider, ans["intent"].Choice, ans["urgent"].Probability))

	return r.replyOrEditRich(ctx, env, rm)
}

// cmdEmbed demonstrates Gemini Embeddings (gemini-embedding-001) + bounded
// in-memory cosine VectorIndex.
// Usage: .embed add <note>  |  .embed search <query>
func (r *Router) cmdEmbed(ctx context.Context, env *supervisor.Envelope, args string) error {
	args = strings.TrimSpace(args)
	if r.embeddings == nil || !r.embeddings.Enabled() {
		return env.Client.SendHTML(ctx, env.ChatID, rich.Icons.Warning.HTML()+" Set <code>GEMINI_API_KEY</code> to enable Gemini Embeddings.")
	}
	parts := strings.SplitN(args, " ", 2)
	if len(parts) < 2 {
		return env.Client.SendHTML(ctx, env.ChatID, rich.Icons.Terminal.HTML()+" Usage: <code>.embed add &lt;note&gt;</code> or <code>.embed search &lt;query&gt;</code>")
	}
	sub := strings.ToLower(strings.TrimSpace(parts[0]))
	body := strings.TrimSpace(parts[1])

	switch sub {
	case "add":
		vec, err := r.embeddings.Embed(ctx, body, ai.TaskRetrievalDocument)
		if err != nil {
			return env.Client.SendHTML(ctx, env.ChatID, fmt.Sprintf("%s Embed error: <code>%s</code>", rich.Icons.Warning.HTML(), err.Error()))
		}
		id := fmt.Sprintf("%s:%d:%d", env.AccountID, env.ChatID, time.Now().UnixNano())
		r.vecIndex.Upsert(ai.VectorDoc{ID: id, Text: body, Vector: vec})
		return env.Client.SendHTML(ctx, env.ChatID, fmt.Sprintf("%s Indexed vector (<code>%d</code> dims, total=<code>%d</code>).", rich.Icons.Check.HTML(), len(vec), r.vecIndex.Len()))

	case "search":
		vec, err := r.embeddings.Embed(ctx, body, ai.TaskRetrievalQuery)
		if err != nil {
			return env.Client.SendHTML(ctx, env.ChatID, fmt.Sprintf("%s Embed error: <code>%s</code>", rich.Icons.Warning.HTML(), err.Error()))
		}
		hits := r.vecIndex.SearchTopK(vec, 3)
		if len(hits) == 0 {
			return env.Client.SendHTML(ctx, env.ChatID, rich.Icons.Warning.HTML()+" Vector index is empty. Add notes with <code>.embed add &lt;text&gt;</code>.")
		}
		rows := [][]rich.TableCell{
			{{Text: rich.Bold(rich.Plain("Score")), Header: true}, {Text: rich.Bold(rich.Plain("Snippet")), Header: true}},
		}
		for _, h := range hits {
			snippet := h.Text
			if len(snippet) > 64 {
				snippet = snippet[:64] + "..."
			}
			rows = append(rows, []rich.TableCell{
				{Text: rich.Code(rich.Plain(fmt.Sprintf("%.3f", h.Score)))},
				{Text: rich.Plain(snippet)},
			})
		}
		rm := rich.NewMessage().
			Title(rich.Emoji(rich.Icons.Sparkle), rich.Plain(" Semantic Search (Gemini Embeddings)")).
			Table("Top Matches", true, true, true, rows).
			FallbackHTML(fmt.Sprintf("%s Top hit (%.3f): %s", rich.Icons.Sparkle.HTML(), hits[0].Score, hits[0].Text))
		return r.replyOrEditRich(ctx, env, rm)

	default:
		return env.Client.SendHTML(ctx, env.ChatID, rich.Icons.Terminal.HTML()+" Usage: <code>.embed add &lt;note&gt;</code> or <code>.embed search &lt;query&gt;</code>")
	}
}

// cmdModels discovers live available models from Codex CLI and Antigravity (agy) CLI.
// Usage: .models [codex|agy|all] [refresh]
func (r *Router) cmdModels(ctx context.Context, env *supervisor.Envelope, args string) error {
	if r.aiRunner == nil {
		return env.Client.SendHTML(ctx, env.ChatID, rich.Icons.Warning.HTML()+" AI runner is disabled.")
	}
	provider := "all"
	refresh := false
	for _, tok := range strings.Fields(strings.ToLower(args)) {
		switch tok {
		case "codex", "agy", "all":
			provider = tok
		case "refresh", "reload":
			refresh = true
		}
	}
	models, err := r.aiRunner.ListModels(ctx, provider, refresh)
	if err != nil {
		return env.Client.SendHTML(ctx, env.ChatID, fmt.Sprintf("%s Model discovery error: <code>%s</code>", rich.Icons.Warning.HTML(), err.Error()))
	}
	rows := [][]rich.TableCell{
		{{Text: rich.Bold(rich.Plain("Provider")), Header: true}, {Text: rich.Bold(rich.Plain("Model ID")), Header: true}},
	}
	limit := len(models)
	if limit > 20 {
		limit = 20
	}
	for _, m := range models[:limit] {
		rows = append(rows, []rich.TableCell{
			{Text: rich.Plain(m.Provider)},
			{Text: rich.Code(rich.Plain(m.ID))},
		})
	}
	var fb strings.Builder
	fb.WriteString(fmt.Sprintf("%s <b>Live CLI Models (%d)</b>\nDefaults: Codex=<code>%s</code> · AGY=<code>%s</code>",
		rich.Icons.Sparkle.HTML(), len(models), html.EscapeString(r.aiRunner.DefaultCodexModel()), html.EscapeString(r.aiRunner.DefaultAGYModel())))
	for _, m := range models[:limit] {
		fb.WriteString(fmt.Sprintf("\n• <b>%s</b>: <code>%s</code>", html.EscapeString(m.Provider), html.EscapeString(m.ID)))
	}
	rm := rich.NewMessage().
		Title(rich.Emoji(rich.Icons.Sparkle), rich.Plain(" Live CLI Models")).
		Paragraph(
			rich.Plain("Defaults: Codex="), rich.Code(rich.Plain(r.aiRunner.DefaultCodexModel())),
			rich.Plain(" · AGY="), rich.Code(rich.Plain(r.aiRunner.DefaultAGYModel())),
		).
		Table(fmt.Sprintf("Discovered (%d)", len(models)), true, true, true, rows).
		FallbackHTML(fb.String())
	return r.replyOrEditRich(ctx, env, rm)
}

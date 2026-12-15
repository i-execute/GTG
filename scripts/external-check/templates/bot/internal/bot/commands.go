package bot

import (
	"context"

	"github.com/i-execute/GTG/tl"
)

type botCmd struct {
	Command     string
	Description string
	Ephemeral   bool
}

// RegisterCommands configures scoped Telegram bot commands over MTProto
// (bots.setBotCommands#517165a) including Bot API 10.2 ephemeral group commands.
func (e *Engine) RegisterCommands(ctx context.Context) error {
	scopes := []struct {
		scope tl.Dynamic
		cmds  []botCmd
	}{
		{
			scope: tl.Dynamic{Name: "botCommandScopeDefault", Fields: map[string]any{}},
			cmds: []botCmd{
				{Command: "start", Description: "Open main menu with RichMessage & Mini App"},
				{Command: "help", Description: "Show features, inline commands & stats"},
				{Command: "lang", Description: "Choose interface language"},
			},
		},
		{
			scope: tl.Dynamic{Name: "botCommandScopeUsers", Fields: map[string]any{}},
			cmds: []botCmd{
				{Command: "start", Description: "Launch Firefly home & Mini App"},
				{Command: "help", Description: "Guide, RichMessage & inline commands"},
				{Command: "lang", Description: "Switch your global interface language"},
				{Command: "miniapp", Description: "Open Telegram Mini App dashboard"},
				{Command: "ai", Description: "Stream AI answer (Codex/AGY isolated OAuth)"},
				{Command: "models", Description: "Discover live Codex & AGY CLI models"},
				{Command: "decide", Description: "Run Luna/Jev/Gemini calibrated decision"},
				{Command: "guest", Description: "Inline & Guest Mode status and setup"},
				{Command: "checklist", Description: "Send Bot API 9.1 interactive checklist"},
			},
		},
		{
			scope: tl.Dynamic{Name: "botCommandScopeChats", Fields: map[string]any{}},
			cmds: []botCmd{
				{Command: "help", Description: "Bot capabilities in this group", Ephemeral: true},
				{Command: "ephemeral", Description: "Private reply visible only to you", Ephemeral: true},
				{Command: "chatinfo", Description: "Show saved group record from DB"},
				{Command: "checklist", Description: "Create interactive group checklist"},
				{Command: "ai", Description: "Stream AI answer (Codex/AGY)"},
				{Command: "models", Description: "Discover live Codex & AGY models"},
				{Command: "decide", Description: "Run calibrated AI decision"},
				{Command: "guest", Description: "Inline & Guest Mode status"},
			},
		},
		{
			scope: tl.Dynamic{Name: "botCommandScopeChatAdmins", Fields: map[string]any{}},
			cmds: []botCmd{
				{Command: "help", Description: "Admin help & inline commands", Ephemeral: true},
				{Command: "ephemeral", Description: "Private reply visible only to you", Ephemeral: true},
				{Command: "chatinfo", Description: "Group registration status in DB"},
				{Command: "checklist", Description: "Create interactive group checklist"},
				{Command: "ai", Description: "Stream AI answer (Codex/AGY)"},
				{Command: "models", Description: "Discover live Codex & AGY models"},
				{Command: "decide", Description: "Run calibrated AI decision"},
				{Command: "guest", Description: "Inline & Guest Mode status"},
			},
		},
	}

	for _, sc := range scopes {
		tlCmds := make([]any, 0, len(sc.cmds))
		for _, c := range sc.cmds {
			flags := int32(0)
			fields := map[string]any{
				"command":     c.Command,
				"description": c.Description,
			}
			if c.Ephemeral {
				flags |= 1 << 0
				fields["ephemeral"] = true
			}
			fields["flags"] = flags
			tlCmds = append(tlCmds, tl.Dynamic{Name: "botCommand", Fields: fields})
		}
		if _, err := e.managed.Call(ctx, tl.Dynamic{
			Name: "bots.setBotCommands",
			Fields: map[string]any{
				"scope":     sc.scope,
				"lang_code": "",
				"commands":  tlCmds,
			},
		}); err != nil {
			return err
		}
	}
	return nil
}

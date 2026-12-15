# AGENTS.md — GTG Multi-Account MTProto Userbot Template Guidelines

This template is designed for AI agents building high-throughput multi-account Telegram MTProto 2.0 userbots on `github.com/i-execute/GTG` (Layer 236).

## 1. Visual Theme: Minimalist White Adaptive Icons

- **Default look**: clean white minimalist UI using Telegram's adaptive `tgiosicons` pack (`text_color: true`), which adapts cleanly to dark and light Telegram themes.
- **Built-in verified white icons**: use `rich.Icons.*` (`Sparkle`, `Rocket`, `Telegram`, `Shield`, `Terminal`, `Command`, `WebApp`, `Link`, `Search`, `Group`, `Check`, `Warning`, `Close`, `Delete`, `Account`, `Settings`, `Refresh`, `Back`, `Wallet`, `TON`, `List`, `Copy`, `Edit`, `Info`, `Help`, `Bot`, `Chat`, `Lock`).
- **Semantic emoji selection across 1,748 described icons**:
  - In Go code, call `rich.PickWhite("обновить")` / `rich.PickWhite("настройки")` (prefers white adaptive icons by default) or `rich.PickSemantic("github", "SocialEmojis")` for colored brand/crypto/game packs.
  - From the terminal, query the embedded catalog directly instead of guessing IDs:
    ```bash
    go run ./cmd/emoji-pick "статус" "чаты" "поиск" "безопасность"
    go run ./cmd/emoji-pick -color -pack Crypto_Emoji,SocialEmojis "ton" "github"
    ```
- **Never invent or guess `custom_emoji_id` numbers.**

## 2. Multi-Account & Layer 236 MTProto Rules

- Every `AccountWorker` must hold an exclusive vault lock (`internal/vault/lock.go`), run `managed.KeepAlive(sessCtx, 40*time.Second)`, and quarantine only itself on `AUTH_KEY_DUPLICATED` / `AUTH_KEY_UNREGISTERED` / `SESSION_REVOKED` / `USER_DEACTIVATED`.
- Inside `InputRichMessage`, use `pageBlockHeading1`..`pageBlockHeading6`, keep `message: ""` when `rich_message` is set, and fall back to HTML automatically on `RICH_MESSAGE_UNSUPPORTED` (for non-Premium accounts).
- Isolate AI OAuth homes per `(account_id, chat_id)` via `internal/ai`.

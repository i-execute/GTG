<div align="center">

# ✦ GTG MTProto Bot Template

**High-throughput Telegram MTProto 2.0 bot template on GTG (Layer 236 / Bot API 9.0–10.5) with isolated AI OAuth, i18n, and enterprise storage.**

[![Issues](https://img.shields.io/github/issues/i-execute/GTG-BotAPI-template?style=for-the-badge&color=f0abfc&labelColor=19152e)](https://github.com/i-execute/GTG-BotAPI-template/issues)
[![Pull requests](https://img.shields.io/github/issues-pr/i-execute/GTG-BotAPI-template?style=for-the-badge&label=Pull%20requests&color=a5b4fc&labelColor=19152e)](https://github.com/i-execute/GTG-BotAPI-template/pulls)
[![Stars](https://img.shields.io/github/stars/i-execute/GTG-BotAPI-template?style=for-the-badge&color=c4b5fd&labelColor=19152e)](https://github.com/i-execute/GTG-BotAPI-template/stargazers)
[![Forks](https://img.shields.io/github/forks/i-execute/GTG-BotAPI-template?style=for-the-badge&color=a5b4fc&labelColor=19152e)](https://github.com/i-execute/GTG-BotAPI-template/forks)

[Quick start](#quick-start) · [Architecture](#architecture) · [Bot API 10.5](#bot-api-90105--layer-236) · [AI module](#ai-module) · [Report a bug](https://github.com/i-execute/GTG-BotAPI-template/issues/new)

<sub>Go · MTProto 2.0 · Layer 236 · i18n · PostgreSQL / MySQL / MongoDB · Redis · Kafka</sub>

</div>

---

Production-ready Go bot template built on [i-execute/GTG](https://github.com/i-execute/GTG). Runs directly over **MTProto 2.0** (no Bot API HTTP middleman) with lock-sharded hot paths, full **Bot API 9.0–10.5** handler coverage, automatic MTProto profile/avatar sync, automatic interface-language i18n, Mini App backend, and an isolated AI OAuth + calibrated decision module.

## Architecture

| | Package | Purpose |
| :--- | :--- | :--- |
| ✦ Engine | `internal/bot` | MTProto 2.0 vault bootstrap, dynamic `SchemaLoader` (`track`/`offline`/`pinned` + daily cron), DC migration, KeepAlive, zero-Dynamic `tlpack.Object` fast-filter, profile/avatar sync |
| ✧ Rich UI | `internal/rich`, `cmd/emoji-pick` | Minimalist white `tgiosicons` theme, embedded 1,748-emoji semantic catalog (`PickWhite`/`PickSemantic`), restrained button accents, Layer 236 `InputRichMessage` |
| ◇ i18n | `internal/i18n` | Automatic Telegram `lang_code` detection (`en`, `ru`, `uk`, `es`, `de`, `fr`) + global per-user inline `/lang` selector |
| ◇ Middleware | `internal/middleware` | Default throttling (Memory / Redis), 4096-stripe per-user serializer, admin bypass, panic recovery |
| ◇ AI Module | `internal/ai` | Isolated Codex & AGY OAuth `HOME`, calibrated decisions (Luna / Jev / Gemini / Laya), Gemini Embeddings |
| ◇ Mini App | `internal/webapp` | HMAC-SHA256 `initData` verification, `DeviceStorage`/`SecureStorage` UI, `/healthz`, `/readyz`, `/metrics` |
| ◇ Storage | `internal/storage`, `internal/cache`, `internal/broker` | Pluggable PostgreSQL (`pgx/v5`), MySQL, MongoDB (`mongo-driver/v2`), 64-shard cache / Redis, async batched Kafka |

## Bot API 9.0–10.5 / Layer 236

- **Ephemeral Messages (10.5)**: `ephemeral.sendMessage`, `ephemeral.editMessage`, `ephemeral.deleteMessage`, `updateNewEphemeralMessage` / `updateEphemeralBotCallbackQuery`, `/ephemeral`, and `ephemeral: true` group commands.
- **Streaming RichMessage Drafts (10.1–10.3)**: `messages.setTyping` + `inputSendMessageRichMessageDraftAction` (`can_stop`, `keep_on_stop`) with `pageBlockThinking`.
- **Rich Blocks, White Theme & Restrained Buttons**: minimalist white adaptive `tgiosicons` default palette (`DefaultIcons`), embedded **1,748 described Premium Emojis** (`emoji_catalog.json.gz`, 52 KiB) with semantic `PickWhite`/`PickSemantic` + `cmd/emoji-pick` CLI, disciplined button color helpers (`RecommendedCallback` green hint for best option e.g. SBP, `Primary*`, `DangerCallback`, `Neutral*`, `EnforceRestraint`), `pageBlockTable`, native Layer 236 `Checklist`, and small `/start` web-page preview (`inputMediaWebPage` + `invert_media`). See [AGENTS.md](AGENTS.md) for the UI & color restraint contract.
- **Bot Profile & i18n**: automatic MTProto sync of embedded avatar (`photos.uploadProfilePhoto`) and English name/about/description (`bots.setBotInfo` with SHA-256 stamp), plus automatic Telegram interface language detection with `/lang` inline switching in private chat.
- **Widgets, Guest Mode & Guard Bot**: `updateBotWidgetQuery` → `messages.setBotWidgetQueryAnswer`, full **Guest Mode** (`handlers_guest.go`: `@bot card`, `@bot chat`, `@bot decide`, `@bot help`, `reference_messages` + `/guest`), `updateBotChatInviteRequester` → `bots.setJoinChatResults`.
- **Bot Settings, Checklists & Stars**: `bots.setBotSettings`, `inputMediaTodo` with Layer 236 `RichMessage` checkbox fallback (`/checklist`), `messages.toggleSuggestedPostApproval`, `updateBotPrecheckoutQuery`.
- **Group Tracking & Inline Commands**: deduplicated DB persistence on group join/leave/ban plus `peer_type`-aware inline commands (`@bot card`, `@bot chat`, `@bot help`).

> [!IMPORTANT]
> To use **Inline Mode** and **Guest Mode**, enable `/setinline` and **Guest Mode** (Bot Settings → Guest Mode) for your bot in **@BotFather** — or set `BOT_AUTO_CONFIGURE_SETTINGS=true` to attempt automatic activation via Bot API 10.5 `bots.setBotSettings`. On startup the bot checks its Telegram user flags and logs a warning if either mode is still disabled.

## AI module

- **Isolated OAuth `HOME` (`oauth_home.go`, `runner.go`)**: spawns Codex OAuth (`CODEX_HOME`, default `gpt-6-luna` / `medium`) and AGY OAuth (`HOME/.gemini/antigravity-cli`, default `gemini-4-hydrogen-medium` / `medium`) in per-chat isolated directories (`0700`/`0600`) with bounded concurrency and streams tokens directly into Telegram RichMessage drafts (`/ai [codex|agy] <prompt>`).
- **Dynamic CLI Model Discovery (`models.go`)**: `/models [codex|agy|all] [refresh]` queries live models via `codex app-server` (`model/list` JSON-RPC + `models_cache.json` fallback) and `agy models` with TTL caching.
- **Calibrated Decisions (`decision.go`)**: unified client for **Luna**, **Jev** (with kill-switch), **Gemini Decision**, and **Laya** (with SSRF guard) featuring TTL cache, semaphore, and circuit-breaker (`/decide <text>` and Guard Bot).
- **Gemini Embeddings (`embeddings.go`)**: `gemini-embedding-001` (`:embedContent` / `:batchEmbedContents`) + `CosineSimilarity` + bounded `VectorIndex`.

## Release builds

Dev profile keeps symbols and local paths for debugging:

```bash
go build ./cmd/bot
```

Canonical release build (explicit `GOOS=linux GOARCH=amd64 CGO_ENABLED=0`, `-trimpath -ldflags='-s -w'`):

```bash
sh scripts/release.sh        # dist/bot + dist/emoji-pick
GOOS=windows sh scripts/release.sh dist-win   # cross-compile
```

The Docker build uses the same flags (`CGO_ENABLED=0 GOOS=linux GOARCH=amd64`). The regular garble/tiny profiles stay experimental: they are not the shipping default until measured against stripped on serialization and message-processing benches. Release invariants are covered by tests:

```bash
go test ./internal/releasecheck/ ./internal/webapp/
```

- `releasecheck` builds a real artifact from an isolated copy with a synthetic private marker in a local config and fails if the marker or the build directory path reaches the binary (with a negative control on a corrupted sample).
- The emoji catalog ships only in `emoji-pick`; `internal/releasecheck` locks that separation byte-for-byte against `internal/rich/emoji_catalog.json.gz`.
- `internal/webapp` locks the embedded Mini App resource allowlist and checks the served HTML against the source.

## Private data & deployment

Local configs (`.env`), MTProto sessions/vaults, AI OAuth homes, logs and build outputs never ship: `.gitignore` and `.dockerignore` exclude them and the release checks above verify the artifact. Confidential runtime values (tokens, API keys, credentials) should be delivered at deployment time from external configuration with access control (environment of the service, Docker/K8s secrets mounted read-only), not embedded into images or binaries. Public resources — Mini App HTML, images, texts, TL schema and localization — stay embedded and readable. MTProto vault handling, Mini App initData auth, localization and all commands are unchanged by this policy.

## Quick start

```bash
git clone https://github.com/i-execute/GTG-BotAPI-template.git
cd GTG-BotAPI-template
cp .env.example .env
# Set BOT_TOKEN, TG_API_ID, TG_API_HASH (and optional DB / Redis / Kafka / AI vars)
go test -race ./...
go run ./cmd/bot
```

<details>
<summary>Optional Docker Compose stack (PostgreSQL, MySQL, MongoDB, Redis, Kafka)</summary>

```bash
docker compose --profile postgres --profile redis --profile kafka up -d
```

</details>

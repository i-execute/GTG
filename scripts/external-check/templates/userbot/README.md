<div align="center">

# ✦ GTG Multi-Account MTProto Userbot Template

**High-throughput multi-account Telegram MTProto 2.0 userbot pool on GTG (Layer 236) with per-account isolation and AI OAuth.**

[![Issues](https://img.shields.io/github/issues/i-execute/GTG-MTProto-template?style=for-the-badge&color=f0abfc&labelColor=19152e)](https://github.com/i-execute/GTG-MTProto-template/issues)
[![Pull requests](https://img.shields.io/github/issues-pr/i-execute/GTG-MTProto-template?style=for-the-badge&label=Pull%20requests&color=a5b4fc&labelColor=19152e)](https://github.com/i-execute/GTG-MTProto-template/pulls)
[![Stars](https://img.shields.io/github/stars/i-execute/GTG-MTProto-template?style=for-the-badge&color=c4b5fd&labelColor=19152e)](https://github.com/i-execute/GTG-MTProto-template/stargazers)
[![Forks](https://img.shields.io/github/forks/i-execute/GTG-MTProto-template?style=for-the-badge&color=a5b4fc&labelColor=19152e)](https://github.com/i-execute/GTG-MTProto-template/forks)

[Quick start](#quick-start) · [Architecture](#architecture) · [AI module](#ai-module) · [Commands](#built-in-commands) · [Report a bug](https://github.com/i-execute/GTG-MTProto-template/issues/new)

<sub>Go · Multi-Account MTProto 2.0 · Layer 236 · PostgreSQL / MySQL / MongoDB · Redis · Kafka</sub>

</div>

---

Production-ready **multi-account MTProto 2.0 userbot** template built on [i-execute/GTG](https://github.com/i-execute/GTG). Runs **N userbots concurrently inside a single Go process** with strict per-account fault quarantine, exclusive vault locks, `.env` auto-loading with `${VAR}` expansion in `accounts.yaml`, randomized iPhone device fingerprints, Layer 236 RichMessage streaming, and isolated AI OAuth homes.

## Architecture

| | Package | Purpose |
| :--- | :--- | :--- |
| ✦ Supervisor | `internal/supervisor`, `internal/vault` | Per-account `client.Managed`, shared dynamic `SchemaLoader` (`track`/`offline`/`pinned`), KeepAlive, `entities.Cache`, MTProxy, `.proc.lock`, quarantine, fan-in/fan-out |
| ✧ Rich UI | `internal/rich`, `cmd/emoji-pick` | Minimalist white `tgiosicons` palette, embedded 1,748-emoji semantic catalog (`PickWhite`/`PickSemantic`), Layer 236 `InputRichMessage`, native `Checklist` |
| ◇ Middleware | `internal/middleware` | Per-`(account_id, user_id)` throttling (Memory / Redis), 4096-stripe per-`(account_id, chat_id)` serializer, owner bypass |
| ◇ AI Module | `internal/ai`, `internal/modules` | Per-`(account_id, chat_id)` isolated Codex & AGY OAuth `HOME`, Luna/Jev/Gemini/Laya decisions, Gemini Embeddings |
| ◇ Ops Mini App | `internal/webapp` | Live multi-account health dashboard, HMAC-SHA256 `initData` auth, `/healthz`, `/readyz`, `/metrics` |
| ◇ Storage | `internal/storage`, `internal/cache`, `internal/broker` | Pluggable PostgreSQL (`pgx/v5`), MySQL, MongoDB (`mongo-driver/v2`), 64-shard cache / Redis, async batched Kafka |

## Fault isolation

- **Exclusive vault lock (`internal/vault/lock.go`)**: `.proc.lock` prevents duplicate processes from opening the same `auth_key` without colliding with GTG's transient vault write lock. On Linux, macOS and supported BSD local filesystems, the OS releases its lock on the persistent, empty, private `.proc.lock.guard` file when the owning process exits. Only the matching linked `.proc.lock` can be recovered automatically by an upgraded instance. Never remove the guard while any writer can run. Unknown, old-version and unsupported-filesystem markers require all instances to be stopped and ownership checked before manual removal.
- **Automatic quarantine**: `AUTH_KEY_DUPLICATED`, `AUTH_KEY_UNREGISTERED`, `SESSION_REVOKED`, and `USER_DEACTIVATED` stop only the affected `AccountWorker` while sibling accounts stay online.
- **Zero-Dynamic fast-filter**: non-actionable MTProto updates (typing, presence, read receipts) are discarded on `tlpack.Object` without map allocations.

## AI module

- **Per-`(account_id, chat_id)` Isolated OAuth `HOME` (`internal/ai/oauth_home.go`)**: isolates **Codex OAuth** (`CODEX_HOME`, default `gpt-6-luna` / `medium`) and **AGY OAuth** (`HOME/.gemini/antigravity-cli`, default `gemini-4-hydrogen-medium` / `medium`) across every userbot and chat inside the shared process, streaming output through `messages.setTyping` + `inputSendMessageRichMessageDraftAction`.
- **Dynamic CLI Model Discovery (`internal/ai/models.go`)**: `.models [codex|agy|all] [refresh]` queries live models from `codex app-server` (`model/list` + `models_cache.json` fallback) and `agy models` with TTL caching.
- **Calibrated Decisions (`internal/ai/decision.go`)**: **Luna**, **Jev** (with kill-switch), **Gemini Decision**, and **Laya** (with SSRF guard) with TTL cache, concurrency semaphore, and circuit-breaker.
- **Gemini Embeddings (`internal/ai/embeddings.go`)**: `gemini-embedding-001` (`:embedContent` / `:batchEmbedContents`) + `CosineSimilarity` + bounded `VectorIndex`.

## Built-in commands

- `.start` / `/start` — multi-account pool summary, RichMessage & Ops Mini App URL
- `.help` / `/help` — command reference with Premium Emoji
- `.status` — live health table of every userbot in the pool with clickable mentions and active prefixes
- `.prefix [account_id] <new_prefix>` — update and persist an account's command prefix at runtime (supports `.<prefix> <command>` targeted routing across accounts)
- `.chats` — active groups tracked automatically per `(account_id, chat_id)` in DB
- `.ai [codex|agy] <prompt>` — isolated OAuth agent streamed via Layer 236 RichMessage drafts
- `.models [codex|agy|all] [refresh]` — discover live Codex & AGY CLI models
- `.decide <text>` — calibrated decision rendered in `pageBlockTable`
- `.embed add|search <text>` — Gemini Embeddings semantic index and top-K search

## Release builds

Dev profile keeps symbols and local paths for debugging:

```bash
go build ./cmd/userbot
```

Canonical release build (explicit `GOOS=linux GOARCH=amd64 CGO_ENABLED=0`, `-trimpath -ldflags='-s -w'`):

```bash
sh scripts/release.sh        # dist/userbot + dist/login + dist/emoji-pick
GOOS=windows sh scripts/release.sh dist-win   # cross-compile
```

The Docker build uses the same flags for `./cmd/userbot` and `./cmd/login`. The regular garble/tiny profiles stay experimental: they are not the shipping default until measured against stripped on serialization and message-processing benches. Release invariants are covered by tests:

```bash
go test ./internal/releasecheck/ ./internal/webapp/
```

- `releasecheck` builds a real artifact from an isolated copy with a synthetic private marker in local configs (`.env`, `accounts.yaml`) and fails if the marker or the build directory path reaches the binary (with a negative control on a corrupted sample).
- The emoji catalog ships only in `emoji-pick` (not in `userbot` or `login`); `internal/releasecheck` locks that separation byte-for-byte against `internal/rich/emoji_catalog.json.gz`.
- `internal/webapp` locks the embedded Mini App resource allowlist and checks the served HTML against the source.

## Private data & deployment

Local configs (`.env`, `accounts.yaml`), MTProto sessions/vaults, AI OAuth homes, logs and build outputs never ship: `.gitignore` and `.dockerignore` exclude them and the release checks above verify the artifact. Confidential runtime values (API keys, phone sessions, account credentials) should be delivered at deployment time from external configuration with access control (environment of the service, Docker/K8s secrets mounted read-only), not embedded into images or binaries. Public resources — Mini App HTML, texts, TL schema and localization — stay embedded and readable. MTProto vault handling, per-account isolation, Mini App initData auth, localization and all commands are unchanged by this policy.

## Quick start

```bash
git clone https://github.com/i-execute/GTG-MTProto-template.git
cd GTG-MTProto-template
cp .env.example .env
cp accounts.example.yaml accounts.yaml

# Option A: Interactive phone + 2FA SRP login into an encrypted GTG vault
go run ./cmd/login -mode send-code -account primary
go run ./cmd/login -mode sign-in -account primary -code 12345

# Option B: Import an existing Telethon/Pyrogram StringSession
go run ./cmd/login -mode import -account primary -stringsession-file ./session.txt

go test -race ./...
go run ./cmd/userbot
```

When an accounts file exists, login uses only the explicitly selected enabled profile. If the file is invalid, unreadable or has no matching account, login stops before modifying any vault. To bootstrap a standalone profile intentionally, pass `-accounts-file ""` and your explicit settings. A missing default `./accounts.yaml` still allows first-time standalone setup.

<details>
<summary>Optional Docker Compose stack (PostgreSQL, MySQL, MongoDB, Redis, Kafka)</summary>

```bash
docker compose --profile postgres --profile redis --profile kafka up -d
```

</details>

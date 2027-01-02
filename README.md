# GTG

GTG is a Go library for two Telegram APIs: MTProto for Telegram accounts and the HTTP Bot API for bots. Its dynamic clients read schema data at runtime. No cgo or client-side code generation is required to call a newly described method by name.

<!-- gtg:status -->

![Bundled snapshots: MTProto layer 238; Bot API: 194 methods and 426 types.](docs/assets/gtg-status.svg)

<!-- /gtg:status -->

## Install

**Published baseline:** in a Go module, run:

```sh
go get github.com/i-execute/GTG@v0.0.7
```

**This release candidate:** the changes described below are not in that tag. To try the checkout before a new release is published, run these commands inside your application module, replacing the path with the directory containing GTG's `go.mod`:

```sh
go mod edit -require=github.com/i-execute/GTG@v0.0.0
go mod edit -replace=github.com/i-execute/GTG=/absolute/path/to/GTG
go mod tidy
go list -m -f '{{.Replace.Dir}}' github.com/i-execute/GTG
```

Import the library in your application before `go mod tidy`; otherwise Go removes the unused requirement. For a new application, start with `go mod init example.com/mybot`. This candidate requires Go 1.27.4 or newer. The Linux/amd64 suite and standalone consumer were exercised on both Go 1.27.4 and 1.27.5. For deployment, use a supported toolchain with current patch fixes.

## Build the client once, update schema data separately

| API | Source | Use a newly published method |
| --- | --- | --- |
| MTProto | TDLib's official Telegram and MTProto TL files plus its layer header, all at the same commit | Load the validated schema, then use `conn.Invoke` or `conn.InvokeObject` on your client with the method name and fields. |
| Bot API | The [official HTTP Bot API documentation](https://core.telegram.org/bots/api) | Refresh the catalog, inspect `botapi.Method(name)`, then call `bot.Call(ctx, name, params)`. |

The [runtime lock](schema/runtime.lock.json) records the exact source revision and digests for the checked-out tree. On the Bot API side, [the catalog lock](botapi/botapi.lock.json) identifies the official page used to generate the bundled descriptors.

A schema refresh does not change compiled Go method names. Typed wrappers only cover what was available when the program was built. New application methods and constructors on supported wire formats work through the dynamic path. A changed transport, authorization flow, or application behavior can still require a library or application update.

**Modes:** pinned uses the bundled snapshot; offline reads a previously validated cache without network access; track validates newer data before publishing it. Use [the schema guide](docs/schema.md) to choose the mode for your application.

From the GTG checkout, build the schema tool once. The first command below that *runs* the tool fetches the source online; the last two inspect the resulting cache:

```sh
go build -buildvcs=false -mod=readonly -o ./gtgctl ./cmd/gtg
./gtgctl schema fetch -source tdlib -revision latest -cache ./gtg-cache -lock ./tdlib-lock.json
./gtgctl schema use -cache ./gtg-cache offline
./gtgctl schema verify -cache ./gtg-cache
```

Supply a full upstream commit instead of `latest` to reproduce a particular fetch. For Bot API applications, `botapi.RefreshCatalog` reads the official documentation; `botapi.ApplyCatalogJSON` loads a normalized catalog from a source you trust. See [the standalone module gate](docs/module-release-test.md) for a one-binary, two-schema end-to-end example using synthetic requests.

## Automatic refresh

MTProto and Bot API refresh independently. The default 5-field schedules use `Europe/Amsterdam` and follow daylight saving time. Closing the client stops its scheduler.

| Variable | Default |
| --- | --- |
| `GTG_SCHEMA_REFRESH_MTPROTO_CRON` | `0 0 * * *` |
| `GTG_SCHEMA_REFRESH_BOTAPI_CRON` | `0 0 * * *` |
| `GTG_SCHEMA_REFRESH_DISABLE` | unset; set to `1` to disable automatic refresh |

Runtime refresh updates the running process, not the repository. Separately, GitHub Actions checks upstream snapshots and proposes data changes for review. The repository checks TDLib daily at 04:17 UTC and the Bot API at 07:17 UTC. The README renderer runs when its inputs change on main. Equal content does not require a new release or pull request. See [release and provenance checks](docs/release.md).

## Quick start

1. Create a bot with @BotFather, set `BOT_TOKEN`, and set `CHAT_ID` to a chat where your bot may send messages.
2. Save this as `main.go` in your module and run `go run .`:

```go
package main

import (
	"context"
	"os"
	"time"

	"github.com/i-execute/GTG/botapi"
)

func main() {
	bot, err := botapi.New(os.Getenv("BOT_TOKEN"))
	if err != nil {
		panic(err)
	}
	defer bot.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_, err = bot.Call(ctx, "sendMessage", botapi.Params{
		"chat_id": os.Getenv("CHAT_ID"),
		"text":    "hello from GTG",
	})
	if err != nil {
		panic(err)
	}
}
```

Runnable examples live in [examples](examples), including polling, media, inline replies, files, webhooks and user sessions. `scripts/check-examples.sh` exercises their documented local modes.

## Capabilities

| Area | Scope |
| --- | --- |
| Bot API | HTTP/JSON calls, polling, webhooks, file transfers and a replaceable method/type catalog. |
| MTProto | Bot and user sessions, dynamic RPC calls, TCP/WebSocket transports, reconnect and update handling. |
| Media and sessions | Parallel transfers, session persistence, optional vaults and proxy transports. |
| Calls and secret chats | Protocol and signaling helpers. Codecs, device capture and end-user participation are outside the library. |

The candidate's schema, packaging and transport gates use synthetic inputs, stored cross-implementation fixtures and local servers. They are not a fresh live Telegram sign-in, a real call, or a measurement on a physical phone. Dated account/DC runs are recorded separately in [live checks](docs/live.md). For comparisons with other libraries, use [GTG-benchmark](https://github.com/i-execute/GTG-benchmark) and compare the same workload, inputs and release; a win in one benchmark is not an overall ranking.

## Documentation

| Document | Topic |
| --- | --- |
| [docs/architecture.md](docs/architecture.md) | architecture and capability state |
| [docs/api.md](docs/api.md) | high-level API and stability policy |
| [docs/security.md](docs/security.md) | threat model and limits |
| [docs/crypto-agility.md](docs/crypto-agility.md) | KEM suite and agility |
| [docs/migration.md](docs/migration.md) | migration notes |
| [docs/schema.md](docs/schema.md) | dynamic schema and updates |
| [docs/PHILOSOPHY.md](docs/PHILOSOPHY.md) | why dynamic schema instead of hardcoded constructors |
| [docs/HARDENING.md](docs/HARDENING.md) | binary hardening: what is protected and what is not |
| [GTG-benchmark](https://github.com/i-execute/GTG-benchmark) | cross-language Telegram client benchmark suite |
| [docs/known-issues.md](docs/known-issues.md) | known issues |
| [docs/limitations.md](docs/limitations.md) | scope limits |

## Tests

The source revision includes its own tests and fixtures. Run
`sh scripts/test-essential.sh` (or add `-race`) from a checkout or source
archive. The historical `tests` branch is not an overlay for current releases. See
[docs/release.md](docs/release.md) for the release process.

## License

The GTG library is [MIT-licensed](LICENSE). The bundled TDLib provenance header has its own [Boost Software License 1.0](schema/provenance/LICENSE_1_0.txt). The separate example applications include their own GPLv3 license files: [bot template](scripts/external-check/templates/bot/LICENSE) and [userbot template](scripts/external-check/templates/userbot/LICENSE).

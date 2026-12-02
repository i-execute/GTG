# Typed package compiler memory

The typed surface is generated into namespace packages of at most 220 declarations. Constructors for Message, Updates, `updates.difference`, and `messages.getHistory` are in `telegram/typed/hot`. Its direct constructor definitions are 28 KiB; the registry root imports package registrations but contains no generated constructor structures.

The measurements below use Go 1.27.4 on Linux amd64. Each target was built with a cold build cache, `go build -p 1 -toolexec ./scripts/measure-compiler-rss.sh`, and the wrapper records the maximum `VmHWM` from the target package's compiler process. Values are KiB and are below the 2 GiB limit.

| Package | Generated source | Peak compiler RSS KiB |
| --- | ---: | ---: |
| `telegram/tltyped` | 24 KiB | 44,276 |
| `telegram/typed/hot` | 28 KiB | 26,748 |
| `telegram/typed/messages00` | 216 KiB | 92,788 |
| `telegram/typed/base00` | 172 KiB | 91,668 |
| `telegram/typed` | 8 KiB | 28,020 |
| `internal/tlgen` | 5.0 MiB | 920,204 |

No typed namespace is behind an opt-in build tag. `go build -p 1 ./...` and `go vet -p 1 ./...` complete with the full pinned Layer 233 surface.

# Typed TL codec

The pinned TDLib Layer 233 schema generates a dynamic registry, legacy dynamic conversion structures, and a partitioned typed surface. The typed public registry is `telegram/typed`; generated constructor packages are under `telegram/typed/<namespace>` and the generic codec engine is `telegram/tltyped`.

## Generation

Use the pinned local schema inputs for deterministic regeneration:

```sh
scripts/update-schema.sh <revision> <layer> telegram_api.tl mtproto_api.tl
```

The command verifies both input digests against `schema/telegram.lock.json`, regenerates the dynamic and typed outputs, formats them, and tests the generator packages. `go run ./cmd/tlgen -layer latest` is the explicit update path: it resolves TDLib, replaces the lock, then regenerates all outputs. Do not change the lock for ordinary regeneration.

`cmd/tlgen` emits constructor structures, boxed result interfaces, typed method wrappers, and constructor registration for every locked declaration. Its output is sorted and deterministic. Typed definitions use namespace packages capped at 220 declarations; hot Message, Updates, `updates.difference`, and `messages.getHistory` wrappers are in `telegram/typed/hot`.

## Codec use

```go
registry, err := typed.NewRegistry(typed.Limits{})
value, err := registry.DecodeBorrowed(packet)
owned, err := registry.DecodeOwned(packet)
out, err := registry.EncodeAppend(buffer[:0], value)
```

`DecodeBorrowed` keeps bytes and strings as views into the input. The input must remain unchanged and live while the result is used. `DecodeOwned` copies bytes and strings. `tltyped.String` is byte-backed; use `String()` only when a Go string is required. `Unknown` preserves raw constructor bytes and exposes `Copy` for retained ownership.

`EncodeAppend` uses caller capacity. `EncodeInto` rejects a short caller buffer. `tltyped.BufferPool` provides fixed-size caller-managed buffers.

The existing dynamic codec remains available. `Registry.FromDynamic`, `Registry.ToDynamic`, `typed.EncodeDynamicCall`, and `typed.DecodeDynamicCall` support gradual migrations.

## Limits and validation

Default limits are 32 MiB input, 16 MiB bytes or strings, one million vector elements, and depth 64. The typed decoder enforces input, byte, vector, padding, and depth limits. The dynamic codec retains its own established limit behavior.

`tl.ConstructorID` and `tl.VerifyConstructorID` expose IEEE CRC32 verification for canonical TL declarations. Reference wire and CRC vectors are in `docs/TL-VECTORS.md`.

## Package size and compiler memory

The full typed source is 2.9 MiB across 40 generated files. The `hot` direct constructor package is 28 KiB. Compiler measurements, method, and the complete table are in `docs/compiler-memory.md`; every measured target is below 2 GiB and no generated namespace is hidden behind a build tag.

## Step 0 compiler-memory validation

Go 1.27.4, `GOGC=20`, and `go build -a -p 1` were used for isolated package compilation. The host does not provide `/usr/bin/time`; each row is the maximum resident set reported for an otherwise fresh Python child-process measurement. The serial whole-module build peaked at 626164 KiB and the serial race suite at 692252 KiB. Every measured row is below the 2 GiB delivery limit.

| Package | Peak resident memory (KiB) | Seconds |
| --- | ---: | ---: |
| `core` | 182080 | 15.464 |
| `tl` | 179816 | 12.520 |
| `botapi` | 280088 | 40.052 |
| `runtime` | 624632 | 56.131 |
| `client` | 639136 | 42.500 |
| `telegram/tltyped` | 184308 | 11.996 |
| `telegram/typed` | 181920 | 19.738 |
| `telegram/typed/hot` | 183152 | 12.262 |

Serial vet, ordinary tests, race tests, and CGO-disabled Linux/Windows amd64/arm64 builds passed in the same validation. This is a correctness and capacity gate, not optimization evidence.

## Performance evidence

The retained A/B/A/B count-20 dynamic-versus-typed borrowed-decode results and `benchstat` reports are in `docs/benchmarks`. Typed throughput improves for the representative Message, Updates, and messages history cases. The generic reflection decoder reduces but does not eliminate allocations; the documented zero-allocation hot borrowed-path gate remains unmet.

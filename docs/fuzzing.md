# Decoder fuzzing

## Small dynamic target

The ordinary `tl` fuzz target imports the dynamic codec and `internal/tlfuzz`, a small 97-declaration registry package. It does not import the full generated declaration surface. The schema includes two flag words, true flags, vectors, bytes, strings, fixed 128-bit and 256-bit values, nested objects, and result-type variants. Bounds are intentionally lower than production defaults to prioritize malformed-input coverage within a small worker memory budget.

```text
go test -p 1 ./tl -run '^$' -fuzz '^FuzzDynamicDecode$' -fuzztime=10m -parallel=1
```

The codec benchmark file is behind the `benchmark` build tag. This prevents its full generated-schema import from inflating the ordinary fuzz test binary. Run codec benchmarks explicitly with that tag.

## Full generated-schema target

The complete declaration target is intentionally separate and has the `fullfuzz` build tag:

```text
go test -tags=fullfuzz -p 1 ./tl -run '^$' -fuzz '^FuzzFullGeneratedDynamicDecode$' -fuzztime=10m -parallel=1
```

Run the complete target on the intended Windows Ryzen machine or another host with enough memory for full generated-test instrumentation. It is not required for the reduced target to compile.

## External boundaries

Run each bounded target independently so its corpus is attributable:

```text
go test -p 1 ./botapi -run '^$' -fuzz '^FuzzDecodeResponse$' -fuzztime=10m -parallel=1
go test -p 1 ./internal/bootstrap -run '^$' -fuzz '^FuzzEncryptedUnpackMessages$' -fuzztime=10m -parallel=1
go test -p 1 ./internal/bootstrap -run '^$' -fuzz '^FuzzFakeTLSRecordParser$' -fuzztime=10m -parallel=1
go test -p 1 ./internal/bootstrap -run '^$' -fuzz '^FuzzWebSocketFrameParser$' -fuzztime=10m -parallel=1
go test -p 1 ./vault -run '^$' -fuzz '^FuzzOpen$' -fuzztime=10m -parallel=1
```

The recovered checkpoint currently lacks the Bot API, Fake-TLS, and WebSocket packages required by some commands above. Their commands remain documented as release obligations rather than completed execution evidence.

## Fuzz campaign r8 (2026-12-05, pre-A8)

All eleven fuzz targets passed with `-fuzztime=2m` (grand total
≈ 1.19 billion execs, no crashes): `FuzzIGE`, `FuzzIGEVariedBatch`,
`FuzzMTProtoBatch`, `FuzzGCM` (`./core`), `FuzzDecodeBotUpdate`,
`FuzzDecodeMTProtoMessage` (`./runtime`), `FuzzDynamicDecode` and
`FuzzFullGeneratedDynamicDecode` with `-tags=fullfuzz` (`./tl`),
`FuzzOpen`, `FuzzDecodePortable` (`./vault`), `FuzzRenderTrimmedSchema`
(`./cmd/tlgen`). Evidence: `evidence/r8-fuzz-*.log` (11 files).

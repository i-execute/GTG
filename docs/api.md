# High-level API

The high-level API supplies restricted convenience helpers on top of
caller-owned client state. It is not a replacement for complete
authorization, transport, update, media, or callback workflows.

## What changes without recompilation?

| Can change in an existing process | Requires an application or library rebuild |
| --- | --- |
| The active TL registry, its constructor IDs, fields and callable method names after an accepted schema refresh. | Compiled Go wrappers, function signatures, new transport behavior and application logic. |
| Bot API method/parameter descriptors, plus additional response fields read through the generic JSON API. | New named methods on the generated Go client. |

For a known or newly discovered MTProto method, use `conn.Invoke` or `conn.InvokeObject` against the selected schema. For the HTTP Bot API, inspect `botapi.Method` and call by name with `bot.Call`. The two refresh engines consume different upstream sources and do not update each other's state. [The module-consumer gate](module-release-test.md) builds once and proves these paths with two independently generated future fixtures.

## API stability policy

GTG is pre-1.0 foundation software. The policy applies to exported Go
identifiers in released tags.

### v0.0.1 contract

For a published `v0.0.x` tag, package paths and exported identifiers
documented in package documentation are stable for source-compatible use
within the `v0.0.x` line. Additive identifiers are permitted. A removal,
signature change, behavioral tightening, or change to exported serialized
data requires a new pre-1.0 release and a migration note.

The following are intentionally outside that promise:

- all `internal` packages and generated implementation naming;
- unexported fields, binary layout, timing, allocation counts, and
  assembly dispatch choice;
- network behavior that is marked unverified in `docs/live.md`,
  `docs/session.md`, or `docs/limitations.md`;
- the set of constructors in the active runtime schema: the embedded snapshot
  is reviewed in CI, while tracking mode may accept a newer snapshot after
  the module has been built;
- `tl.Schema.BuildMethod` results and Bot API calls made by method name:
  the dynamic surface follows the live schema and Telegram's servers, not
  this module's release cadence.

### Compatibility review

Before release, maintainers must run `go vet`, the test and race suites,
the local examples proof, schema regeneration checks, and a public API
diff review against the prior tag. A migration section is required for
any exported API removal or semantic change. Deprecated entry points
remain available for one pre-1.0 line unless a security correction
requires earlier removal.

A Go API diff does not establish behavioral equivalence or make positional
literals of another package's structs safe across field additions. Compile
a representative external consumer against both versions and prefer keyed
fields; see the [migration notes](migration.md).

Examples are executable documentation. Run `bash scripts/check-examples.sh`
locally to check their expected output. The scheduled snapshot jobs are not
a blanket example-execution job. They do not use a Telegram account
or network service.

### Versioning and generated surface

The module follows semantic import versioning. Until `v1.0.0`, a release
may contain breaking changes with a migration note. The runtime MTProto bundle is reproducible from the three tracked TL
inputs in `schema/`. `schema/runtime.lock.json` pins the TDLib sources used by the runtime. Its raw API-file digest excludes the single locally added layer header. The `schema/telegram.lock.json` file is a separate TDLib
pin used by `cmd/tlgen`; do not infer the active runtime layer from it.
The tracked Telegram Bot API HTML source is parsed into `botapi/spec.json`; typed Go helpers and `botapi/botapi.lock.json` are generated from that normalized specification.
Changes to these snapshots are API-affecting even when the Go compiler
cannot detect the difference.

## Migrating from the published v0.0.7 baseline

- `botapi.GeneratedSchemaDigest` changes when the bundled official page changes. Use `botapi.CatalogInfo()` for the *currently active* catalog; the compiled constant does not identify a later live refresh.
- The legacy Desktop metadata URL now reads the branch head rather than the last commit touching only `api.tl`. This also notices changes confined to `mtproto.tl`. Code that matches the old literal URL should update its mock transport rather than pinning that URL.
- The dynamic TDLib path follows the selected layer's actual declarations. A caller relying on an application method removed by a newer layer should handle the missing method or explicitly choose a suitable verified snapshot. Changing the local schema cannot restore a method on Telegram's servers.

# Project state

## next-r4 step 0 validation

- Verified the GTG `next-r2` base at `9e9e326dff3c549e6d1b75ac01f2042037d4a800` and created local `next-r4`. GTG-bench is at its verified `next-r2` base `ef6b35649eee2fed2dd41a364e0d6051d996f149` on local `next-r4`.
- Real baseline inspection confirms the Bot API generator/client, common runtime event/router/FSM, MTProto runtime adapter, eight local examples, partitioned reflect-based typed codec, and allocation-profile history are present. The root `gtg` public API, `client.CallTyped`, live command, and distribution binaries are absent.
- Go 1.27.4 serial validation passed with `GOGC=20`: `go build -p 1 ./...`, `go vet -p 1 ./...`, `go test -p 1 ./... -count=1`, and `go test -race -p 1 ./... -count=1`. Measured peak resident memory was 626164 KiB for the serial build and 692252 KiB for race, below 2 GiB. The host has no `/usr/bin/time`; an isolated Python child-resource measurement was used for the package rows recorded in `docs/CODEC.md`.
- CGO-disabled serial builds passed for Linux amd64/arm64 and Windows amd64/arm64. No live environment values were used.
- Step 1.1 and 1.2 now add the root `gtg` API with context-first functional options and no global state, plus `client.CallTyped` backed by the generated typed registry. The root bot can construct typed authorization, self lookup, and send-message requests; a scripted typed caller verifies the concrete request types. `CallTyped` has local typed encode/decode coverage and shares the established encrypted exchange, initialization, and RPC-error paths. Bootstrap persistence, a wire fake, continuous recovery, edit/delete helpers, and live utility remain next.

## Unified runtime Part 2 completion

- Checkpoints 2a through 2g are complete on local `next-r2`: borrowed shared events, router/middleware, Bot API client, FSM, MTProto adapter, local examples, and fault/concurrency/fuzz coverage.
- Full serial tests, vet, assembly declaration vet, race tests, local examples, and CGO-disabled Linux/Windows amd64/arm64 builds passed on this host. Live execution remains unverified because permitted environment variables were absent.

## Unified runtime checkpoint 2g

- Added malformed-update and webhook failure tests, duplicate suppression coverage, high-concurrency router delivery coverage, lifecycle goleak checks, and an external Bot API update fuzz target.
- A bounded single-worker runtime fuzz run completed without a crash or failure. It is malformed-input regression evidence, not an exhaustive protocol security claim.
- Added an opt-in integration runtime Bot API lifecycle limited to one get-me, send, edit, and delete. No permitted live variables were observed, so it remains unverified live.

## Unified runtime checkpoint 2f

- Added eight self-contained local examples: echo Bot API polling, inline answer, callback answer, file upload, MTProxy stream, synthetic user session, FSM, and webhook.
- Extended the existing CI example check to build and run every example against only local HTTP fakes or existing local protocol primitives.

## Unified runtime checkpoint 2e

- Added an MTProto adapter over the existing context-first caller, `updates` difference engine, and entity cache. Its message, callback, and inline updates are translated into the common runtime model and dispatched through the same router.
- The adapter supports explicit bot authorization when available and plain message send through cached peers. Bot-only callback and inline answer helpers reject MTProto with a clear transport error.

## Unified runtime checkpoint 2d

- Added a concurrent-safe dialogue FSM with explicit Bot API/MTProto chat-user keys, ordered guarded transitions, bounded copied data, lazy timeout reset, memory storage, and vault-backed records.
- Vault-backed records are versioned and are preserved by the existing encrypted vault marshal/file APIs; FSM code neither handles credentials nor starts cleanup goroutines.

## Unified runtime checkpoint 2c

- Added the context-first Bot API runtime client with explicit transport selection, functional options, sequential long polling, webhook handler/server lifecycle, owned offsets, command/callback/inline helpers, and no global state.
- Added HTML and Markdown entity formatting for Bot API send calls. Local HTTP fakes cover polling, callback and inline answers, sending entities, and webhook shutdown.

## Unified runtime checkpoint 2b

- Added a context-first router with deterministic group/priority dispatch and type, text, command, regexp, chat-ID, and user-ID filters.
- Added synchronous logging, panic recovery, timeout, and bounded-concurrency middleware. Router close/cancellation and no-goroutine-leak behavior have local coverage.

## Unified runtime checkpoint 2a

- Added the `runtime` unified borrowed event model with explicit Bot API/MTProto transport identity, messages, callback queries, inline queries, users, chats, files, safe deep copies, and explicit release.
- Bot API decoding validates the external JSON and keeps raw, text, callback-data, and nested-object byte slices borrowed from the supplied input. `docs/RUNTIME.md` defines the synchronous ownership boundary and safe-copy rule.

## Bot API union checkpoint 2.0

- The Part 1 Bot API specification remains pinned to source digest `b967f6fb4d95a5598600361edac304b205c28b5e8d7cf2f0b8fc8cf51456cf30`; it was not refreshed to the separately reviewed newer official page.
- The normalized catalog now adds only eleven reviewed common union pseudo-types. `ReplyMarkup`, `InputMedia`, `ChatMember`, `ReactionType`, `BotCommandScope`, `MenuButton`, `MessageOrigin`, `ChatBoostSource`, `PassportElementError`, `InlineQueryResult`, and `InputMessageContent` decode through generated tagged interfaces and lossless unknown alternatives.
- Parser tests use a compressed frozen official HTML fixture and reject missing/invalid recognized table structures before a fetch can replace `spec.json`. No live variables were present; Bot API `getMe` is an opt-in integration scenario guarded by `GTG_LIVE=1`.


## Release preparation checkpoint

- API stability, security review, unreleased v0.2.0 checklist/changelog, executable local-only example proof, and Linux/Windows/race/fuzz CI configuration are prepared.
- The private timing module is prepared outside this repository. It has no result claim because compilation of its complete reference package exceeded this host's memory/time budget; no timing data is stored here.
- CI fuzzing is a one-minute regression smoke. The ten-minute reduced decoder campaign is recorded separately; unavailable live, full-schema, and missing-surface checks remain explicitly incomplete.

## Next client-layer program

- Active branch: `next`, based on public `v0.1.0` at `545d0b7f8b1ad0e5ccbc28e9f3d12208e833ba13`.
- Scope: advance the pure-Go library toward a verified client layer while preserving `main` and tags unchanged. Work is checkpointed on `next` only.
- Author and committer policy: `i-execute <i_execute@icloud.com>`.
- Current execution host: Linux amd64, Intel Xeon Processor at 2.60 GHz, two visible logical CPUs, KVM virtualization, Go 1.27.4 and Python 3.13.18. This is not the requested Windows Ryzen target. Measurements from this host are recorded as Linux/KVM-only and are not Windows or Zen 4 claims.
- Secrets are environment-only. No credential, chat identity, local path, or secret-derived output belongs in this repository, docs, commits, evidence, or test logs.

## Baseline present before next work

- Pure-Go AES-IGE, GCM wrappers, SHA state, MTProto message-key and packet helpers, key bootstrap components, TL codec and a bounded RPC foundation exist.
- A general encrypted vault exists, but it is not yet a full multi-account client session store with record migration, account activation, atomic file lifecycle, or live restore coverage.
- The schema is pinned and generated, but the generator, dynamic coverage, client transport lifecycle, and live session path must be audited against the next-program requirements.
- The public branch does not claim a production-complete Telegram client. `next` must retain that honesty until live checks prove a bounded path.

## Completed on next

- Baseline unit, vet, assembly-declaration, and race validation passed with `GOGC=20` after constraining compilation memory. The host limitation and its KVM/Intel boundary are recorded above.
- Added the Vault-cell session store in `session`: multiple named accounts, active-cell selection, account/update/peer metadata, AES-256-GCM sealed records, Argon2id password credentials, raw and machine-bound credentials, HKDF record keys, rotation, portable transfer, atomic file replacement, lock-file concurrency fallback, public session-string import/export, tamper tests, fuzz input, race checks, and Linux/Windows cross-compilation checks.
- Added `client.ConfigFromAccount` so a restored Vault cell can construct an encrypted client configuration without exposing a caller-side reconstruction path.
- Corrected `EncryptedSession.Exchange` to retain service frames until the matching `rpc_result` arrives. The previous first-frame return could discard a valid later RPC response after an acknowledgement or other service frame.
- Completed a controlled live bot run without persisting credentials. Bootstrap, encrypted ping, initialization, bot authorization, typed and dynamic config calls, get-me, session marshal/open, restored session use without a second bot login, and a send/edit/delete cycle in the supplied chat passed. `docs/LIVE.md` contains only non-secret results.
- Split vault OS-dependent memory locking and file-lock behavior behind allowed build tags so session and vault paths cross-compile for Linux and Windows targets without cgo.
- Ran `FuzzStoreOpen` for a bounded 30-second single-worker campaign under `GOGC=20`. It completed without a crash, failure, or persisted corpus addition; it is bounded malformed-input evidence, not an exhaustive security proof.

## Crypto checkpoint B

- Added an AES-NI folded IGE decrypt kernel. It carries the next IGE input through the final AES decrypt round, preserves exact in-place behavior, and remains behind the existing pure-Go fallback on systems without AES-NI.
- Differential validation covers caller-buffer and in-place decrypt against `crypto/aes` IGE reference vectors across 16 B through 64 KiB. Kernel benchmark rows report zero allocations.
- Linux/KVM A/B/A/B (`count=20`, `benchstat`) retained the folded decrypt path: 4 KiB 3.598 µs versus 3.671 µs baseline, 64 KiB 57.98 µs versus 59.00 µs, and 1 MiB 932.5 µs versus 949.6 µs.
- The 4096-block continuous-chain ceiling on this Intel/KVM host was 52.20 µs encrypt and 52.38 µs decrypt. IGE caller-buffer encrypt was 52.38 µs and folded decrypt 57.50 µs, approximately 91.1% of the decrypt chain ceiling. The requested 97% target was not reached on this host; no unsupported extrapolation is made.

## Crypto checkpoint C

- `SealBatch` and `OpenBatch` now use the existing four-message varied-key AES path for distinct batches of four or more streams, while smaller, repeated-box, and pure-Go-dispatch cases retain the sequential path. The public API remains zero-allocation after caller buffers and boxes are established.
- Batch Open derives, decrypts, hashes, and constant-time verifies every stream in a native four-message group before it returns any plaintext from that group. A mismatch clears all processed batch output and returns the existing unified rejection error.
- The existing two-worker `MTProtoPool` Open path now clears packet and payload output for all Open streams if any stream fails. This preserves a usable independent-message pipeline without releasing mixed authenticated and rejected results.
- Differential batch tests compare four, six, and eight streams at 16 B and 4 KiB with sequential Seal/Open. Authentication-rejection tests verify batch and pool clearing. `FuzzMTProtoBatch` exercises the new Seal/Open batch path.
- Linux/KVM A/B/A/B count-20 batch measurements are retained with the delivery evidence and a benchstat summary. The host-only four-stream 4 KiB sample showed Seal at 21.30 µs batched versus 30.13 µs sequential, and Open at 21.34 µs versus 31.39 µs, both with zero allocations. The grouping executes four independent AES/IGE streams in the accelerated varied-key kernel; no Zen 4, Windows, or bare-metal conclusion is made.
- SHA-NI remains selected by the existing runtime dispatch for message-key and derivation SHA-256 blocks. No speculative goroutine overlap was retained: it would add synchronization or allocation overhead on the two-vCPU host and was not required by the measured multistream path.

## Dispatch checkpoint D

- `GTG_KERNEL` accepts `purego`, `aesni-reference`, `aesni-folded`, `vaes2`, and `vaes4` on amd64. It is an explicit test and measurement override: automatic selection remains AES-NI-gated and keeps the folded default, while `purego` clears every native dispatch hook.
- `vaes2` is a two-independent-stream varied-key IGE routine. It requires AES, XSAVE, OSXSAVE, AVX, AVX2, VAES, and enabled XMM/YMM XCR0 state. `vaes4` additionally requires AVX-512F and enabled AVX-512 XCR0 state, and runs four independent varied-key streams. An unavailable VAES request keeps the folded AES-NI path rather than issuing an unsupported instruction.
- The vector paths are used only by the public varied-key batch operations. Their AES rounds are lane-packed from independently expanded keys; ordinary single-message IGE retains its existing folded AES-NI path and portable fallback. Two- and four-block same-message IGE decrypt unrolling is not an independent AES chain because plaintext feedback remains serial.
- Forced subprocess tests run a static AES-IGE known-answer vector, AES/reference differential round trips, 4 KiB multi-block varied-key encrypt/decrypt, and in-place destination coverage for each dispatch request. Direct batch tests cover two, four, six, and eight streams, both directions, and zero hot-path allocations. The portable path remains available on every architecture.
- Linux/KVM default-GOGC A/B/A/B count-20 screening at four KiB retained the VAES routines as correct, force-selectable target-specific kernels but did not select either by default. On this constrained Intel VM, two-stream VAES was about 73x to 81x slower than folded AES-NI and four-stream AVX-512 VAES about 134x to 141x slower for the four-stream rows, with zero allocations in both arms. This result is host-specific and makes no Windows, Zen 4, or bare-metal speed claim.
- `core.Kernel` and `core.KernelVariants` expose the selected dispatch identity and available request names through the public `ige` package. The dispatch benchmark covers 16 B, 4 KiB, 64 KiB, and 1 MiB in both directions, and subprocess tests force every available override through a full round trip. `FuzzIGEVariedBatch` covers two, four, six, and eight varied-key streams in both directions; tails retain the checked scalar path.

## Output-overhead checkpoint E

- Fresh allocating output was measured separately from caller-buffer IGE without unsafe runtime hooks or a hidden buffer pool. Linux/KVM A/B/A/B count-20 at 4 KiB measured caller-buffer encrypt at 3.270 µs and fresh allocation at 5.703 µs; at 1 MiB it measured 852.0 µs and 2.392 ms. Caller buffers remained zero allocation; fresh form was exactly one allocation and the body size per operation.
- No allocation-elision change was retained. Reusing a caller-visible allocation or retaining it in a hidden pool would change ownership, lifetime, or zeroization behavior. The public caller-buffer API remains the safe high-throughput form, and benchmark comparisons record allocating and caller-buffer forms separately.

## Current work order

1. Complete varying-key IGE batch selection, dispatch controls, and target-host kernel investigation.
2. Audit schema regeneration and extend transport lifecycle, update handling, and recovery paths with protocol-level tests.
3. Extend GTG-bench kernel reporting, timer verification, and worker-series credibility independently of GTG source.
4. Run fuzz, full-package cross-build, scans, and release packaging after each additional checkpoint.
5. Keep benchmark work in GTG-bench only; do not add external-comparison material to GTG.

## Delivery checkpoint F

- Final Linux validation with Go 1.27.4 and `GOGC=20` passed: single-worker package tests, vet, assembly declaration vet, and race tests. Bounded ten-second fuzz campaigns passed for direct IGE, varied-key IGE batch, and MTProto Seal/Open batch paths.
- CGO-disabled package builds passed for Linux amd64 and arm64 plus Windows amd64 and arm64. These are compile checks only; they do not substitute for Windows execution.
- `git fsck --full`, staged-diff checks, next-branch author/committer checks, and full-history tracked-blob and commit-message scans for prohibited comparison names passed. `main` and tags remained unchanged.
- Final benchmark evidence remains bounded to the Linux Intel KVM host. It is not a claim about Zen 4, Windows, or bare-metal behavior.

## Required verification before any delivery

```text
go test -p 1 ./... -count=1
go vet -p 1 ./...
go vet -asmdecl ./core
GOGC=20 go test -p 1 -race ./... -count=1
```

Additional fuzz, cross-build, static scans, and live checks are tracked as work is added.

## Live verification recovery checkpoint

- The verified recovery input contains GTG `next` at `147a4da39063d57d3c6b87550d2e8f7aa8cb4984`; the expected later object is not present in the input or public remote. The checked public `next` ref advertises that same recovery revision. Local work continues from the verified archive on `next` only; no push occurred.
- Integration-tagged MTProto checks now read only the permitted API, bot, and chat environment names. The extra live-toggle and endpoint environment names were removed. `scripts/live-check.sh` exits successfully when the required bot values are absent and otherwise runs the bounded integration package set.
- No permitted live environment values were set for this run. Live verification is therefore not verified live, with no network or chat action performed.
- The recovered checkpoint predates the Bot HTTP API and unified runtime work requested for live parity. Their live scenarios are explicitly incomplete rather than represented as available.

## Session service recovery checkpoint

- Future-salt values now have bounded interval storage, deduplication, server-time selection, and parser coverage for incoming `future_salts`. A `bad_server_salt` updates the active salt through the same service path.
- Public request encoders now exist for future salts, drop-answer, destroy-session, state, resend, all-info, and context-bounded ping-delay-disconnect. Service-ID vectors reject empty, zero, and over-bound input. The irreversible auth-key operation requires an explicit confirmation value and is not invoked by tests.
- A local net.Pipe peer test covers retry after `bad_server_salt`, duplicated/reordered `future_salts`, and a response without an acknowledgement. The recovered checkpoint still has no vault integration for future salts, proactive refresh scheduler, replay store, or exhaustive reordered/lost-ack matrix. These items remain incomplete and are recorded in `docs/SESSION.md`.

## Decoder fuzzing recovery checkpoint

- The ordinary dynamic decoder fuzz target no longer imports the generated codec benchmark dependency. The benchmark source is opt-in behind the `benchmark` build tag, while the fuzz target builds a 97-declaration schema with flags, vectors, fixed integers, scalar byte/text values, and nesting.
- A single-worker ten-minute dynamic decoder campaign completed 17,931,797 executions after the reduced-registry split, without a panic, failure, or retained crash input. The target compiled and ran under the constrained host budget.
- The complete generated-schema target is isolated behind `fullfuzz`; `docs/FUZZING.md` records the command for a larger owner machine. The reduced registry is now an independent `internal/tlfuzz` package. Typed reduced-schema generation and the absent Bot API/Fake-TLS/WebSocket boundaries remain incomplete in the recovered checkpoint.

## Bot API generation checkpoint

- Added `botapi`, a context-first Bot API client with bounded JSON and multipart requests, upload/download limits, proxy support, retry-after handling, long-poll update retrieval, a secret-token webhook handler, strict response envelopes, and dynamic retention of unknown result fields.
- `cmd/botapigen` now fetches the official Bot API document, records normalized type/method specifications and source digest/revision, and deterministically generates field-shaped object/request structs, method names, and the catalog. The catalog currently records 387 types and 185 methods. The scheduled workflow creates a review branch and pull request when this source changes.
- Local `httptest` coverage exercises malformed and error responses, retry-after, cancellation, multipart upload, download paths, update payloads, webhook secret verification, generated catalog lookup, and deterministic regeneration.
- The generated parameter surface uses named dynamic parameter maps to preserve Bot API unions and forward-compatible fields. Fully field-shaped generated request/result structs, live Bot API execution, and a unified runtime remain incomplete and are not claimed here.

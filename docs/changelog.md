# Changelog

## v0.0.1 — initial public release

First published version of GTG. By owner decision the repository history
is a single squashed commit; earlier internal history and tags are not
part of the repository.

- dynamic TL core with no code generation: the schema (layers 236/237) is
  pulled and compiled at runtime; new Telegram methods need no
  regeneration and no client rebuild
- MTProto 2.0 transport: packetBox/Stream framing, coalesced writes,
  writev descriptor reuse, race-safe WebSocket transport
- Bot API client: pooled JSON buffers, zero-reflection OK envelope,
  single-pass update dispatch, polling and webhook
- hot paths: compact `tlpack.Value`, zero-alloc `EncodeTo`/
  `DecodeWithArena`, AES-NI/SHA-NI crypto with L1D-tiled IGE
- independent KEM registry (ml-kem-768, x25519, hybrid-mlkem768-x25519);
  GTS2 session storage, GTVL secret vaults, and SRP for 2FA
- turbo lanes: parallel file transfer up to 8 lanes with file-DC dialing
  and socket-break resilience
- schema auto-refresh per transport: independent MTProto and Bot API
  schedules, atomic snapshot swap, an invalid schema never replaces the
  active one
- tests live in the `tests` branch; the audited corpus gates every change
  through CI (plain and race suites)

Known external blocker: user-session login is implemented, but the test
session was revoked server-side (PHONE_CODE_EXPIRED).

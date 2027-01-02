# Crypto agility

Goal: when (not if) an algorithm in this library is weakened, the replacement
is a new file plus one registration line — not a rewrite. Nothing here claims
to be unbreakable; a break of the underlying primitive is not something this
library can prevent. The value is replaceability, a recorded algorithm
version, and a forced migration path.

## What is replaceable

| concern | interface | built-ins (registry IDs) |
|---------|-----------|--------------------------|
| vault AEAD | `crypto.AEAD` (Seal/Open) | `aes-256-gcm` v1 |
| vault KDF | `crypto.KDF` (Derive) | `argon2id` v1, `pbkdf2-sha256` v1 |
| standalone KEM | `crypto.KEM` (Encapsulate/Decapsulate) | `ml-kem-768`, `x25519`, `hybrid-mlkem768-x25519` |
| hashes | `crypto.Hash` (Sum) | `sha-256` v1, `sha-1` v1 |

## What is NOT replaceable

MTProto protocol primitives are fixed by Telegram: SHA-1 and SHA-256 inside
the MTProto key/message-key derivation, and the protocol's own constructions.
They are registered for completeness but swapping them would break wire
compatibility with Telegram; the rule is: protocol primitives never change.

## How to add or swap an implementation

1. Implement the interface in a new file under `crypto/`.
2. In `init()` (or at startup): `crypto.RegisterAEAD("aes-256-gcm-siv", 1, factory)`.
3. To make it the writer default: `crypto.SetDefaultAEAD("aes-256-gcm-siv")`.

These defaults select algorithms for callers that ask the registry for its
defaults. The session writer does not: it writes AES-256-GCM and Argon2id.
The GTS2 v3 session reader resolves the algorithms recorded in the store;
v2 files use the implicit AES-256-GCM and Argon2id identifiers. The
separate `vault` package uses its own GTVL symmetric format.
See [session storage](session.md) before choosing an API.

## Versioning and downgrade

Each registered implementation carries an algorithm version. The container
header (`crypto.Header`) records the format version plus the algorithm IDs.
A reader accepts the format versions it implements and recognizes registered algorithm IDs; unknown or future formats are rejected.
Writing an older format version than `crypto.FormatVersion` is refused with
`ErrDowngrade` unless `Options{AllowDowngrade: true}` is set explicitly.
An unknown algorithm ID in a header fails with `ErrUnknownAlgorithm`, never a
panic (fuzzed in `FuzzParseHeader`).

## Migration path (documented requirement)

Old vault (v2, implicit algorithms) -> open with any tool version that has
the registry entries for `aes-256-gcm`/`argon2id` -> next save writes v3 with
explicit IDs. In v3, changing which algorithms are written by the session
package requires a writer change; changing a registry default is not enough.
A fixed synthetic GTS2 v2 fixture is covered by `TestLegacyStoreVersionReadable`.
Reading it does not rewrite it; an explicit update writes v3 and preserves
its active account and records. This is not a test of a real user’s file.

## Runtime substitution (tested)

`TestRegistryRuntimeSwap` registers new AEAD+KDF at runtime and round-trips.
`TestOldEnvelopeSurvivesDefaultSwap` seals with the default, switches the
default at runtime, and the old envelope still opens via its recorded IDs.
`TestDowngradeRefusedWithoutFlag` checks the explicit writer opt-in.
`FuzzParseHeader` exercises the parser on sampled inputs; a bounded run is not proof that every input is handled.

## Post-quantum KEM and hybrid mode (stage 4S)

Implementations registered through the same KEM registry:

| ID | kind | notes |
|----|------|-------|
| `ml-kem-768` | post-quantum KEM | circl (Cloudflare, BSD-3), FIPS-203 ML-KEM |
| `x25519` | classical KEM | ephemeral ECDH, stdlib crypto/ecdh |
| `hybrid-mlkem768-x25519` | hybrid | shared = SHA-256("gtg/hybrid-kem/v1" || pq || classical); both halves must agree |

Call `ResolveKEM` explicitly when an application needs encapsulation.
A KEM identifier in a generic GTC1 header is metadata, not a key exchange.
`crypto.Seal` and `crypto.Open` are password APIs; neither encapsulates with a
recipient public key. GTS2 v3 session records do not accept a nonempty KEM
field. GTVL vault files, MTProto traffic, and compiled executables do not
acquire post-quantum protection by registering a KEM.

`crypto/kem_test.go` tests individual KEM operations and header serialization
separately. It is not a test of a KEM-encrypted session or a binary obfuscator.

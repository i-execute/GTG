# GTG Security

## Threat model

GTG assumes the process can be compromised: a CVE in the media stack, a
malicious or compromised Telegram server, or a hostile network path. The
library is built so that a compromise does not hand over long-term secrets
for free: sessions, tokens and key material live in an encrypted vault and
are handled as `vault.Secret` values that the caller reads and destroys.

## Fundamental limit

A debugger run with sufficient privileges over the live process is a
fundamental boundary for any userspace software: keys, plaintext and
tokens are in memory by design while the app works. Users who face a local
privileged adversary need OS-level protections, not a Go library.

## Vault

The `session` package writes encrypted GTS2 account stores; the separate
`vault` package writes GTVL secret vaults. Neither file writer uses a KEM.
GTC1 is a generic `crypto` envelope, not the format of either store. See
[crypto agility](crypto-agility.md) for the distinction between an envelope
header and a standalone key-encapsulation operation.

## 2FA and passwords

Two-factor authentication is not a facade in GTG: SRP uses the full
PBKDF2-HMAC-SHA512 / HMAC-SHA256-Ex / ModExp (2048-bit) chain from the
specification, with a fixed validation of the peer prime and a
verification of the shared secret.

## Credentials

Keep bot tokens, API hashes, signing keys and user secrets outside
binaries: in the encrypted vault or in server-side environments. Do not
place credentials in logs, source, generated artifacts or test fixtures.

## Limits, honestly

Encrypted local storage and key hygiene raise the cost of post-compromise
analysis and buy time: time to detect, revoke keys, patch. They are a
threshold, not a wall — no userspace library can protect secrets from an
attacker who controls the machine.

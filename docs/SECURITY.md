# Security model and release review

## Assets and trust boundaries

The primary assets are authorization material, long-term and temporary key bytes, session identifiers, server salts, encrypted vault contents, and plaintext payloads. Callers own credential acquisition, peer authorization, server selection, transport establishment, filesystem permissions, and process isolation. Telegram servers and networks are untrusted transport peers until protocol authentication succeeds.

GTG keeps secrets in caller-provided memory only where possible, clears selected transient buffers on destruction, and provides an encrypted local vault. It does not log credentials. Live checks consume only the documented environment variable names and must not persist values or chat identifiers.

## Covered properties

- TL decoding is bounded by explicit input, byte, vector, and nesting limits.
- Encrypted packet helpers verify authenticated MTProto payloads before accepting plaintext.
- Vault file operations use a lock-file protocol and platform-specific memory/file handling.
- Dynamic unknown constructors preserve opaque data rather than being treated as typed messages.
- Irreversible auth-key destruction requires an explicit confirmation value.

## Non-goals and residual risk

GTG is not a complete client, account-security product, sandbox, key-management service, or guarantee against a compromised host. It does not claim live interoperability for unavailable paths, resistance to memory disclosure, protection from a malicious caller, metadata privacy, denial-of-service resistance beyond documented parser bounds, or protocol safety for unimplemented lifecycle recovery paths. AES-IGE is part of MTProto compatibility and not a recommendation for new protocol designs.

## Release review

A release candidate requires:

1. dependency and schema-lock review, including digest verification;
2. static checks, tests, race checks, bounded fuzz evidence, and platform cross-builds recorded with their limits;
3. review of exported API changes and generated schema diff;
4. secret-pattern and prohibited-term scans of reachable blobs and new commit messages;
5. archive, bundle, checksum, and clean-unpack verification;
6. a documented disposition for every unexecuted live, platform, or hardware validation.

Report vulnerabilities privately to the repository security contact when one is published. Do not include credentials, session data, or live chat identifiers in an issue or reproduction.

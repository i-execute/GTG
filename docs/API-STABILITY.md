# API stability policy

GTG is pre-1.0 foundation software. The policy applies to exported Go identifiers in released tags; source on `next` remains development material until its validation status is documented.

## v0.2 contract

For a published `v0.2.x` tag, package paths and exported identifiers documented in package documentation are stable for source-compatible use within the `v0.2` line. Additive identifiers are permitted. A removal, signature change, behavioral tightening, or change to exported serialized data requires a new minor pre-1.0 release and a migration note.

The following are intentionally outside that promise:

- all `internal` packages and generated implementation naming;
- unexported fields, binary layout, timing, allocation counts, and assembly dispatch choice;
- network behavior that is marked unverified in `docs/LIVE.md`, `docs/SESSION.md`, or `docs/limitations.md`;
- schema-dependent generated Telegram constructors, which can change only through the checked schema-update workflow and its lock-file review;
- experimental lifecycle APIs added after the recovery checkpoint, including incomplete service recovery behavior.

## Compatibility review

Before release, maintainers must run `go vet`, the test and race suites, the local examples proof, schema regeneration checks, and public API diff review against the prior tag. A migration section is required for any exported API removal or semantic change. Deprecated entry points remain available for one minor pre-1.0 line unless a security correction requires earlier removal.

Examples are executable documentation. Their output is checked locally by `scripts/check-examples.sh` and in CI. They do not use a Telegram account or network service.

## Versioning and generated surface

The module follows semantic import versioning. Until `v1.0.0`, a minor release may contain breaking changes with a migration note. Schema generation is reproducible from the lock file; a lock or generated-surface change is reviewed as an API-affecting change even where the Go compiler cannot identify it automatically.

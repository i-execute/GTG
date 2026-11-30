# v0.2.0 release checklist

No tag is created by this checklist.

## Required before a tag

- [ ] Confirm the final source head, author/committer identity, clean worktree, and no change to `main`.
- [ ] Review `docs/API-STABILITY.md`, `docs/SECURITY.md`, `docs/LIVE.md`, `docs/SESSION.md`, and `docs/limitations.md` for accurate completed and incomplete claims.
- [ ] Run tests, vet, assembly declaration vet, race checks, bounded fuzz campaigns, goleak checks where applicable, and supported cross-compiles.
- [ ] Run `scripts/check-examples.sh` and retain its local-only proof.
- [ ] Regenerate or verify the schema lock and review generated diffs.
- [ ] Complete the live validation only with supplied environment values, then redact all reports.
- [ ] Complete the service-frame loss, duplicate, reorder, persistence, and proactive-renewal matrix.
- [ ] Complete the full generated-schema fuzz campaign on the intended memory-capable host.
- [ ] Review dependency, source, commit-message, secret-pattern, and archive scans.
- [ ] Build source archives and bundles, verify a rootless clean unpack, and record SHA-256 checksums.

## Candidate notes

The recovery work adds bounded live-check preparation, local future-salt interval handling, confirmation-gated destructive request encoding, and a reduced dynamic decoder fuzz target. It does not turn the foundation into a complete client. Each unchecked item above remains a release blocker for the corresponding claim.

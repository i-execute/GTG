# Releases

GTG is a Go library. Install a tagged module release with
`go get github.com/i-execute/GTG@v0.0.7`. That tag is the published baseline; it does not contain this untagged candidate. For local consumption, use the replacement instructions in [the README](../README.md). After a reviewed release really has been tagged and published, update the consumer's requirement and remove its local replacement. Do not invent a tag or move an existing one.

GTG is published as open source. Release tags and GitHub's automatic source archives are sufficient; do not attach prebuilt executables or publish application binaries from CI. Consumers build their own applications, then deploy the resulting executable, a service configuration and per-instance state separately. The source of the optional build command stays in `cmd/gtg-build`; a stale prebuilt root executable is not part of this candidate. This does not alter older Git history or releases. The existing v0.0.7 tag is lightweight; use annotated tags for future releases.

## Release once, refresh data independently

A compatible addition to Telegram's schema does not by itself require a new GTG tag. An existing executable can fetch and validate new TL descriptions or Bot API descriptors and invoke a new method through the generic API. A repository snapshot pull request updates what **future builds start with offline**; it does not update an offline binary or add named Go methods to one that is already built. Breaking wire changes, fixes to GTG itself, and new typed conveniences are code changes and should be released normally.

## Cutting a release

1. `git checkout main && git pull`
2. Full gate on that same revision: `sh scripts/test-essential.sh`,
   `go vet -p 1 ./...`, `sh scripts/test-essential.sh -race`,
   `GTG_KERNEL=purego go test -race -p 1 -count=1 ./core/...`, and
   `bash scripts/check-examples.sh`. Do not overlay historical tests or
   remove tracked source files. The root module gate does not include nested
   modules; templates with their own go.mod pin a separate GTG release.
   Run `sh scripts/test-readme-quickstart.sh` and `sh scripts/test-template-consumers.sh`
   after fetching the root dependencies. Both run offline with a temporary local
   replacement. Also run `sh scripts/test-module-consumer.sh` against the exact release tree to test a real Go module ZIP without a replacement. The template gate tests the bot and userbot rich-message packages
   and the userbot vault lock against this checkout. It also checks that both source factories choose the official TDLib origin on the new library. Their separately versioned historical v0.0.3 dependency keeps its original Desktop tracker; the candidate discovers TDLib support automatically without breaking the older API. It does not start either
   bot or exercise Docker, databases, or Telegram.
3. Record what worked on this exact candidate before calling it release-ready:
   - **Build and schema:** verify the source ZIP against the Git tree, then run the
     standalone consumer and the native Go module consumer. Keep the executable
     unchanged while applying new TL and Bot API definitions. These are local
     compatibility checks, not a connection to Telegram.
   - **Three live clients:** with operator-approved test accounts, confirm
     the expected bot identity through the HTTP Bot API, the expected bot identity
     through MTProto, and the expected user identity through MTProto. Reuse
     dedicated authorized test sessions when appropriate. These identity checks
     do not require sending messages, changing an account or running the entire
     historical battery. If an operation that writes to a chat is desired, get
     explicit approval for that test chat and the planned cleanup first.
   - Record the exact tree, toolchain, UTC date and pass/fail/not-run per client.
     Do not put credentials, session files or private chat identifiers in the
     report. A historical result in [live checks](live.md), a fixture, or a
     passing compile is not a new live result. Without current evidence for all
     three clients, keep the full-support verdict at **release candidate** and
     say which checks remain. No account checks belong in the daily Actions.
4. Only when the maintainer authorizes a source release, tag and push the
   reviewed revision: `git tag -a vX.Y.Z && git push origin main vX.Y.Z`.

The only scheduled repository jobs are daily TDLib (04:17 UTC) and Bot API (07:17 UTC) refreshes. They propose validated source data in pull requests; no binaries are published. A separate Node workflow renders the README after its inputs change on main rather than starting a third daily build. The refresh gates rebuild
the embedded runtime bundle from tracked TL inputs, and regenerate the
Bot API catalog and lock from the tracked official documentation page. This verifies
the checked-in files without contacting Telegram, not the current state
of Telegram servers. For local checks run `sh scripts/test-refresh-schedule.sh`, `node --test scripts/test-render-readme.mjs`, and `python3 scripts/check-source-only.py`. See [API review](api.md).

### Enable and observe the snapshot jobs

The workflows intentionally run only in `i-execute/GTG` on `main`. Keep `main` as the default branch and enable Actions. Under **Settings > Actions > General > Workflow permissions**, the repository or organization must permit **Allow GitHub Actions to create and approve pull requests** for the proposal step. The workflow token requests only the permissions declared in each workflow; these scripts create proposals but do not approve or merge them. Do not enable tokens with write access for pull requests from forks.

Use **Actions > schema-update** or **Actions > botapi-update > Run workflow** on `main` for a manual check. An unchanged snapshot needs no PR. If a valid change has a branch but no PR because creation was denied, correct the repository permission and rerun. Never treat a green fetch as evidence that `main` was changed. Scheduled runs can be delayed; in a public repo GitHub disables schedules after 60 days without repository activity. Re-enable the affected workflow in Actions if needed. See GitHub’s [workflow permissions](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/enabling-features-for-your-repository/managing-github-actions-settings-for-a-repository#preventing-github-actions-from-creating-or-approving-pull-requests) and [schedule event](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#schedule).

## Runtime source pins

The daily MTProto refresh workflow calls `scripts/update-tdlib-runtime.sh`. It resolves one TDLib commit, fetches the two TL inputs and `Version.h` at that same commit, checks the layer and raw file sizes/SHA-256, then rebuilds the offline bundle. Source-only commits with unchanged wire inputs do not dirty an already verified pin. Keep `schema/runtime.lock.json`, the bundled sources, `schema/provenance/Version.h` and the generated bundle together. `schema/builtin_wire.tl` contains separately reviewed protocol envelope declarations; it is not mislabelled as downloaded TDLib content. `schema/telegram.lock.json` belongs to the optional legacy static generator, not the runtime.

To check the committed provenance without network access, run `sh scripts/test-tdlib-runtime-proof.sh`. `--from-cache CACHE LOCK VERSION_H` accepts an already trusted local checkout/cache, verifies all three raw digests and rejects a downgrade. Matching a locally supplied lock is an integrity check, not an independent origin signature. The CI network fetch uses canonical HTTPS URLs at the fixed upstream commit. The Bot API catalog separately uses the official Telegram Bot API documentation, not TDLib's client-only `td_api.tl`.


The snapshot workers use content-addressed branches. A matching existing pull request, including a deliberately closed one, is not reopened. If creating a pull request failed after its branch was pushed, a rerun resumes only when the complete branch tree matches the validated candidate. No workflow force-pushes or auto-merges these snapshots. The [standalone release gate](module-release-test.md) checks dynamic adoption in an unchanged consumer binary.

An application that must inspect historical data can explicitly open a previously verified older cache in offline mode with lower-layer acceptance enabled. Pinned mode means the bundle built into that executable, not an arbitrary cache revision. The active dynamic schema uses the selected layer's IDs and fields; it does not pretend a removed application method still exists. Keeping an older schema does not guarantee a current Telegram server will accept it.

## Full template executables

Run `sh scripts/test-template-builds.sh pinned` to compile the complete bot and userbot commands with their own dependency pins. Run `sh scripts/test-template-builds.sh checkout` to compile both commands with the candidate library instead. Their module and checksum files stay unchanged. These gates need their nested Go dependencies in the cache (or an authorized Go module proxy on a first run); set `GOPROXY=off` for a repeatable offline run after download. They verify the selected dependency, link both executables and run the nested packaging checks with the same temporary module file, including the builds of copied fixtures. Release-check builds omit VCS stamping so a source ZIP needs no usable Git metadata. These checks do not start Telegram, Docker, or a database.

## Source ZIP

List tests and fixtures from Git with `git ls-files -- '*_test.go' '*/testdata/*'`; do not maintain a second handwritten inventory. To reproduce the release handoff archive, export an exact tree with the same Git version, UTC timestamp, prefix and compression level:
```sh
tree=$(git rev-parse --verify 'HEAD^{tree}')
TZ=UTC git archive -6 --format=zip --prefix=GTG/ --mtime=2000-01-01T00:00:00Z -o GTG-source.zip "$tree"
python3 scripts/verify-source-archive.py "$tree" GTG-source.zip
sha256sum GTG-source.zip
```

Record both the tree ID and the ZIP digest. Changing compression, timestamps, archiver or compressor version can change the ZIP digest even when all tracked bytes and modes still verify. GitHub's automatic archives are not expected to match this handoff digest. Verification compares tracked names, executable modes and the contents of every file with Git, not just the test count. The verifier also checks the source-only policy on the same immutable Git blobs, not just the ZIP or the current checkout. To run that policy separately, use `python3 scripts/check-source-only.py --tree HEAD`. Known credential and session paths are rejected by name before inspecting their contents, even if they were force-added. Public samples such as `.env.example` remain permitted; the filename check does not discover arbitrary secrets embedded in ordinary code. The no-argument check remains useful for generated changes in a checkout. Run `python3 scripts/test-source-only.py` and `python3 scripts/test-source-archive.py` for their offline regression cases.

To build and independently exercise an ordinary, source-free application deployment, see [Deploy a single Go executable](standalone-example.md).

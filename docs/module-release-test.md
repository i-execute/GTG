# Test a published-module-shaped build

Run `go mod download` followed by `sh scripts/test-module-consumer.sh` in a Git checkout. An optional argument selects a specific Git tree or commit; the default is HEAD. The gate uses Go, Git, Python 3 and a populated local Go module download cache. It never tags or pushes the working repository.

The gate resolves a synthetic version from a temporary local bare Git repository, uses the native Go module archive, and builds an independent program without a module replacement. After the build it creates previously unseen TL constructors, TL methods and Bot API method names. It swaps in two consecutive synthetic schemas/catalogs and compares request and response bytes to an independent encoder. A local HTTP transport exercises Bot API dispatch and catalog refresh; no Telegram account or network is required. The executable's hash must stay unchanged.

This checks the dynamic API. Generated, statically named Go methods do not change inside an existing binary. A future Telegram transport change or an incompatible wire format can still require a new release. No claim is made here about live Telegram connectivity.


Concurrent Bot API updates are ordered by invocation, including the read of a supplied JSON document. A slow old request cannot replace a newer successfully validated catalog: it returns `botapi.ErrCatalogSuperseded`. Failed or canceled attempts do not replace the active catalog or discard an already-running valid candidate.

For a real scheduler tick without Telegram, run `sh scripts/test-wallclock-catalog.sh`. The probe starts 16 independent Bot API clients with the same in-process HTTP transport and a copy of the frozen documentation page containing one new, runtime-named method. It checks that this descriptor is absent at startup. After a real minute tick, the same running process must see the required parameter and each client must call that newly discovered method against the fixture exactly once. It requires a single documentation fetch, no unexpected destinations and closes all clients. No manual refresh, real Telegram requests or host network are involved. This can take about 65 seconds. Manual `RefreshCatalog` calls remain explicit requests. Scheduled calls with different HTTP clients do not share an in-flight operation; one closed bot does not cancel other surviving clients' opportunity to refresh.

Official Bot API catalog fetches follow HTTPS redirects only within the original origin and retain the previous active catalog if the source cannot be validated. A caller-supplied HTTP client may reject additional redirects. The on-disk generator uses the same source policy.

The selected Git tree supplies the standalone consumer source, checksums and frozen documentation page; unstaged edits in the working copy do not substitute a different consumer. The download test checks the actual Go module ZIP for the embedded sources, runtime provenance and catalog. Go intentionally excludes nested modules, including the bot and userbot template applications; use the complete repository source ZIP to build those templates.

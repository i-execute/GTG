# Deploy a single Go executable

GTG stays an open-source Go library under its [existing license](../LICENSE). The source-free deployment described here is the developer’s downstream application binary, not a change to GTG’s license, visibility or source distribution. You do not need to run GTG as a separate service. Build the **application** that imports it. The example below is an offline schema inspector. It starts with the embedded TL and Bot API catalogs, accepts explicitly supplied updates over standard input, and needs no bot token.

## Build and run

From a checkout, with the Go toolchain and verified dependencies available:

```sh
deploy=$(mktemp -d)
CGO_ENABLED=0 go build -mod=readonly -trimpath -buildvcs=false -o "$deploy/schema-inspect" ./examples/schema-inspect
cd "$deploy"
printf '%s\n' '{"op":"status"}' '{"op":"find-bot","name":"getMe"}' | ./schema-inspect
```

The first JSON line reports the embedded layer and catalog sizes. The second reports the method and parameters. You can copy just the executable to another machine with the **same operating system and CPU architecture**. On Windows, use an `.exe` build and run it with PowerShell. A binary does not become portable across operating systems. Ordinary live network clients may also need system CA certificates, network access and separately configured credentials; this offline example needs none of those.

## Inputs

Supply one JSON object per line. Updates are **trusted local input**, apply to this process only, and are not requests to Telegram. On restart the embedded catalog is used again.

| Operation | JSON fields | Response |
| --- | --- | --- |
| `status` | none | Active layer, number of TL declarations, Bot API method count and revision |
| `find-tl` | `name` | Name, hexadecimal ID, result and function marker; `found:false` when absent |
| `find-bot` | `name` | Method metadata or `found:false` |
| `load-tl` | positive `layer`, complete `tl` text | Installs a compiled schema; a lower layer is rejected |
| `load-bot` | normalized `catalog` object | Installs a validated catalog; a rejected update retains the previous one |

Use the [normal refresh and provenance workflow](schema.md) when consuming an upstream release, not arbitrary TL text from an untrusted source. For a deployed client that actually issues a new generic call, see the separate [published-module consumer test](module-release-test.md).

## Repeat the deployment test

```sh
python3 scripts/test-standalone-example.py
```

Run that command from the checkout. Add `--output /path/outside/the/checkout/schema-inspect` only if you want to retain the tested executable. This builds the host example, puts the single executable into a new deployment directory, launches it with an empty home and no toolchain in its PATH, generates two previously unknown TL/Bot API descriptions **after** compiling, and checks discovery and rejection cases. The binary checksum must not change. On non-root POSIX runs the executable and its deployment directory are read-only; a separate private home remains available for state. Root runs do not establish this permission check. On Linux, if `readelf` is available, the test also checks for shared-library dependencies. It does not remove a working checkout, run on physical devices or contact Telegram. No traces of system calls are claimed.

The standard Go toolchain is sufficient. `CGO_ENABLED=0` avoids a cgo dependency for this example. `-trimpath` omits build directory paths and `-buildvcs=false` omits VCS stamping; neither encrypts executable code or makes it impossible to reverse engineer. The Go version and module build information may remain inspectable with `go version -m`. Keep source code in a private backup, even when deploying binaries only. Do not rely on the binary to hide credentials.

## Keep the process and each user's data separate

Shipping an executable instead of a checkout keeps source files off the deployment host. It is not a boundary between users, and it does not fix a vulnerability shared by copies of the same version.

- Run the app as an unprivileged service account, not root. Keep the executable and its parent directory read-only to the service. Give the service write access only to its own state directory.
- Give independent users or tenants independent processes and state: separate OS identities when isolation matters, separate session stores, schema caches, application databases and logs. A new process sharing the same writable directory or database credentials is not isolated.
- Keep secrets out of the executable, source tree and logs. Supply tokens or session credentials from a per-instance secret store or owner-only file. On Unix, use private directories (mode `0700`), files (mode `0600`) and `umask 077` for newly created state. Use equivalent per-account ACLs on Windows.
- If managing a Linux systemd unit, set a dedicated `User=`, `NoNewPrivileges=yes`, `PrivateTmp=yes` and a private writable `StateDirectory=` for that instance. Check network and filesystem requirements for your application before applying additional restrictions.
- Track the deployed version and checksum. When a shared library flaw is fixed, rebuild and replace every affected application binary, then verify its version. Independently revocable credentials and separated state reduce the scope of a compromise; they do not stop the same bug affecting other deployments. Retain private backups and a rollback version without copying secrets into a release ZIP.

## Release integrity

For repeatable builds, record the exact Git tree, Go toolchain version, target OS/architecture and build flags. Check downloaded module contents with `go mod verify` and keep `go.sum` under version control. Rebuild the same tree with the same toolchain and flags, then compare the two files with `cmp`. Do not assume a binary built with another compiler version has the same checksum.

On a trusted release machine, create a checksum and sign the checksum file with your established release-signing key. This example uses standard GnuPG and GNU coreutils; it does not create a key, publish a tag or upload anything:

```sh
sha256sum schema-inspect > SHA256SUMS
gpg --local-user "$RELEASE_FINGERPRINT" --armor --detach-sign --output SHA256SUMS.asc SHA256SUMS
```

On the target, use a dedicated keyring containing only the maintainer's release public key. Verify its full fingerprint through an independent trusted channel first; do not trust a key shipped with an unknown download.

```sh
gpgv --keyring /absolute/path/to/trusted-release-keyring.gpg SHA256SUMS.asc SHA256SUMS
sha256sum -c SHA256SUMS
```

Check that **both** commands succeed before installing. A checksum by itself detects accidental damage but does not authenticate its publisher. A signature attests to the signed bytes, not the absence of bugs. On an x86 Linux kernel that supports 32-bit execution, `python3 scripts/test-standalone-example.py --linux-386` also builds and actually runs the 32-bit example; that is not a test of another OS or physical device. On Linux without native 32-bit support, add `--qemu-i386 /usr/bin/qemu-i386` if you already have the trusted QEMU user-mode emulator. The gate labels that result as emulated, not native. It never installs an emulator or changes system-wide binfmt settings.

## Optional Linux service for your own application

The [systemd template](../examples/deploy/systemd/gtg-app@.service) starts your downstream **long-running** program, not GTG itself or the one-shot schema inspector. Build the application first. On the deployment host install its executable as root-owned, mode `0755`, at `/opt/gtg-app/alice/app`; the directories above it must not be writable by the service. Put the template at `/etc/systemd/system/gtg-app@.service`. No source tree or Go toolchain is needed there.

An instance such as `gtg-app@alice.service` uses the non-root identity `gtg-alice` and writes inside `/var/lib/gtg-alice`. Use a short lower-case identifier per independent tenant and do not reuse an existing system account or state directory. A second instance such as `bob` gets its own identity and data directory. This is a system-manager unit, not a user-manager unit.

Keep tokens and session data **out of the template and binary**. For an application that reads a token file, create a root-only source file and add an instance drop-in at `/etc/systemd/system/gtg-app@alice.service.d/credentials.conf`:

```ini
[Service]
LoadCredential=bot-token:/etc/gtg-app/alice/bot-token
```

The program reads the file named `bot-token` under `$CREDENTIALS_DIRECTORY`. This does not populate a `BOT_TOKEN` environment variable automatically. Configure other instances with their own secret; omit this drop-in for apps that do not use a bot token. On the target, run `systemd-analyze verify gtg-app@alice.service` after installing the actual program, then reload the service manager and start only that instance. Check `systemctl status gtg-app@alice.service` and application-level readiness separately; parsed unit syntax does not mean the service or Telegram is reachable. See [systemd.exec](https://www.freedesktop.org/software/systemd/man/latest/systemd.exec.html) for the execution and credential directives.

To check just the template, run `python3 scripts/test-service-template.py` on a Linux host with `systemd-analyze`. It validates two independent example paths under a temporary root. It does not configure or start a service. In a restricted container or on a machine without systemd, `python3 scripts/test-service-template.py --static-only` checks the instance paths and declared isolation settings without invoking systemd. This is a configuration check, not a substitute for verification on the deployment host.

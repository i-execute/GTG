# Local runtime examples

Run `bash scripts/check-examples.sh` from a local checkout. It disables automatic schema refresh and uses built-in schemas, local files or loopback HTTP fixtures. On a first build, Go may still need to download module dependencies. With the dependencies cached, use `GOPROXY=off bash scripts/check-examples.sh`.

| Example | Local proof |
| --- | --- |
| [`schema-inspect`](standalone-example.md) | JSON-lines schema inspection and trusted local updates in a standalone executable. |
| `packet` | Seal and open a packet locally. |
| `vault` | Save and reload a temporary vault file. |
| `local-fake` | Exchange a synthetic MTProto request and response entirely in memory. |
| `media-bot` | Route text and media updates from a local HTTP fixture. |
| `echo-bot` | Bot API long polling and send through an HTTP fake. |
| `inline` | Inline answer through an HTTP fake. |
| `callback` | Callback answer through an HTTP fake. |
| `files` | Multipart document upload through an HTTP fake. |
| `mtproxy` | Obfuscated proxy stream round trip. |
| `user-session` | Encrypted synthetic user-session store round trip. |
| `fsm` | Borrowed update and dialogue transition. |
| `webhook` | Runtime webhook handler through an HTTP fake. |

The local gate builds and runs all 13 examples using `go run`; it does not sign in to Telegram. GitHub Actions only refreshes the Telegram schema and Bot API catalog and renders the README.

# Local runtime examples

Every example is self-contained and performs no external network action.

| Example | Local proof |
| --- | --- |
| `echo-bot` | Bot API long polling and send through an HTTP fake. |
| `inline` | Inline answer through an HTTP fake. |
| `callback` | Callback answer through an HTTP fake. |
| `files` | Multipart document upload through an HTTP fake. |
| `mtproxy` | Obfuscated proxy stream round trip. |
| `user-session` | Encrypted synthetic user-session store round trip. |
| `fsm` | Borrowed update and dialogue transition. |
| `webhook` | Runtime webhook handler through an HTTP fake. |

`scripts/check-examples.sh` runs each example in CI after it has been built by `go run`. The examples use placeholder local data and do not inspect environment credentials.

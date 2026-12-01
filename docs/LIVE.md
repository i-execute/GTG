# Live verification

## Environment boundary

Live checks read only these environment values:

- `GTG_BOT_TOKEN`
- `GTG_CHAT_ID`
- `GTG_API_ID`
- `GTG_API_HASH`
- `GTG_STRING_SESSION`

Missing values cause a clean skip. Values are not logged, persisted, committed, or added to delivery archives. `scripts/live-check.sh` invokes the bounded integration suite only when the bot values are present.

## Current status

Live verification is **not verified live** in this checkout. The required environment values were absent. No network action, chat action, message action, or credential-derived output was performed.

| Scope | Status | Limit |
| --- | --- | --- |
| Plain bootstrap and encrypted ping | Prepared | Integration test requires API ID and API hash. |
| Bot MTProto authorization and restored session | Prepared | Integration test requires bot token, API ID, and API hash. |
| Bot chat message lifecycle | Prepared | Runs only with the supplied chat ID and performs bounded cleanup. |
| Bot HTTP API lifecycle | Prepared locally | The generated catalog and client have local HTTP-server coverage; external execution remains unverified until permitted environment values are supplied. |
| String-session user checks | Incomplete | No public string-session importer or bounded user-live runner exists in the recovered checkpoint. |
| Unified Bot/MTProto router event | Incomplete | The recovered checkpoint has no unified runtime package. |

## Operational limits

The existing MTProto message check targets only the supplied chat, attempts cleanup before and after its own fixed test messages, and has a 90-second parent context. The test must not be used with a chat value that has not been explicitly selected by the operator. No constructor candidates were observed because this checkout did not run a live scenario.

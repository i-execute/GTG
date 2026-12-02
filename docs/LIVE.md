# Live verification

## Environment boundary

Live checks read only these process-environment values:

- `GTG_LIVE`
- `GTG_BOT_TOKEN`
- `GTG_CHAT_ID`
- `GTG_API_ID`
- `GTG_API_HASH`
- `GTG_STRING_SESSION`

`GTG_LIVE=1` is required before any live test can act. Missing required values cause a clean skip. Values are not logged, persisted, committed, or added to delivery archives. `scripts/live-check.sh` invokes the bounded integration suite only when its required values are present.

## Current status

Live verification is **not verified live** in this checkout. No permitted environment values were observed for this continuation. No network action, chat action, message action, or credential-derived output was performed.

| Scope | Status | Limit |
| --- | --- | --- |
| Plain bootstrap and encrypted ping | Prepared | Integration test requires `GTG_LIVE=1`, API ID, and API hash. |
| Bot MTProto authorization and restored session | Prepared | Integration test requires `GTG_LIVE=1`, bot token, API ID, and API hash. |
| Bot chat message lifecycle | Prepared | Runs only with the supplied chat ID and performs bounded cleanup. |
| Bot HTTP API `getMe` | Prepared | `botapi.TestLiveGetMe` requires `GTG_LIVE=1` and a bot token; it makes no chat mutation. External execution remains unverified. |
| String-session user checks | Incomplete | No public string-session importer or bounded user-live runner exists in the recovered checkpoint. |
| Unified Bot/MTProto router event | Incomplete | The recovered checkpoint has no unified runtime package. |

## Runtime Bot API scenario

`runtime.TestLiveBotAPILifecycle` is integration-tagged and requires `GTG_LIVE=1`, `GTG_BOT_TOKEN`, and `GTG_CHAT_ID`. It performs one `getMe`, one send, one edit, and one delete of its own fixed message, with a 45-second parent context and deferred deletion. It never logs tokens or chat identifiers. This scenario is **not verified live** in this checkout because permitted environment values were absent.

## Operational limits

The existing MTProto message check targets only the supplied chat, attempts cleanup before and after its own fixed test messages, and has a 90-second parent context. The Bot API scenario is limited to a 30-second `getMe` request. The tests must not be used with a chat value that has not been explicitly selected by the operator. No constructor candidates were observed because this checkout did not run a live scenario.

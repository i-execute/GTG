# Authorization

`auth.Flow` builds Telegram authorization requests with the application's
`auth.Caller`. Creating a flow or importing an account is a local operation:
it does not connect to Telegram or check whether the account is authorized.

| Operation | Effect |
|---|---|
| `NewFlow(caller, apiID, apiHash)` | Copies the application's API hash for use in this flow. The caller owns its original input. |
| `SendCode` / `SignIn` | Send a phone-code request or submit a code through the caller. Retain the returned code hash for this attempt; do not log the request or the code. |
| `CheckPassword` | Requests Telegram's password parameters and submits the protocol proof via the caller. |
| `ExportLoginToken` / `ImportLoginToken` / `AcceptLoginToken` | Perform the corresponding Telegram QR authorization RPC. Treat login tokens as credentials. |
| `Flow.Close()` | Clears this flow's copy of the API hash and rejects new operations with `ErrFlow`. Does not cancel a request already in progress, destroy the caller, or log out remotely. |
| `Flow.LogOut(ctx)` | Explicitly sends `auth.logOut` through the caller. Does not remove a record from an on-disk vault. |

## Storing a bot token or a user session

`auth.StoreBotToken(v, name, token)` and `auth.StoreUserSession(v, name, session)`
update an in-memory `vault.Vault`. Persist that vault separately with
`vault.SaveFile(path, v, credential)`; check its error before reporting that
the credentials are saved. A file in `vault` format is not interchangeable
with a multi-account file from the [session package](session.md). Each
`vault.SaveFile` replaces its entire snapshot. Its file lock serializes
writes but does not merge two processes' stale copies. Use a single writer
per vault or separate vault files per tenant; never treat a caller-chosen
path or possession of a filename as authorization.

`LoadBotToken` returns a caller-owned `*vault.Secret`. Calling its `Bytes()`
creates another independent copy: clear that slice after use, then destroy
the secret. `LoadUserSession` returns a decoded `session.Telethon`; destroy
it when finished. Do not write tokens, authorization strings or API hashes
into logs. Clearing a Go byte slice does not erase immutable strings or
copies already retained by application code.

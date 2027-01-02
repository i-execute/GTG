# Vault cells

The `session` package calls its multi-account encrypted containers **Vault cells**. A cell is an independently authenticated record inside a versioned session store. The theme is deliberately small: a vault has named cells, one active cell, sealed records, and key rotation.

## Contents

An `Account` cell records account kind, test mode, selected DC, DC endpoints, authorization key and id, server salt, time offset, user id, API id, encrypted bot token when applicable, schema layer, peers, and update checkpoints. A nonempty store has exactly one active cell. If that cell is deleted, the
first remaining valid UTF-8 name in lexical order becomes active. Choose a specific
successor with `Activate` when the selection matters. GTS2 v3 needs at
least one account: deleting the last cell in an `UpdateFile` callback returns
`ErrStore` and leaves the existing file unchanged. There is no implicit
file removal or remote Telegram logout.

New cell names must be valid UTF-8 and at most 128 bytes. Text in DC addresses,
peer kinds, and pending-login fields must also be valid UTF-8. Invalid text
is rejected by `Put` rather than silently replaced on the next restart.
Binary fields such as authorization keys and bot-token bytes are unaffected. A readable
legacy store may contain an inactive name with invalid UTF-8. Get that
record using its original name, put it under a new valid name, then delete
the old entry in one `UpdateFile` callback. An invalid name cannot be made
active, and the last usable active name is not replaced by an invalid one.

## Protection model

The `GTS2` container has a versioned header. It records Argon2id parameters and a fresh file salt. Every cell, including the active-cell metadata record, has an independent random salt and AES-256-GCM nonce. Header data, record name, account kind, record salt, and nonce are authenticated additional data. Per-record keys are derived from the root key with HKDF-SHA-256.

The file format exposes the cell names, kinds, record count and lengths;
these are not private labels. Use neutral names such as `primary` instead
of a phone number, token or account identifier. The active-cell name is
inside the encrypted metadata record.

Password credentials use Argon2id. Raw 32-byte credentials support environment-only key injection. Machine-bound credentials apply HKDF to the raw key and caller-provided machine material; callers decide how that material is obtained and must not treat a mutable hostname as an authentication factor.

All malformed, altered, truncated, wrong-key, and unexpected-version container inputs return the single authentication error. `Account.Destroy`, `Credential.Destroy`, and `Store.Destroy` clear owned sensitive byte slices before release.

## Isolating application users

A GTS2 file has **one trust boundary**, even if it contains many named cells.
Anyone authorized to open that file with its store credential can read every
cell. Independent record salts and nonces are not user permissions. Cell
names such as `primary` are labels, not account identifiers for access control.

For unrelated tenants, choose the store path and credential **after**
authenticating the request. Give each tenant a separate directory, GTS2
file and independently generated credential. Never take the file path or
storage key from an untrusted request. Keep credentials outside the files
and restrict access to both. Scope your caches, logs, backups and rotation
jobs to the same tenant. For example, rotating Alice’s credential should
touch only Alice’s file; it does not rotate or revoke any Telegram login.
`UpdateFile` and `RotateFile` authenticate an existing store before changing
it. `SaveFile` writes a complete replacement; it is not an ownership check.
Do not rely on any storage credential to protect the file from another
process with permission to replace, rename or delete it.

Linking the same Go library does not automatically share files or keys.
It is also not a sandbox: code running in a process which can load both
tenants’ secrets can access both. Where tenants must be isolated from
each other's process failures or a compromised application instance, use
separate processes or services with OS identities, credentials, and
filesystem permissions that do not grant access to the other tenant.

## File lifecycle

`SaveFile` requests private parent directories and a mode-0600 temporary
file in the destination directory. It locks, writes and syncs the file,
renames it into place, then syncs the parent directory where supported.
On Unix local filesystems the rename publishes the replacement atomically.
[Go does not guarantee atomic rename on non-Unix platforms](https://pkg.go.dev/os#Rename).
Configure directory ACLs on Windows rather than treating Unix mode bits as
an access boundary. If the directory sync fails after a successful rename,
the new state may already be visible: reopen and reconcile before repeating
a transaction. `LoadFile` and `RotateFile` use the same sibling lock.
Rotation holds this lock from reading the old store through replacing it with
the newly sealed store. If rotation fails before the rename, the original
file remains in place. If it reports a directory sync error after the rename,
reopen the store with the new credential first; do not assume the old state won.

On Linux, macOS and supported BSDs, a private, persistent, empty
`<store>.lock.guard` coordinates current processes on local filesystems
with advisory locks and hard links. Reserve both `.lock` and `.lock.guard`
for the library; do not remove or replace the guard while any writer can
run. The temporary `.lock` remains compatible with older writers.
An upgraded process automatically reopens a store after another upgraded
writer dies; it recovers only a marker linked to its own guard.
Legacy, unrelated or manually created markers are never reclaimed.
Older readers cannot recover a crashed upgraded writer themselves.
On other platforms and filesystems that lack the required locking
primitives, recovery remains manual: stop all participants, verify no
writer is using this store, then remove only its stale `.lock` marker.
Do not rely on these guarantees on a network filesystem.

`UpdateFile` gives its callback a borrowed store. It is destroyed when the
transaction exits, including on callback failure. To keep an account beyond
that point, use `Get` or `Active` during the callback; those return independent
copies. Call `account.Reset()` on an owned, addressable account to clear its
key/token/endpoint/peer backing slices and channel map, then set the whole
Go value to `Account{}`, including inline IDs, salts and the pending-login
pointer. The older value-receiver `Destroy()` remains source compatible
and clears shared slice/map contents, but cannot reset the caller's scalar
fields or detach its pointers. Neither operation erases other copies, immutable
string backing storage, or separately held pending-login data; neither is a
guarantee of physical memory erasure. After either operation do not keep using
aliases to cleared mutable data.

## Transfer and compatibility

`EncodePortable` and `DecodePortable` use the `gtgs2:` base64url transfer format. `ImportTelethon` and `ExportTelethon` translate the public StringSession layout. `ParsePyrogram` and `Account.PyrogramString` translate the public session-string layout. The current Pyrogram layout carries a test-mode flag, not endpoint addresses:
test imports use test DC endpoints and production imports use production
DC endpoints. Both legacy Pyrogram layouts (32-bit and 64-bit user IDs)
are accepted. They do not carry an API ID: supply your own positive API ID
to build a client or set `Account.APIID` before exporting a current-format
Pyrogram string. Telethon StringSession carries the exact address (IPv4 or
IPv6) and port, but not a user ID, bot identity, or explicit test-mode flag.
These external strings contain credentials, not just connection metadata.
Keep them out of source, logs, and bug reports. Imported data remains in
memory until explicitly written into a sealed store.

## Operations

To add or replace the known `bot` cell without losing other accounts on
the same tenant's disk, perform the edit in one transaction. The caller
owns the input account and credential.

```go
func saveBot(path string, key session.Credential, account session.Account) error {
	return session.UpdateFile(path, key, func(store *session.Store) error {
		if err := store.Put("bot", account); err != nil {
			return err
		}
		return store.Activate("bot")
	})
}

func loadActive(path string, key session.Credential) (string, session.Account, error) {
	store, err := session.LoadFile(path, key)
	if err != nil {
		return "", session.Account{}, err
	}
	defer store.Destroy()
	return store.Active()
}
```

Check the error from `saveBot` before announcing success. The account
returned by `loadActive` is an independent copy; after a successful
read, call `defer account.Reset()` in the receiving function.
For a planned credential change, check the error from
`session.RotateFile(path, oldKey, newKey)` and reconcile a reported
post-rename sync error as described above. Destroy credentials the caller
owns and clear any caller-owned decoded portable bytes after use.

## Service-object recovery matrix

| Object | Incoming handling | Public request surface | Current status |
| --- | --- | --- | --- |
| `bad_server_salt` | Replaces the current salt and requests retry from the exchange loop. | Not applicable. | Implemented locally; a net.Pipe peer test covers retry. |
| `future_salts` | Valid interval entries are deduplicated, sorted, bounded to 64, and selected only while valid. | `GetFutureSalts`. | Local net.Pipe coverage includes duplicate and reordered frames; vault persistence and scheduled refresh remain incomplete. |
| `rpc_drop_answer` | Response delivery remains an ordinary RPC result. | `RPCDropAnswer`. | Request encoding implemented; peer response matrix remains incomplete. |
| `destroy_session` | Response delivery remains an ordinary RPC result. | `DestroySession`. | Request encoding implemented; peer response matrix remains incomplete. |
| `destroy_auth_key` | No automatic invocation. | `DestroyAuthKey` requires `DestroyAuthKeyConfirmation{Irreversible:true}`. | Encoding is guarded; no test invokes it. |
| `msgs_state_req` | Not yet synthesized automatically. | `RequestState`. | Request encoding implemented. |
| `msg_resend_req` | Not yet replayed automatically. | `RequestResend`. | Request encoding implemented. |
| `msgs_all_info` | Accepted only as an RPC payload. | `RequestAllInfo`. | Request encoding implemented. |
| `ping_delay_disconnect` | Existing ping path handles pong. | `PingDelayDisconnect`. | Request encoding implemented. |

The recovery checkpoint does not claim loss, duplicate, reordered-frame, or vault-persistence completion until those local-peer scenarios exist.

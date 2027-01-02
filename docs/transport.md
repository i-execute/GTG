# Transport and connection lifecycle

Use `client.DialManaged(cfg, resolver, policy)` for a connection that can be reopened. Construction does not dial. `Connect(ctx)` opens the session eagerly; the first RPC can also open it. Call `Close()` when finished. `Disconnect()` drops the current connection without permanently closing the managed client.

## Supervision and updates

- `RunLifecycle(ctx, opts)` is the optional connection supervisor. It connects, runs keepalive pings, and reconnects after transient failures up to the configured backoff interval. A successful ping resets the backoff. Canceling the context or closing the client stops it, including while it waits to reconnect.
- A signed transport error such as `-404` or `-429` is returned to the owner rather than automatically redialed. Transport `-429` is not an RPC `FLOOD_WAIT_n`: it supplies no retry duration.
- In sync mode (`UpdateBuffer: 0`), unsolicited updates received alongside an RPC can reach `OnUpdate`. The callback is called after releasing both the native and managed RPC locks, so it may issue another RPC on the same connection.
- Set `UpdateBuffer` to a positive capacity to receive continuous push events and multiplex requests. Use one consumer: `NextUpdate(ctx)`, `RunUpdates(ctx, fn)`, or supervisor polling with `PushInterval` and `OnUpdate`. They drain the same queue. Overflow is explicit; do not treat a disconnected stream as proof that no updates were missed.
- `RetryPolicy.MaxAttempts` includes the first attempt. A supported RPC wait is slept only if it fits `MaxFloodWait` and a retry is still available. Otherwise the original typed error is returned. A transport retry is not an exactly-once guarantee for a non-idempotent method; use one attempt when the application must reconcile uncertain delivery itself.

## File transfers

Pass the primary managed client and a caller context to `TurboUpload` or `TurboDownload`. A `FILE_MIGRATE_X` points to the file's DC, not a new account DC. Supply `TransferOptions.DCResolver` for file lanes; the primary connection remains in place. A separate `CDNResolver` is needed for a CDN redirect.

Transfers on the ordinary home DC borrow the existing managed session; they do not create extra account connections or close the caller's connection. A different file DC requires its own DC-specific key and one successful authorization import there. Concurrent transfers on the same foreign ordinary DC are serialized per managed client; other DCs are independent. If the import reply is lost, the transfer stops instead of replaying the export token. A transfer callback should not synchronously wait for another transfer to the same foreign DC. No additional home RPC sessions or PFS mode are inferred from a requested lane count. See [Telegram's parallel-session rules](https://core.telegram.org/api/datacenter#parallel-sessions).

`PartSize` is a Telegram wire chunk size. `MaxBufferedBytes` must hold at least one such chunk. It limits transfer-owned in-flight chunks, not total process RSS, transport buffers, or the final file. For in-memory results, set `MaxResultBytes` on `client.TransferOptions` or `turbo.Options` to an explicit byte ceiling (zero preserves the unbounded default). Known oversized results fail before a file RPC. Unknown-size `client.TurboDownloadBytes` transfers enforce the same ceiling as chunks arrive. It does not cap total process RSS. For large downloads, pass an `io.WriterAt` such as an open file rather than retaining the entire result with `TurboDownloadBytes`.

A successful upload requires positive part acknowledgements. With a known download size, early EOF or excess data is an error. Short destination writes fail. Progress callbacks receive serialized, increasing completed-byte counts. Canceling the context or closing the primary interrupts pending network work. A source implementing `client.ContextUploadReader` receives the upload context in `ReadContext`, so it can stop blocked I/O on cancellation without giving GTG ownership. For an ordinary `io.Reader` or destination writer, the caller must unblock its own stuck I/O. GTG does not close either endpoint.

A positive upload length is a reader boundary. For example, passing a reader over two concatenated records and the length of the first record uploads only the first and leaves the second unread. With an unknown download length, contradictory EOF and data ranges are reported as errors; discard a partially written destination on any error.

The default `DCMapResolver` uses production seeds or test seeds according to its test-network argument. It reuses negotiated keys only for the same source session and target DC; anonymous CDN connections are not shared across calls. Its built-in key negotiation is TCP-only: if your client uses a proxy or WebSocket, supply a route-aware resolver rather than relying on a direct connection.

Protocol references: [Telegram file transfers](https://core.telegram.org/api/files), [transport errors](https://core.telegram.org/mtproto/mtproto-transports#transport-errors).

`Managed.Config()` returns a detached configuration snapshot and can be called from a dialer or DC resolver without waiting for its own network operation. Supplied callback arguments are borrowed for the duration of the callback; a custom dialer that retains credentials must copy the needed fields. Resolver return values remain owned by the resolver. Closing a managed client clears its own auth key, API hash and proxy secret, not the caller's original buffers.

CDN redirections stay attached to the DC that supplied the file, including after a file migration. Missing hash ranges and reupload requests go to that file DC, not the account's home DC. The CDN resolver receives routing metadata and the application ID, but not the source DC's auth key, API hash, server salt, time offset, device identifiers or language settings. It must supply a distinct anonymous CDN key and the CDN's own initial state. See [Telegram CDN operation](https://core.telegram.org/cdn).

Anonymous CDN lanes initialize with their first `upload.getCdnFile` inside `invokeWithLayer(initConnection(...))`, not `help.getConfig`. They use generic connection metadata, discard unrelated updates, and never use the origin DC resolver to follow a CDN migration directive.

`TurboDownload` advertises `cdn_supported` only when a CDN resolver is configured. The download fetches aligned wire chunks in parallel, assembles each origin-provided hash range, and writes it only after verification. A hash range may span several RPCs; `MaxBufferedBytes` must hold the largest such range. Over-budget or incomplete ranges are rejected. [Field semantics for upload.getFile](https://core.telegram.org/method/upload.getFile).

For an unknown-length CDN transfer, a short chunk is followed by a request confirming EOF. An expired file token (or an expired reupload request token reported by the origin) triggers one restart from the file's origin with CDN disabled. The destination is rewritten; decreasing progress is never reported. A replacement shorter than data already written fails instead of reporting a successful file with a stale tail. Other RPC failures and integrity failures are returned without an origin restart.

Prebuilt requests sent with `CallObject` are checked against the selected schema, including nested objects and vector items. Unchanged declarations from an older compiled snapshot remain usable. Rebuild the request after a method or a nested constructor changes. A custom non-native RPC adapter without an explicitly installed GTG schema keeps its existing schema contract.

For direct TCP, opt in explicitly:

```go
opts := client.TransferOptions{
	CDNResolver: client.CDNResolverFromOrigin(primary, client.Intermediate),
}
result, err := client.TurboDownload(ctx, primary, location, size, dst, opts)
```

Creating the resolver does not connect. Upon a redirect it gets the CDN-marked address from the origin's `help.getConfig` and the matching DC's public keys from `help.getCdnConfig`. It negotiates a distinct anonymous session with the existing bootstrap. A missing route/key, secret-bearing or obfuscated-only endpoint, or configured proxy/WebSocket returns an error. It never substitutes an ordinary DC key or switches a proxy connection to direct TCP. A custom resolver is still supported. See [help.getCdnConfig](https://core.telegram.org/method/help.getCdnConfig).

For parallel file sessions with a permanent direct TCP session key, set `TransferOptions.UseMediaDC = true`. GTG reads the authorized origin's `help.getConfig`, verifies its current DC, and selects only a matching `dcOption.media_only` entry (never an ordinary or CDN endpoint). A selection failure is an error, not a fallback. With a foreign target, authorization is imported once on its regular control connection, which closes before the media lanes run. Each media lane initializes with its first file query, admits only file operations, and does not receive account updates. The pool uses at most `ConnectionsPerDC` lanes; choose `InFlightPerConnection` independently. Proxy/WebSocket media-route discovery and PFS temporary-key provisioning are not implied by this option.

By default, the download returns an origin error of `400 FILE_REFERENCE_EXPIRED` or `400 FILE_REFERENCE_INVALID` as `*client.RPCError`. To refresh a reference from a source your application already knows and may access, set `TransferOptions.RefreshFileReference` to a function `func(context.Context) ([]byte, error)` for that particular location. GTG does not look up any messages, chats, history or alternative media source. If that source is no longer available, return an error.

A logical download invokes that callback at most once, even with multiple in-flight parts, file-DC migration or a CDN restart. GTG changes only the `file_reference` bytes of its own location copy. Parallel requests rejected with the old reference can retry their original offsets once; a successful part is not repeated just to refresh this reference. A rejected replacement, another RPC status, or a location without that field does not trigger a refresh. New bytes must differ and be 1 byte to 1 MiB (local limit). On callback failure, both the original typed RPC error and the callback error are available via `errors.As` / `errors.Is`. [Telegram file references](https://core.telegram.org/api/file-references).

For example, bind a file-specific lookup that you provide:

```go
opts := client.TransferOptions{
	RefreshFileReference: func(ctx context.Context) ([]byte, error) {
		return currentReferenceForKnownDocument(ctx, documentID)
	},
}
result, err := client.TurboDownload(ctx, primary, location, size, dst, opts)
```

Here `currentReferenceForKnownDocument` is application code, not a GTG helper. It should respect cancellation. Do not copy a reference from another document or account.

Canceling an individual `Managed.PollPush` wait does not disconnect the managed session, discard its update queue, or affect unrelated calls. A real queue/transport failure can still invalidate the affected generation.

Cancellation on a multiplexed connection abandons only the affected request, including keepalive pings. A synchronous RPC interrupted in the middle of a frame is different: its socket cannot be reused. Managed retires that connection before releasing it, so the next independent operation can dial normally even under a one-attempt retry policy. The canceled application request itself is not replayed.

In synchronous mode, updates received alongside the initial handshake query (`initConnection` wrapping `help.getConfig`) are delivered to an already registered `OnUpdate` callback as well. This also applies if the RPC returns a typed error. Handlers run after releasing the native and managed locks and may make a nested RPC. CDN/media-only lanes still discard unrelated updates.

A custom CDN resolver may leave the returned `Config.DC` unset for GTG to fill in; if specified, it must match the requested CDN DC. A source route configured for a proxy or WebSocket must stay on that transport, and the WebSocket target must identify the CDN DC. A wrong role/DC, missing endpoint, or ambiguous proxy-plus-WebSocket routing is rejected before use.

## Standalone turbo adapter

With `turbo.Upload` and the provided `tgdial` adapter, the save method and number of parts come from the individual file; one dialer can upload small and large files concurrently without changing its options. Implementing `turbo.SizedPartUploader` on a custom file client opts in to the same per-upload metadata. Existing clients implementing only `FileClient` still work.

With `turbo.Upload` and `turbo.Download`, a file migration restarts all parts on the new DC. Progress counts logical file bytes once, not network retransmissions. Invalid or repeated destinations and more than four redirects return the migration error. `MaxRetries` bounds per-part retry attempts after the first request, including flood waits; `MaxFlood` is the maximum individual permitted wait. A non-positive maximum disallows waiting. Inspect `turbo.ErrFloodWait` and the wrapped RPC error for a rejected wait.

The `turbo/tgdial` adapter accepts a logical file slice up to 1 MiB and makes [Telegram-compatible requests](https://core.telegram.org/api/files#downloading-files). Each underlying request is aligned to 4 KiB, its limit divides 1 MiB, and it stays within a single 1 MiB block. The adapter returns only the requested bytes, including a short final part at EOF.

For applications with a per-client dynamic schema, pass `connection.ActiveRegistry()` to `tgdial.DocumentRefWithRegistry` and `tgdial.MediaObjectWithRegistry`. This binds TL constructor IDs, including nested media, to that client rather than the process default. The short helpers remain available for default-registry applications.

## Upload a document without knowing its length

Use `client.TurboUploadStream(ctx, primary, "capture.mp4", source, opts)` when the source has no length, is not seekable, and might exceed 10 MiB. It returns an `inputFileBig` for documents/videos, even for a short stream. Telegram does **not** support attaching streamed uploads as `inputMediaUploadedPhoto`; use the regular small/known-size upload path for a photo. [Telegram streamed uploads](https://core.telegram.org/api/files#streamed-uploads).

The stream uses one ordered file lane and one reusable source buffer, with no temporary file or whole-stream copy. Every `upload.saveBigFilePart` must receive a positive acknowledgement. Interim calls pass `file_total_parts = -1`; at EOF a final call carries the actual number of data parts, including an empty final marker when EOF arrives on the read following a full part. A marker is not a data part in the returned file handle. At the maximum permitted number of parts, one byte of lookahead distinguishes an exact fit from overflow. Progress reports confirmed data bytes with total `-1`. On an input or routing error no complete file handle is returned, and a non-seekable source is never replayed implicitly.

For a destination that can block, implement both `io.WriterAt` and `WriteAtContext(ctx context.Context, data []byte, offset int64) (int, error)`. Ordinary and verified CDN writes then receive the operation context, including cancellation when the managed client closes; GTG does not close the caller's destination. Plain `io.WriterAt` remains supported but an already-running write cannot be interrupted by GTG.

Call `defer fileDialer.Close()` when using `tgdial.New`. Parallel file lanes reuse each bot home DC's bridge independently. Closing the dialer cancels pending opens and closes its cached bridges, but not the caller's primary client or file lanes already handed out. A regular user migration is returned to its caller rather than attempting an unconfigured bot login.

File lanes opened by `tgdial` inherit the primary client's current TL schema, compiled registry and negotiated layer before their first RPC. A lane retains that schema for its transfer. New lanes pick up updates applied to the primary without recompiling the registry. Encode file references for that same registry with `DocumentRefWithRegistry`; an unknown location returns an error rather than issuing a request for a different object.

A 1 MiB *file payload* plus the RPC envelope is larger than GTG's 1 MiB native transport frame budget. When a caller selects 1 MiB, the download scheduler uses two wire requests of at most 512 KiB. File bytes and offsets are unchanged; the reported part count is the actual number of data parts. The same cap applies to ordinary, media and CDN downloads.

When your primary client and supplied DC endpoints are for Telegram's test network, set `tgdial.Options{TestDC: true}`. This choice applies to new home and file DC connections. Production remains the default; the dialer does not guess the network from a hostname.

The native adapter returns the original typed RPC error, without repeating an unchanged request, for documented invalid file references/parts, invalid limits/offsets and missing authorization. Check `errors.Is(err, turbo.ErrRetryNeedsChange)` to decide when you must supply a new reference, permissions or routing. Server/transient errors still use the configured retry policy; timed flood waits and file-DC moves keep their dedicated handling. [Download errors](https://core.telegram.org/method/upload.getFile) · [Upload errors](https://core.telegram.org/method/upload.saveFilePart).

Managed transfers construct each file RPC against the registry of the lane that actually sends it. A compatible renumbering of the upload/download methods between file parts does not require restarting the transfer. Returned input-file handles use the primary client's current registry. Incompatible required-field or nested-location changes are reported rather than silently discarding data.

If `SourceDC` is omitted, a positively acknowledged probe uses the source connection's `help.getNearestDc.this_dc` and caches it on that dialer. The geographical `nearest_dc` is not the active DC. A missing or invalid reported DC is an error, not a successful route to DC zero.

If a file moves after part of a managed download was already written, GTG reopens file lanes for the new DC through the configured resolver and overwrites the file from offset zero. The account connection stays on its original DC; progress does not go backwards. Repeated routes, more than four moves, or a shorter replacement than bytes already written fail explicitly. Caller-owned destinations may contain partial data on error; publish them only after a successful return.

For ordinary `TurboUpload`, a configured DC resolver and a working `io.Seeker` allow a mid-upload file migration to rewind to the caller's original offset and start a fresh upload on the indicated DC. The final file ID and digest describe that complete last attempt. A pipe or failed rewind returns the typed file-migration error; GTG does not send an incomplete suffix to another DC. `TurboUploadStream` remains a one-pass API.

A multiplexed connection admits up to 128 outstanding RPCs. Ordinary public calls wait for a slot within their context deadline. If the underlying write queue is already full (for example it still contains cancelled writes), a request rejected before sending reports `client.ErrRPCBackpressure`; it does not cancel already accepted work or reconnect the session. Limit producer concurrency or retry that unsent call after an earlier call completes. Overflow of incoming updates is different: `client.ErrUpdatesOverflow` still terminates the stream and requires catching up.

If a live schema refresh changes the constructor ID or shape of an already built input file location, a managed transfer refuses that stale nested object before sending more bytes. Rebuild the location against the active registry using the original file identity and retry. A compatible change to the upload.getFile method ID alone is picked up by subsequent parts without a restart.

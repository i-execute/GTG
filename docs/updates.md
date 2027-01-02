# Updates

The update layer expands standard envelopes, maintains checkpoints, and constructs difference requests. It does not independently poll a remote service or guarantee durable replay without caller-supplied storage and transport control.

Global PTS, QTS and sequence counters are separate from each channel's PTS. A new channel starts at its first observed numbered update; it does not fetch the entire historical timeline. For an existing channel, the Telegram engine requests `updates.getChannelDifference` using the cached input channel/access hash. Supply known channel entities at startup, or ingest the corresponding users and chats from Telegram. An unresolved channel returns an error instead of corrupting the account checkpoint.

The engine advances a numbered live update only after the handler succeeds. Recovered pages commit only after every item succeeds. A retry of a partial page can deliver previously handled items again, so application side effects must be idempotent. Persist `State.Store` and restore with `updates.Load`; the loader accepts earlier global-only snapshots. Channel snapshots use a versioned encoding and cannot be loaded by older GTG releases.

If Telegram reports a difference too long, the protocol can supply only a fresh account checkpoint or a channel history snapshot, not every missing event. Recovery from that condition is not a complete historical archive.

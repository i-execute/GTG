# Update history recovery

`updates.Engine` maintains independent account and channel checkpoints.
The existing vault record format stores at most 5,373 channel checkpoints per account
(24 header bytes plus 12 per channel in one 64,509-byte maximum record).
A memory-only `State` retains its existing 65,536-channel capacity
(`updates.MaxChannelCheckpoints`). A successful first `Store` or `Load` enables
the smaller `updates.MaxStoredChannelCheckpoints` limit. Call
`State.EnableVaultPersistence()` before the first update to opt in earlier.
An already oversized memory state cannot opt in or replace a stored snapshot.
At the applicable limit, existing channels can still advance; a new channel returns
`updates.ErrState` before its application handler runs. No checkpoint is evicted
and no format migration is needed. These are library limits, not Telegram limits.

An ordinary gap is filled with `updates.getDifference` or
`updates.getChannelDifference`. A channel event delivered inside an account
difference advances only its channel PTS. A subsequent push carrying the same
positive PTS range is not delivered twice.

If Telegram returns `updates.differenceTooLong` or
`updates.channelDifferenceTooLong`, the server cannot provide a full incremental
history. The default is to return `*updates.HistoryGap` and leave the affected
checkpoint untouched. Channel snapshots in a truncated result are *not* emitted
as new messages. Use `errors.As` to distinguish a history gap from a network
error; simply retrying the stale checkpoint is not a resync.

    var gap *updates.HistoryGap
    if errors.As(err, &gap) {
        // gap.ChannelID == 0: account; otherwise resync only this channel.
    }

Rebuild the affected application state from an authoritative snapshot and commit
it before advancing the checkpoint. For an account use `State.Replace` with
the complete matching snapshot (PTS, QTS, date and sequence). For a channel
use `State.SetChannelPTS` with the matching channel PTS. Persist the state,
then resume recovery. The PTS in the error is diagnostic, not permission to
mark events as processed. Make application handlers idempotent: a handler
failure or crash before a checkpoint commit may replay already delivered events.

References: [account difference](https://core.telegram.org/constructor/updates.differenceTooLong),
[channel difference](https://core.telegram.org/constructor/updates.channelDifferenceTooLong).

For media replies, `BuildSendMediaRequestWithCache` and
`BuildMultiMediaRequestWithCache` resolve an explicit external quote against
its original peer. A missing access hash is an error, not permission to use
the same message number in the current chat. Copying a same-chat reply into
a different (or unidentifiable) destination requires a decision: clear
`Message.Reply` to send just the media, or supply an explicit valid reply
target. Quote entity positions use UTF-16 units. Non-General forum topic
IDs are preserved.

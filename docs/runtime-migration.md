# Runtime migration notes

These changes tighten event delivery and media conversion. Existing exported
entry points remain available; code that relied on silently dropping data may
now receive an error.

| Before | Current behavior | Application action |
| --- | --- | --- |
| An empty update checkpoint could poll with zero date and PTS. | The first run calls `updates.getState`; a run with a saved checkpoint requests differences. Short message dates advance after successful dispatch. | Persist the full state, including per-channel PTS. |
| A truncated account or channel difference could look like successful catch-up. | It returns `*updates.HistoryGap` without acknowledging the missing range. A channel event seen inside account recovery is not re-delivered merely because its push arrives later. | Reconcile authoritative history before explicitly replacing the checkpoint; see [recovery](update-recovery.md). |
| A missing message could be projected as a received message, or abort the page. | `messageEmpty` is unhandled raw data, not a received message. Following valid messages remain deliverable. | Use `MTProtoAdapter.OnUnhandled` if placeholders matter. |
| Bot API fields outside the convenience enum required parsing the whole raw update in each route. | `runtime.BotEvent(name)` matches by exact field name; `Update.DecodeBotEvent` decodes a typed payload and `Update.BotEvent` returns an owned JSON fragment. | See [dynamic Bot API routing](bot-api-events.md). |
| An invalid media caption entity could be silently dropped, and a cross-chat reply could target the same message number in the wrong chat. | Checked single/album builders reject malformed UTF-16 spans, invalid reply IDs, and missing peer access. | Use the checked builders below. Supply a resolved cache for text mentions or external replies. |
| Bridging a media message could remove its text, convert a Live Photo to a still, or drop expiry or spoiler metadata. | Native media exposes `Caption` and `CaptionEntities` while keeping the original `Text` and `Entities`; supported input media retains available source constraints. | Check `ErrInputMedia` rather than rebuilding an incomplete item. |
| Quiz data and Story identifiers could be misreported. | Results are joined by opaque option identifiers, not presentation order; legacy and newer Bot API quiz keys are understood. A quiz with undisclosed correct choices cannot be recreated as a valid quiz. | Supply your runtime TL schema when converting quiz answers between layers. |

```go
media, err := runtime.InputMediaFromMessageWithSchema(msg, activeSchema)
if err != nil {
    return err
}
request, err := runtime.BuildSendMediaRequestWithCache(dst, msg, media, randomID, peerCache)
if err != nil {
    return err
}
_, err = caller.Call(ctx, request)
return err
```

For albums use `BuildMultiMediaRequestWithCache`. Without optional access hashes,
`BuildSendMediaRequest` and `BuildMultiMediaRequest` work for ordinary captions.
The legacy single-result wrappers return an empty `tl.Dynamic` for rejected input;
checked builders report the error. To send a copy into another chat without
replying there, copy the message and clear its reply deliberately. For forum messages also reset `IsTopicMessage` and `MessageThreadID` if you intend to post to the destination’s default topic.

Bot API clients created through the high-level facade now cancel in-flight calls
on `Close`. Use a new client after closing. Webhook callbacks still own no raw body
after they return; use `Update.Copy` for the whole update or `Update.BotEvent`
for one owned payload. Telegram RPC authorization and server-side restrictions
are unchanged.

For projected native events, `u.NativeEvent()` returns an owned copy of
the original TL update, including fields on the update wrapper (not just
the nested message). It uses the decoded values and does not encode the
update a second time. Changing the returned map, the nested typed
message attributes, or the wire input does not affect a later read.
`u.Copy()` retains the envelope. Unprojected updates still reach
`MTProtoAdapter.OnUnhandled`; they are not reported as ordinary typed
messages. For Bot API JSON, continue using `u.BotEvent(name)`.

Native video metadata uses fractional seconds. Read `DocumentMedia.DurationSeconds` for the precise value (e.g. 12.625); `Duration` is still whole seconds (12). Zero-length audio or video is identified by its Telegram attribute rather than treated as a generic file.

A Bot API poll description maps to the native message caption, not the quiz solution. Both retain their own UTF-16 formatting. The checked converter uses the current typed question and option text and rejects formatting that no longer fits after an edit.

For messages posted on behalf of a chat, use `Message.SenderChat`. `Update.UserID()` and its filter do not treat the Bot API backward-compatibility `from` placeholder as a human actor. The original `Message.From` remains available, and a callback continues to identify the user who clicked, not the sender of its message.

A message can reply to a checklist task, a poll option, or a Story. `ReplyInfo.ChecklistTaskID` is the task ID; `PollOption` holds the exact option bytes, not its position in a list. A Story reply has `StoryID` and the original `PeerID`, rather than the message ID of a shared Story. The checked media builders require an identifiable reply target instead of silently publishing a standalone message. A resolved destination peer or entity cache must identify the Story owner. Missing access data is not invented.

When converting photos or documents with `InputMediaFromMessageWithSchema`, pass the schema used by the outgoing connection. If it cannot express the source expiration, spoiler, Live Photo clip, video cover or start timestamp, conversion returns `ErrInputMedia`. Optional flag positions are read from that schema, not copied from the incoming message.


On a copy within the same chat, a [forum topic](https://core.telegram.org/api/forum#interacting-within-topics) is preserved even if the source is not an explicit reply. Topic 1 stays in General. For other topics, a post targets its topic-opening message; a reply to a different message also names the topic root. An unknown topic or a topic from another chat is not silently mapped to General. An album has a single RPC-level reply, placement and notification setting. GTG considers every item, preserves an explicit target on a later item and honors any request for silent delivery; contradictory explicit targets, topics or caption placements are rejected.

For MTProto text forwarding with the top-level Go facade, set `gtg.WithBotStrictFormatting()` or `gtg.WithUserStrictFormatting()`. Bot Send/Edit and User Send/SendSaved then preserve native entity extensions in a compatible registry or reject the request before dispatch. Ordinary Send and Edit keep the established lenient projection unless opted in. This option is about TL formatting, not general RPC authorization, HTTP/Bot API translation, or automatic schema refresh. For a lower-level canonical decoded value, use `tlpack.DynamicToObjectStrict`: nested TL objects use `tl.Dynamic` and vectors use `[]any`. Raw flag words may not contain reserved bits; named fields determine known bits.

On a native or native-backed managed connection, `CallWithDecodeSchema` and `NextDynamicUpdateWithSchema` return the immutable schema that decoded the actual response or push. Runtime delivery keeps this snapshot with each push, global difference page, and channel difference page. A callback may refresh schemas before the request returns without relabelling an older message. `updates.DecodingSchema(ctx)` exposes the delivery scope. A custom source can implement the two methods to provide the same guarantee. For old RPC sources exposing only ActiveSchema, the adapter samples around the call; it cannot detect an intervening swap back to the same pointer. If the source reports nil or a changing unbound schema, typed fields remain usable but no reconstructed message bytes are provided. Message.Raw is a reconstruction, not storage of the original network frame.

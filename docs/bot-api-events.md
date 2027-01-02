# Route an update by its Bot API field

Use `runtime.BotEvent(name)` when the Bot API delivers a field that is not a
convenience `runtime.Kind`. It matches the exact top-level event name after
JSON decoding, excluding `update_id` and absent/null fields. It works for
webhooks and long polling. A native MTProto update never matches.

```go
_, err := router.Handle(0, 0, func(ctx context.Context, u runtime.Update) error {
    var msg botapi.Message
    if err := u.DecodeBotEvent("guest_message", &msg); err != nil {
        return err
    }
    return handleGuest(ctx, msg)
}, runtime.BotEvent("guest_message"))
```

For a newer event or a field not compiled into the generated Bot API types,
decode it into your own struct or use `u.BotEvent(name)` to retain an owned
`json.RawMessage`. The latter remains valid after the callback returns.
Structured integer fields or raw JSON preserve large identifiers without a
float64 round trip. Filtering does not copy the event. When explicitly
subscribing to selected updates, include the desired field in your Bot API
`allowed_updates`. This filter does not automatically request new event types,
grant permissions, or answer an event.

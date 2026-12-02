# Unified runtime

## Event ownership

`runtime.DecodeBotUpdate` borrows the supplied JSON buffer. `Update.Raw`, nested `Raw` fields, `Bytes` values such as message text and callback data, and inline-location bytes are views into that input. The runtime never mutates those views.

A handler may inspect a borrowed event only while the source owns the input buffer. It must call `Update.Copy` before retaining an event, a nested object, or a byte value after the handler returns. The copy owns every raw and byte slice. `Update.Release` clears references after synchronous handling and makes accidental retention visible during review.

The event model exposes Bot API and MTProto values with the same `Update`, `Message`, `CallbackQuery`, `InlineQuery`, user, chat, and file shapes. `Update.Transport` states the source explicitly.

## Routing

`Router` runs matching routes in ascending group order, then descending priority, preserving registration order for ties. It supports update-type, exact-text, command, regular-expression, chat-ID, and user-ID filters. Dispatch is synchronous and context-first. Logging, panic recovery, timeout, and bounded-concurrency middleware do not start background workers. `Close` rejects future dispatch and registration after dropping route references.

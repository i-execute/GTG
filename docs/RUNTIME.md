# Unified runtime

## Event ownership

`runtime.DecodeBotUpdate` borrows the supplied JSON buffer. `Update.Raw`, nested `Raw` fields, `Bytes` values such as message text and callback data, and inline-location bytes are views into that input. The runtime never mutates those views.

A handler may inspect a borrowed event only while the source owns the input buffer. It must call `Update.Copy` before retaining an event, a nested object, or a byte value after the handler returns. The copy owns every raw and byte slice. `Update.Release` clears references after synchronous handling and makes accidental retention visible during review.

The event model exposes Bot API and MTProto values with the same `Update`, `Message`, `CallbackQuery`, `InlineQuery`, user, chat, and file shapes. `Update.Transport` states the source explicitly.

## Routing

`Router` runs matching routes in ascending group order, then descending priority, preserving registration order for ties. It supports update-type, exact-text, command, regular-expression, chat-ID, and user-ID filters. Dispatch is synchronous and context-first. Logging, panic recovery, timeout, and bounded-concurrency middleware do not start background workers. `Close` rejects future dispatch and registration after dropping route references.

## Bot API client

`NewClient` requires an explicit transport and router. A Bot API transport also requires an injected `botapi.Client`; it has no global mutable state. `Run` performs sequential long polling and advances its owned offset only after successful dispatch. `WebhookHandler` processes one borrowed request body synchronously, while `RunWebhook` owns a supplied listener until context cancellation and waits for the server to stop.

`Command`, `OnCallback`, and `OnInlineQuery` register typed route shortcuts. `Send`, `AnswerCallback`, and `AnswerInline` are context-first Bot API helpers. `FormatHTML` converts the existing entity parser to Bot API entities; `FormatMarkdown` supports bold, italic, strike, spoiler, code, escaped characters, and text links with UTF-16 entity offsets.

## Dialogue FSM

`FSM` keys each dialogue by explicit transport, chat ID, and user ID. A transition runs under the FSM synchronization boundary, so data updates and state changes are atomic relative to other transitions. Dialogue data and returned values are copied. An expired dialogue is deleted lazily before `Get` or `Handle` returns it.

`MemoryStore` is process-local. `VaultStore` stores versioned dialogue records in a supplied `vault.Vault`; persist that vault through its encrypted `Marshal`, `SaveFile`, or portable transfer APIs to retain encrypted dialogue records. The FSM does not receive credentials or perform I/O itself.

## MTProto transport

`MTProtoAdapter` accepts an existing context-first MTProto caller, update state, and entity cache. It authorizes a bot only when the supplied caller exposes bot authorization, polls `updates.getDifference` through the existing updates engine, and converts supported MTProto message, callback, and inline update forms into the shared event model. Sending uses the same `Client.Send` method after the cache has a resolvable peer.

Bot API callback and inline answer methods are intentionally unavailable on an MTProto transport and return `ErrTransport`. The adapter owns no credentials, session bytes, or global state.

## Verification

Runtime tests cover malformed polling and webhook input, duplicate update suppression, panic and timeout middleware, router cancellation and close behavior, concurrent dispatch without loss or duplicate handling, FSM concurrency, encrypted vault round trips, local Bot API fakes, MTProto difference dispatch, and bounded fuzzing of external Bot API update JSON.

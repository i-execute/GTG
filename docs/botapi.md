# Bot API surface

The `botapi` package is generated from the official Bot API documentation and supports both a complete dynamic surface and generated typed method names.

## Generated catalog

`botapi/spec.json` is the normalized, deterministic input. It records every parsed documented type, field, method, parameter, optionality indicator, source URL, source digest, and revision marker. `botapi/catalog_generated.go` is generated from that specification. `botapi/botapi.lock.json` repeats the source identity for review.

Refresh from the official source and regenerate in one command:

```text
scripts/update-botapi.sh
```

The command fetches the official page, validates its table structure before replacing `spec.json`, stores a compressed frozen source fixture, normalizes it, regenerates the catalog, and updates the source lock. A parse failure returns before `spec.json` is written. `go test ./cmd/botapigen` proves that rendering the committed specification reproduces the committed generated source exactly and parses the frozen official HTML fixture. Review both `spec.json` and the generated diff before accepting an upstream documentation change.

`botapi.Methods`, `botapi.Method`, `botapi.Types`, and `botapi.Type` expose the whole catalog. `TypeField(typeName, fieldName)` and `MethodParameter(methodName, parameterName)` return each member’s full catalog descriptor, including its wire discriminator when one is documented (for example `ChatMemberBanned.status` is `kicked`). Each lookup sees one complete catalog, including after a refresh. The generator emits field-shaped Go object structs plus one named request struct and named client method per documented method through `Client.Typed()`. Primitive and array fields have concrete Go types. The documented `ReplyMarkup`, `InputMedia`, `ChatMember`, `ReactionType`, `BotCommandScope`, `MenuButton`, `MessageOrigin`, `ChatBoostSource`, `PassportElementError`, `InlineQueryResult`, and `InputMessageContent` alternatives are generated as tagged Go interfaces. Each has a decode function and an `Unknown...` alternative retaining a cloned `Object` for lossless forward handling. Other evolving request fields use `any`; complex response fields retain `json.RawMessage`. This preserves forward-compatible dynamic decoding while keeping method and common scalar fields typed.

A source page may change just its render-time footer. A refresh with the same revision, types and methods preserves the last verified raw snapshot and its digest, so this does not create a new PR. Reproduce the full frozen-source parse and generated catalog without network access with `go run ./cmd/botapigen -from-snapshot`. Zero-parameter methods such as `getMe` and marker types without field tables are included; the generated `client.Typed().GetMe(ctx)` is distinct from a generic call by name. `InputFile` is the multipart upload type, not a JSON object.

## Dynamic behavior

`Client.Call` accepts any syntactically valid method name, including one newer than the committed catalog. API results are retained as `Result.Raw`; `Object` preserves unknown object fields as `json.RawMessage` and can clone them for caller ownership. A response with `ok:false`, malformed JSON, an absent `ok`, or a successful response without `result` is rejected.

A deployed Go program can call `botapi.RefreshCatalog(ctx, httpClient)` for the official documentation, or `botapi.ApplyCatalogJSON(reader)` for a normalized `spec.json` from a source it trusts. `botapi.CatalogSpec` and its `CatalogTypeSpec`, `CatalogMethodSpec` and `CatalogFieldSpec` aliases support structured input through `ApplySpec`. Remote refreshes (including the daily generator) reject an older documented calendar date when both revisions can be compared; same-day updates are allowed. Trusted explicit `ApplySpec` and `ApplyCatalogJSON` calls can still select an older catalog. Loading is process-wide and atomic: a malformed document, duplicate member or unresolved variant does not replace the previous catalog. `botapi.CatalogInfo()` identifies the current revision, source digest and counts. The digest identifies the original HTML; a digest string supplied inside a local JSON file is not independent proof of authenticity.

Use `client.Call(ctx, methodName, params)` rather than `client.Typed()` for methods that first appear after the binary was built. A refreshed descriptor cannot add a Go method to an already compiled type. Unknown JSON response fields remain available in the raw result.

## Rich posts and inline actions

Use `client.Typed().SendRichMessage` with `botapi.InputRichMessage` in the request. Put a link that belongs inside the post in an `InputRichBlockButtons` block. Put an action below the post in `SendRichMessageParams.ReplyMarkup` as an `InlineKeyboardMarkup`; its `CallbackData` is delivered in a callback query and needs a handler. The [runnable module-card example](../botapi/rich_message_consumer_test.go) shows a paragraph with a custom emoji and bold title, an in-post source link and a separate Commands action.

Read what the server actually kept using `result.Decode(&message)` into `botapi.Message`, then inspect `message.RichMessage.Blocks`. A successful send does not prove a requested custom emoji survived or rendered on a device: the response can contain ordinary fallback text instead of a `RichTextCustomEmoji`. Keep custom emoji IDs as strings. Run `go test ./botapi -run '^TestRichPostConsumer$'` to exercise both responses against a local HTTP fixture without credentials or Telegram traffic.

## Transport behavior

The client is context-first and has no global mutable state. Options set a custom base URL, HTTP client, proxy, retry bound, retry-after bound, and response/download/upload limits. JSON requests are used by default. A direct `Upload` parameter selects multipart form encoding. Downloads reject path traversal and enforce the configured size bound. `GetUpdates` provides bounded long-poll request construction.

`Webhook` returns a local HTTP handler. It uses constant-time comparison for a configured secret token, rejects incorrect methods and oversized bodies, decodes unknown update fields without loss, and does not log request bodies or credentials.

## Local testing

The package tests use `httptest` local API servers for unknown methods/fields, strict error handling, retry-after, cancellation, multipart upload, download, update polling, and webhook verification. They do not require a bot token or external network access.

## Live status

No Bot API live claim is made by this recovery checkpoint. `docs/live.md` remains authoritative for externally verified behavior and credential boundaries.

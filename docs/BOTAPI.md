# Bot API surface

The `botapi` package is generated from the official Bot API documentation and supports both a complete dynamic surface and generated typed method names.

## Generated catalog

`botapi/spec.json` is the normalized, deterministic input. It records every parsed documented type, field, method, parameter, optionality indicator, source URL, source digest, and revision marker. `botapi/catalog_generated.go` is generated from that specification. `botapi/botapi.lock.json` repeats the source identity for review.

Refresh from the official source and regenerate in one command:

```text
scripts/update-botapi.sh
```

The command fetches the official page, validates its table structure before replacing `spec.json`, stores a compressed frozen source fixture, normalizes it, regenerates the catalog, and updates the source lock. A parse failure returns before `spec.json` is written. `go test ./cmd/botapigen` proves that rendering the committed specification reproduces the committed generated source exactly and parses the frozen official HTML fixture. Review both `spec.json` and the generated diff before accepting an upstream documentation change.

`botapi.Methods`, `botapi.Method`, `botapi.Types`, and `botapi.Type` expose the whole catalog. The generator emits field-shaped Go object structs plus one named request struct and named client method per documented method through `Client.Typed()`. Primitive and array fields have concrete Go types. The documented `ReplyMarkup`, `InputMedia`, `ChatMember`, `ReactionType`, `BotCommandScope`, `MenuButton`, `MessageOrigin`, `ChatBoostSource`, `PassportElementError`, `InlineQueryResult`, and `InputMessageContent` alternatives are generated as tagged Go interfaces. Each has a decode function and an `Unknown...` alternative retaining a cloned `Object` for lossless forward handling. Other evolving request fields use `any`; complex response fields retain `json.RawMessage`. This preserves forward-compatible dynamic decoding while keeping method and common scalar fields typed.

## Dynamic behavior

`Client.Call` accepts any syntactically valid method name, including one newer than the committed catalog. API results are retained as `Result.Raw`; `Object` preserves unknown object fields as `json.RawMessage` and can clone them for caller ownership. A response with `ok:false`, malformed JSON, an absent `ok`, or a successful response without `result` is rejected.

## Transport behavior

The client is context-first and has no global mutable state. Options set a custom base URL, HTTP client, proxy, retry bound, retry-after bound, and response/download/upload limits. JSON requests are used by default. A direct `Upload` parameter selects multipart form encoding. Downloads reject path traversal and enforce the configured size bound. `GetUpdates` provides bounded long-poll request construction.

`Webhook` returns a local HTTP handler. It uses constant-time comparison for a configured secret token, rejects incorrect methods and oversized bodies, decodes unknown update fields without loss, and does not log request bodies or credentials.

## Local testing

The package tests use `httptest` local API servers for unknown methods/fields, strict error handling, retry-after, cancellation, multipart upload, download, update polling, and webhook verification. They do not require a bot token or external network access.

## Live status

No Bot API live claim is made by this recovery checkpoint. `docs/LIVE.md` remains authoritative for externally verified behavior and credential boundaries.

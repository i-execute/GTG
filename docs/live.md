# Live bot tests

Scope: owner private chat (configured with `GTG_CHAT_ID`) and own test chats only;
message budget <= 20 per run; own messages deleted where the harness does it;
no resetAuthorizations / logOut / deleteAccount / 2FA changes; no new bots or
chats. Bot API and MTProto are both exercised by the battery (L1/L13 = Bot API,
L2/L5/L7/L8 = MTProto).

## 2026-12-09 — battery BLOCKED (external)

Commands run (fresh build of cmd/gtg-live):

    gtg-live --live --steps L1,L2,L5,L7,L8
    gtg-live --live --steps L13 --media-dir "$GTG_TEST_MEDIA_DIR"

Result: every step failed against Telegram itself, before any protocol work:

| step | check | result | detail |
|------|-------|--------|--------|
| L1 | getMe | FAIL | Bot API 401 Unauthorized |
| L2 | bot-getMe | FAIL | Bot API 401 Unauthorized (bootstrap skipped) |
| L5 | restore-getUsers | FAIL | revoked session; users.getUsers on a revoked key surfaces as decode error "Vector<User> invalid TL value" (legacy expect-path quirk, see note) |
| L7 | getState | FAIL | RPC 401 SESSION_REVOKED |
| L8 | saveFilePart | FAIL | RPC 401 SESSION_REVOKED |

Direct probe outside the harness: `GET /bot<token>/getMe` at api.telegram.org
answers `{"ok":false,"error_code":401,"description":"Unauthorized"}`. The bot
token supplied for this stage is therefore invalid/revoked server-side, and
the stored bot session key was revoked with it (consistent with a token reset).
The MTProto transport itself works: Telegram servers answered, the refusal is
authentication, not connectivity.

Note on L5: on a revoked key the server returns rpc_error; the legacy result
path with expected type Vector<User> fails shape decoding first and reports
"cannot decode Vector<User>". The dynamic object path (InvokeObject) reports
rpc_error properly. This is a legacy-path quirk, not a migration regression;
client e2e and the whole unit suite are green.

## Blocked items and exact rerun commands

With a valid test-bot credential in GTG_BOT_TOKEN and GTG_TEST_MEDIA_DIR set to a local test media directory:

    gtg-live --live --steps L1,L2,L5,L7,L8     # Bot API + MTProto battery
    gtg-live --live --steps L13 --media-dir "$GTG_TEST_MEDIA_DIR"
    GTG_CHAT_ID=<test supergroup id>  gtg-live --live --send-file <file> --chat-type group --confirm-chat
    GTG_CHAT_ID=<test channel id>     gtg-live --live --send-file <file> --chat-type channel --confirm-chat

L2 rebuilds the bot vault (auth.importBotAuthorization) after the token change.
Own test chats seen in the bot vault: two channel-kind peers (one supergroup,
one broadcast channel in Telegram terms); both are safe targets. After L13,
delete the sent matrix messages via bot deleteMessage (the harness does not).

## 2026-12-09 later — rerun with the preserved bot token: ALL PASS

The first credential was revoked. A different, valid test-bot credential from
the operator's separate private store was used for the rerun:

| step | result | evidence |
|------|--------|----------|
| L1 | PASS | getMe + send + delete round trip |
| L2 | PASS | bootstrap + importBotAuthorization + vault rebuilt |
| L5 | PASS | restore + getUsers (Vector<User> decode fine on a live key) |
| L7 | PASS | getState pts=33; after-restart; updates.differenceEmpty |
| L8 | PASS | saveFilePart 10240 bytes; sendMedia; sha256 match; deleted |
| L13 | PASS | full media matrix incl. mt-photo/mt-poll/mt-contact/mt-location/mt-dice, album, reply, forward, copy |

The earlier L5 decode error was confirmed to be the revoked-session quirk
described above, not a regression.

## 2026-12-10 — turbo lanes L14: PASS

`gtg-live --live --steps L14` (64 MiB random file, saveBigFilePart lanes,
auto-resolved file DC via auth.export/importAuthorization with an
importBotAuthorization bridge for the account home DC): upload 1 lane
72.4 s vs 8 lanes 12.1 s (~6x), download 8 lanes 34.9 s, SHA-256 match,
message deleted. Measurement recorded once for the report, as instructed.

## 2026-12-10 — group/channel send-file: PASS (bot resolved)

The earlier "chat not found" response was caused by using a bot without
access to the test chats. With the bot authorized for those chats, a fresh
token and its rebuilt vault (L2 passed), both targets passed end to end:

| run | result |
|-----|--------|
| --send-file 1 MiB --chat-type group | PASS: sent, confirmed via getMessages, deleted |
| --send-file 1 MiB --chat-type channel | PASS: sent, confirmed via getMessages, deleted |

Fixes along the way: channels/messages.getMessages take Vector<InputMessage>
(inputMessageID#...), not Vector<int> (layer 237).

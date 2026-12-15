# Known issues

Живые и найденные при разработке баги: причина, исправление, тест. Владелец добавляет сюда новые записи.

## 1. Эхо-бот не принимал стикеры, GIF и другие нетекстовые сообщения (2026-12-06)

Симптом (живой прогон, A6-диагностика): сообщения со стикером, GIF и прочими нетекстовыми
типами не порождали ответа эхо-бота.

Причина (три независимых слоя):

1. **Приём MTProto**: `runtime.decodeMTProtoMessage` читал только `id/peer_id/date/message/from_id`
   и полностью игнорировал поле `media` (`messageMediaDocument` со стикером/GIF, `messageMediaPhoto`
   и т.д.), поэтому стикер приходил как пустое текстовое сообщение.
2. **Приём Bot API**: `decodeMessage` в `runtime/event.go` парсил только `text`, `caption` и
   `document`; поля `sticker`, `animation`, `photo`, `video`, `poll` и остальные не читались.
3. **Эхо-логика**: обработчики фильтровались условием `message.Text != ""` и отвечали только
   `sendMessage` с текстом — медиа-сообщения (пустой Text) отсекались даже до отправки.

Дополнительно: в сгенерированном `botapi.Message` поля медиа были `*json.RawMessage`, а не
типизированными структурами.

Исправление:

- Единая модель `runtime.Message.Kind` (перечисление) + типизированные аксессоры
  (`Photo()`, `Sticker()`, `Animation()`, `Voice()`, …) и структуры `Media` для обоих
  транспортов (`runtime/media.go`); неизвестный вид даёт `KindUnknown` с сохранением
  сырых данных (`Raw` для Bot API, `Media.Source` для MTProto), без ошибок.
- Декодеры обоих транспортов заполняют `Kind`/`Media` (Bot: `applyBotMedia`; MTProto:
  `applyMTProtoFields` + `decodeMTProtoMedia`, включая `messageService`).
- Эхо-режим: Bot API — `copyMessage` → `forwardMessage` → текстовое описание вида;
  MTProto — `runtime.InputMediaFromMessage` + `messages.sendMedia` (альбомы —
  `messages.sendMultiMedia` по `grouped_id`), универсальный запасной путь
  `messages.forwardMessages` с `drop_author`; `FILE_REFERENCE_EXPIRED` — перечитывание
  `messages.getMessages` и повтор один раз.
- Фильтры вида в пакете `runtime/filters` (`filters.Sticker`, `filters.Animation`, …).
- Поля медиа в `botapi` сгенерированы как типизированные структуры
  (генератор `cmd/botapigen`: известный тип объекта → структура, неизвестное → `json.RawMessage`).

Тесты:

- `runtime.TestBotMediaMatrix` — виды × Bot API JSON (декод + сохранение Raw).
- `runtime.TestMTProtoMediaMatrix` — виды × TL-декодер + построение `InputMedia`.
- `runtime.TestMediaWireMatrix` (client) — виды через wire-фейк (handshake →
  `updates.difference` → роутер): sticker/photo/poll/dice/text распознаны, InputMedia построены.
- `runtime.TestBotEchoMatrix` — `copyMessage` для всех видов через httptest.
- `runtime.TestMTProtoEntityRoundTrip`, `runtime.TestSendMediaRequestFlags`.
- Fuzz-smoke: `FuzzDecodeBotUpdate` (30s) и `FuzzDecodeMTProtoMessage` (26s) — PASS.
- `-race` по `runtime`, `client`, `botapi` — PASS.

Живое подтверждение и таблица «вид × транспорт» — в `docs/live.md` (шаг L10, A6).

## 3. Покрытие пробелов фейками (2026-12-15, Dec 14-3 sweep)

Список «не проверено живьём/частично» из этой страницы и README разобран по пунктам:

- **MTProxy plain (X1) и dd**: живые эндпоинты недоступны (plain не предоставлен,
  dd-апстрим мёртв) — закрыто покрытием на фейках: `core/obfuscation_modes_test.go`
  (kinds plain/dd/ee, stream round-trip каждого режима, неверный секрет не даёт
  plaintext, запрещённые префиксы GET/POST/TLS/echo отклоняются) и
  `core/obfuscation_test.go` (FakeTLS HMAC векторы, verify).
- **FakeTLS SNI**: смена домена детектируется на уровне политики
  (`FakeTLSDomain`), HMAC не включает SNI-суффикс — это свойство протокола,
  подтверждено тестом `TestFakeTLSWrongSecretAndDomain`.
- **WebSocket живьём**: повторный пробный доступ к wss-эндпоинтам DC из этой
  песочницы 2026-12-15 не прошёл (TLS к 149.154.167.51/91 оборван на egress);
  живой W1 PASS от 2026-12-08 остаётся в силе. Покрытие фейками полное:
  handshake accept/404/bad-accept/subprotocol, маскирование клиента, фрагменты,
  ping/pong, close, oversized/unknown-opcode/продолжение без старта, padded
  отклонён (#8) — `internal/bootstrap/websocket_test.go`.
- **Автообновление схемы по обоим транспортам раздельно**: MTProto —
  `schema/desktop_test.go` + `schema/loader_test.go` (fetch/roundtrip, mirror
  fallback, tamper, oversized, offline, pinned, track-reject); Bot API —
  `botapi/refresh_test.go` (загрузка реального source.html.gz: 416 типов,
  185 методов; невалидный HTML и HTTP-ошибки не трогают каталог; MTProto-схема
  не затрагивается обновлением Bot API и наоборот).
- **Turbo lanes**: `turbo/turbo_test.go` (round-trip, lossy/slow/duplicate,
  floodwait, wrong-size/conflict, migrate/cancel) + живой L14 PASS (8 lanes ~6x).
- **Авторизация сторонним Pyrogram-клиентом**: по-прежнему только структурный
  round-trip (живой прогон требует чужого аккаунта — вне правил песочницы).
- **Секретные чаты и звонки живьём**: недоступны по ограничению платформы
  (боты не создают секретные чаты и не звонят); покрытие фейками:
  `secret/` (handshake round-trip, файлы, TTL, подделанный DH/fingerprint,
  wire-фейк) и `calls/` (установление, g_a_hash/fingerprint, signaling,
  групповые, RTMP). Это ограничение платформы, не библиотеки.

## Ограничения, не являющиеся багами

- Ранее (2026-12-05): телефонный вход и 2FA, импорт Telethon StringSession,
  MTProxy dd/ee, WebSocket не проверялись живьём. С next-r9/r10 (2026-12-08)
  проверены живьём: 2FA QR-логин (U2 PASS), импорт Telethon StringSession (U1 PASS),
  MTProxy ee (X3 PASS ×4), WebSocket (W1 PASS intermediate/abridged; padded отклонён — #8).
  Осталось непроверенным живьём: MTProxy plain (X1, эндпоинт не предоставлен),
  MTProxy dd живой апстрим (dd endpoint — мёртв, dial принимает, getConfig EOF),
  живая авторизация сторонним Pyrogram-клиентом (покрыта структурным round-trip,
  см. docs/live.md «Кросс-формат» от 2026-12-08).

## 2. MTProto-эхо опроса падало с `invalid TL value` (2026-12-06, живой прогон A6)

Симптом: эхо полученного опроса через `messages.sendMedia` завершалось
`gtg: invalid TL value`.

Причина: `pollToTL` пересобирал объект `poll` из части полей (id/flags/question/answers),
теряя флаги `public_voters`/`open_answers`/`multiple_choice` и `hash`; кодировщик
требует присутствия всех полей, на которые указывают биты `flags`.

Исправление: passthrough — исходный объект `poll` из `messageMediaPoll` передаётся
в `inputMediaPoll` без пересборки (`runtime/media_send.go`).

Тест: живой прогон L10 (`poll → media PASS` в `evidence/live-capture/matrix-mt.json`),
регрессия — `TestMTProtoMediaMatrix`, фикстура `runtime/testdata/live/mt-082-poll.json`
(`TestLiveCaptureFixtures`).

## 3. Опция опроса с фото: `RPC 400 ANSWER_2_MEDIA_INVALID` (2026-12-06, живой прогон A6)

Симптом: отправка опроса, у которого одна из опций содержит фото (`answer.media`),
отклонялась сервером `ANSWER_2_MEDIA_INVALID`.

Причина: встроенный в ответ `messageMediaPhoto` внутри опции не принимается при
повторной отправке (медиа опций нужно заливать отдельно).

Исправление: `stripAnswerMedia` убирает `media` из опций при сборке `inputMediaPoll`
(текст опций сохраняется, вид poll эхо-ируется) — `runtime/media_send.go`.

Тест: живой L10 (`poll → media PASS` после фикса), юнит — `TestSendMediaRequestFlags`
и матричные тесты эхо.

## 4. Первый живой прогон L10 эхо-ил каждое сообщение (2026-12-06)

Симптом: до фикса обработчик L10 отвечал `copyMessage` на каждое входящее сообщение,
что давало десятки исходящих при спаме стикерами и нарушало бюджет ≤20 сообщений
за прогон.

Причина: не было гейта «один вид — одно эхо» и ранней проверки бюджета.

Исправление: `hasResult(kind, transport)` + ранний `rep.budget() >= 18` в обеих
ветках L10/L11; seed матриц из предыдущих прогонов.

Тест: повторные живые прогоны L10 уложились в бюджет (логи `evidence/L10-*.log`);
поведение закреплено в `cmd/gtg-live` (L10/L11).

## 5. L2 перезаписывал vault целиком и терял пиры (2026-12-07)

Симптом: `-send-file` молча доставлял файл в группу вместо лички владельца; после
прогона L2 в vault оставался единственный пир.

Причина: `runL2` собирал `session.Account` заново (только сессионные поля) и
переписывал файл vault новым Store — `Peers` и `Updates` затирались; `targetPeer`
при ненайденном GTG_CHAT_ID падал в fallback на единственный уцелевший пир.

Исправление: единая точка записи `saveVaultAccount` → `session.UpdateFile`
(чтение-изменение-запись под одним файловым локом, атомарная запись через
temp+rename, отсутствующий файл создаётся); L2 мержит поля в загруженный аккаунт.
Пиры владельца восстановлены. Коммит `92b718f`.

Тесты: `cmd/gtg-live` — TestSaveVaultAccountPreservesFields,
TestSaveVaultAccountSequentialStepsKeepState,
TestSaveVaultAccountParallelWritesKeepData; `session` —
TestUpdateFileCreatesMissingVault, TestUpdateFileParallelPutKeepsAllAccounts.

## 6. send-file уходил не в тот чат из-за fallback цели (2026-12-07)

Симптом: файл уходил в группу, отчёт называл не тот чат.

Причина: `targetPeer` при ненайденном GTG_CHAT_ID молча возвращал `ownerPeer`
(первый пир с access_hash), а `runSendFile` использовал жёсткий `inputPeerUser`
для любого пира.

Исправление: `resolveSendTarget` — по умолчанию только приватный чат владельца;
группа/канал только с `--chat-type group|channel` и `--confirm-chat`; пир,
которого нет в vault, — явная ошибка без fallback; конструктор по Kind через
`inputPeerFor(peer)`; ответ парсится `extractMTMessageFor(peer)`.

Тест: `cmd/gtg-live` — TestResolveSendTarget (private, group, channel,
неизвестный пир, пустой id, неверный тип).

## 7. Basic group / forum (2026-12-05) — ЗАКРЫТ

Обе строки матрицы закрыты живыми прогонами 2026-12-05: basic group
(«GTG Test Group», send/edit/delete MTProto PASS) и форум («GTG Test
Forum», создание топиков, сообщение в топик, getForumTopics, бот-админ).

## 8. padded-intermediate поверх WebSocket — ОТКЛОНЁН (2026-12-08, next-r11 B2)

Симптом: `-steps W1 -ws-transport padded` — TLS+WS PASS, но getConfig
или reconnect падали с EOF (1 PASS / 4 прогонов).

Разбор: сервер /apiws (DC2..DC5) роняет поток для padded-фреймов. По
документации Telegram (core.telegram.org) padded intermediate существует
для TCP-обфускации против DPI; официальные веб-клиенты по WS не используют
padded (ZaStoGram/форки официального клиента: abridged-пакеты по бинарным
WS-фреймам; tg-ws-proxy и веб-мосты читают abridged/intermediate). За 1 час
дефект на стороне сервера не воспроизвести/исправить нельзя.

Решение (next-r11 B2): padded ЗАПРЕЩЁН на WebSocket — DialWebSocket и
DialWebSocketExistingAuth возвращают `ErrWSPadded` (понятная ошибка:
«padded intermediate is not supported on websocket: the /apiws gateway
resets the stream; use intermediate or abridged»), без обращения к сети;
W1 отклоняет флаг `-ws-transport padded` сразу. По умолчанию WebSocket —
intermediate. Close-код сервера теперь виден: readMessage возвращает
wsCloseError{code} (Unwrap -> io.EOF), сообщение содержит close code
(напр. 1000/1001) вместо голого EOF. TCP-вариант padded (MTProxy dd) не
затронут и остаётся рабочим.

Тесты: TestWSPaddedRejected, TestWSCloseFromServerReportsCode — PASS;
полный пакет internal/bootstrap — PASS; fuzz FuzzWSFrameParse — PASS.

## 9. Экспорт учётки, импортированной из Telethon — ЗАКРЫТО кодом, живая проверка заблокирована учётными данными (2026-12-08, next-r11 B1)

Симптом (исходный): `Account.PyrogramString()` для учётки, полученной через
`session.ImportTelethon`, выдаёт строку с user_id=0.

Реализовано в next-r11:
- runtime-шаг PY1: подключение (GTG client) + users.getUsers(inputUserSelf);
  backfill UserID и Kind (is_bot → BotAccount) через fillSelfFromGetMe;
  vault перезаписывается (0600) и экспортируется в -pyrogram-out (0600).
- Unit: TestFillSelfFromGetMe (заполнение UserID/Kind; PyrogramString →
  ParsePyrogram round-trip; is_bot → BotAccount), TestIsAuthKeyDuplicated,
  TestLoadAuthorizationFingerprint — PASS; полный пакет cmd/gtg-live PASS.
- Структурная Pyrogram-проверка (python, чёрный ящик, без чтения кода
  Pyrogram): строка, экспортированная GTG, принимается
  MemoryStorage.open() (bytes=362) — PASS.

Живая aвторизация НЕ выполнялась/НЕ достижима с сохранёнными данными:
- GTG client (PY1, L5): «gtg: RPC response rejected» (с wrap-контекстом
  в next-r11: видна стадия/причина);
- python Telethon (чёрный ящик, pack/.stringsession): is_user_authorized()
  False, get_me() None;
- python Pyrogram (чёрный ящик): get_me → AuthKeyUnregistered.
Класс — нерабочие учётные данные (ключ не зарегистрирован сервером), НЕ
AUTH_KEY_DUPLICATED (для него в next-r11 report.add делает аварийную
остановку всех live-работ с кодом 2).

Полное закрытие возможно только со свежей сессией владельца (QR/SMS через
официальный поток); GTG не генерирует их сам и не трогал существующие
vault'ы. Session-строки сторонних клиентов не создавались и не сохранялись
(scratch-файлы удалены).

Тесты: TestFillSelfFromGetMe, TestIsAuthKeyDuplicated — PASS; Pyrogram
black-box open() — PASS; живой getMe — FAIL (AuthKeyUnregistered),
заблокировано мёртвыми учётными данными.

## 9. Экспорт учётки, импортированной из Telethon, несёт user_id=0 (2026-12-08)

Симптом: `Account.PyrogramString()` для учётки, полученной через
`session.ImportTelethon`, выдаёт строку с user_id=0.

Причина: Telethon StringSession не содержит user_id (только dc_id, ip, port,
auth_key) — импортировать его некуда. Pyrogram принимает такую строку
(структурный round-trip через `MemoryStorage.open()` — PASS), поскольку
авторизация MTProto идёт по auth_key; user_id в Pyrogram используется для
метаданных и обновлений.

Влияние: живая авторизация сторонним Pyrogram-клиентом по такой строке
не выполнялась; часть функций Pyrogram, опирающихся на user_id
(self-идентификация до первого getSelf), может вести себя иначе.
Полное закрытие — backfill user_id из getSelf в момент импорта
(`ImportTelethon` + getSelf), пока не реализовано.

Тесты: `TestPyrogramAndTelethonRoundTrip`, `TestTelethonRoundTripAndVault`
(PASS); ручной round-trip c Python Pyrogram 2026-12-08 (PASS, user_id=0).

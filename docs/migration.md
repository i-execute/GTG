# Миграция с main на arch-v2

Краткий путь для потребителей кода main.

## Кодогенерация удалена

Для динамических RPC не нужно генерировать Go-код. При первом обращении
библиотека читает встроенный `schema/builtin_bundle.dat`. В него при сборке
снимка входят `builtin_api.tl`, `builtin_mtproto.tl` и `builtin_wire.tl`;
каталог `schema/testdata/` используется тестами, не приложением.
Команда `cmd/tlgen` остаётся доступной отдельно.

## Клиентские вызовы

Было (typed, генерировалось): `client.Call(ctx, tlgen.MethodX{...}.Request())`.
Стало: `connection.Call(ctx, tl.Dynamic{Name: "messages.sendMessage", Fields: map[string]any{...}})`
или `connection.Invoke(ctx, "messages.sendMessage", client.Params{...})`
(где вложенные конструкторы передаются как `map[string]any{"_": "inputPeerUser", ...}`).
Полный каталог вызовов — cmd/gtg-live/req.go (готовые обёртки).

## Корневой фасад

`gtg.NewBot(...)` теперь принимает `ObjectInvoker`
(`CallObject(ctx, name, fields map[string]tlpack.Value)`) вместо TypedCaller;
результаты — `*tlpack.Object`, навигация через Field/EachField.

## Хранилище сессий

Пакет `session` читает хранилища GTS2 v2/v3 и записывает GTS2 v3.
Отдельный пакет `vault` использует GTVL v1; эти файлы не взаимозаменяемы.
Секреты — через secret.Box (зануление, маска, mlock на Unix).

## Гибридный KEM (opt-in)

Реестр KEM используется отдельно. Идентификатор KEM в заголовке GTC1
сам по себе не запускает обмен ключами и не меняет формат файлов GTS2/GTVL.
См. [раздел о KEM](crypto-agility.md).

## Тесты

Тесты и фикстуры включены в исходники. Запускайте `sh scripts/test-essential.sh`
на одной ревизии без наложения исторической ветки `tests`. `go build` не
включает файлы `*_test.go` в программу.

## Порядок обновления

1. Обновить зависимость до коммита arch-v2 (как GTG-bench: require на
   псевдо-версию коммита, go mod tidy && go mod verify).
2. Заменить typed-вызовы на Dynamic/Invoke (см. выше).
3. Прогнать `go vet ./...` и `go test -p 1 ./...` на этой ревизии.
4. Для турбо-режима и гибридного KEM — см. docs/architecture.md.


## Структуры событий при обновлении с v0.0.7

В коде потребителя указывайте поля по имени. Например:

```go
event := runtime.MessageReactions{
    Chat: chat, MessageID: id, Emojis: emojis, Raw: raw,
}
```

Этот литерал собирается и на v0.0.7, и после добавления нового поля события.
Позиционная запись `runtime.MessageReactions{chat, id, emojis, raw}` зависит
от внутреннего порядка и числа полей, поэтому требует правки при обновлении.
Тот же принцип применим к событиям `runtime.CallbackQuery` и `runtime.Update`.
Если событие поступает от библиотеки, менять способ его создания не требуется.

Это относится и к `botapi.APIError`: новый `MigrateToChatID` добавлен в
конец структуры. Старый литерал `botapi.APIError{429, "slow", time.Second}`
не компилируется с новой структурой. Вариант
`botapi.APIError{Code: 429, Description: "slow", RetryAfter: time.Second}`
собирается с обеими версиями.

Две экспортированные константы изменили значение, не тип. Значение
`botapi.GeneratedSchemaDigest` зависит от содержимого снимка. У
`schema.DesktopCommitURL` изменился запрос к устаревшему источнику
Telegram Desktop: раньше он выбирал только коммиты с изменением
`api.tl`, теперь получает вершину ветки `dev`. Если нужны неизменяемые
входные данные, используйте конкретную ревизию и проверенный снимок,
а не строку URL или прежнее значение дайджеста.

## Вложенные варианты Bot API

Обычный `encoding/json` теперь выбирает конкретный тип для вложенного
`input_message_content` в `botapi.InlineQueryResultArticle`. Например,
`{"message_text":"Привет"}` декодируется в `botapi.InputTextMessageContent`,
а объект с ещё неизвестным форматом сохраняется как
`botapi.UnknownInputMessageContent`. При повторном `json.Marshal` такого
объекта его поля возвращаются во вложенный JSON без обёртки `Object`.
Не проверяйте только один конкретный вариант без `type switch`: после
обновления схемы может прийти другой. Сравнивайте содержимое JSON, а не
порядок ключей или пробелы.

# Динамическая TL-схема

GTG находит метод или конструктор по имени в активном реестре `tlpack.Registry`. Приложению не нужно заново генерировать Go-типы, чтобы вызвать метод, добавленный в загруженной схеме. Файл описания схемы не реализует поведение нового серверного метода: вызывающий код всё ещё задаёт имя и параметры.

## Как выбирается версия

| Режим | Источник | Сеть |
| --- | --- | --- |
| `pinned` | Встроенная в этот бинарник схема, `schema.BuiltinLayer()` | Нет, кэш не требуется |
| `offline` | Проверенная копия активной схемы в каталоге кэша | Нет, включая сверку слоя TDLib |
| `track` | По умолчанию TDLib; Telegram Desktop можно выбрать явно | Да, только при явном разрешении/обновлении схемы |

### Основной источник: TDLib

Команда `gtg schema fetch`, автоматическое обновление клиента и `Resolve` в режиме `track` используют [серверную TL-схему TDLib](https://github.com/tdlib/td/tree/master/td/generate/scheme), а не `td_api.tl` (локальный JSON API библиотеки TDLib). Загрузчик разрешает один полный commit, затем по этому commit читает [Version.h](https://github.com/tdlib/td/blob/master/td/telegram/Version.h), `telegram_api.tl` и `mtproto_api.tl`. При неудаче запрос не переключается на плавающую ветку или чужой источник. `Fallback` допускает только уже проверенный кэш или builtin.

Для неизменяемого воспроизводимого снимка укажите `-revision <полный SHA>` и `-lock <путь>`. В lock для всех трёх **сырьевых** файлов указаны URL, размер и SHA-256; нет времени и ETag. Для совместимости с форматом кэша `api.tl` получает один технический префикс `// LAYER N\n`, поэтому его SHA отличается от сырого `telegram_api.tl`. `mtproto.tl` побайтно совпадает с upstream. Содержимое исходного заголовка Version.h не хранится в кэше: для независимой проверки заголовка скачайте URL из lock. Новая схема заменяет пространство прикладных RPC и не воскрешает удалённые методы. Добавляются только встроенные wire-оболочки и явно закомментированные upstream служебные объявления с тем же известным именем и ID; несовместимая wire-сигнатура отвергается.

```go
store, err := schema.NewTDLib(schema.TDLibOptions{Dir: "./schema-cache"})
if err != nil { return err }
loader, err := schema.NewLoader(schema.LoaderOptions{Mode: schema.ModeTrack, Store: store})
if err != nil { return err }
accepted, err := loader.Apply(ctx, client)
```

Компиляция Go-бинарника не требуется при появлении новой декларации из уже поддерживаемых TL-типов. Это не обещание поддержки нового транспортного протокола или неизвестного синтаксиса TL. Аналогичный принцип вызова по текущей схеме, а не по статическому списку методов, описан в [справочнике GoYGram](https://goygram.github.io/docs/GoyGram-Client-Reference).

Обновление того же номера слоя тоже поддерживается: если TDLib опубликовал новый commit, уже запущенные `Client` и `Managed` подхватывают новые методы, конструкторы и поля через `InvokeAny`/`BuildAny`. Сначала проверяются три исходника и компилируется новый реестр, затем весь снимок меняется одной операцией. Более раннее локальное наблюдение того же слоя не вытесняет позднее. Время наблюдения не доказывает родство git-коммитов. Явная установка пользовательской схемы не заменяется автоматической правкой того же слоя. Статические Go-имена и типы, отсутствовавшие при компиляции программы, не появляются; для них используется динамический API. Встроенный `pinned` сохраняет слой исходного снимка релиза; `BuiltinLayer()` сообщает его фактическое значение, а не последний слой в сети.

TDLib иногда включает служебный шаблон `…Prefix` и полный generic-метод под одним wire ID. GTG выбирает полный метод, только если имя, направление и все поля префикса точно совпали, а единственное дополнительное поле является `query:!X` с результатом `X`. Прочие конфликты ID отклоняются. Поэтому число уникальных wire-объявлений может быть меньше количества строк с явным ID. Пакет `msg_container` разобран специальным транспортным обработчиком. Для любого другого объявления схемы TDLib отсутствие скомпилированного плана является ошибкой обновления, а не причиной тихо удалить этот конструктор. Для обычных объявлений без явного `#ID` GTG вычисляет wire-номер по нормализованной [TL-сигнатуре](https://core.telegram.org/mtproto/TL). Нативные объявления `int`, `bytes` и других примитивов не становятся пустыми объектами. Внутренние методы TDLib могут присутствовать в реестре: это подтверждает схему и возможность сериализации, но не гарантирует, что публичный сервер принимает внутренний вызов. Явно назначенный номер остаётся авторитетным. Проверка доли CRC независимо сравнивает только явные номера; вычисленный номер не считается дополнительным подтверждением самого себя.

### Дополнительный источник: Telegram Desktop

Выберите `-source desktop` в CLI или передайте `schema.NewDesktop(...)` как Store. Этот трекер сначала разрешает вершину ветки `dev` репозитория `telegramdesktop/tdesktop`. Если получен полный SHA коммита, оба файла скачиваются по неизменяемым URL этой версии. Переход с GitHub на зеркало jsDelivr не меняет версию. Если источник метаданных недоступен, загрузчик может использовать плавающие URL ветки и оставляет `DesktopMeta.Commit` пустым: в этом случае согласованность ревизий ветки не гарантируется. Фактический URL, размер и SHA-256 сохранены отдельно для каждого файла. SHA-256 локального файла позволяет обнаружить порчу кэша, но не удостоверяет происхождение изменённого файла.

Для своих адресов `PrimaryBase`/`MirrorBase` задайте собственный `CommitURL` или `ResolveCommit`, если нужны метаданные. GTG не связывает произвольный источник с историей Telegram Desktop. В таком режиме за неизменяемые URL и соответствие сообщённой ревизии отвечает владелец источника. Закреплённая схема TDLib в `schema/telegram.lock.json` относится к отдельным инструментам генерации; это не метаданные текущей загруженной схемы Desktop.

## Применение в приложении

- `Resolve(ctx, opts)` загружает файлы, сверяет маркер слоя, разбирает декларации и проверяет лимиты, CRC и совместимость со встроенной схемой. Кандидат TDLib получает только совместимые служебные объявления; совместимый с прежними версиями режим Desktop объединяет кандидат с `Builtin()`. Полученный реестр компилируется перед заменой. `Fallback: true` допускает валидный кэш или встроенную схему; смотрите `Accepted.Report.Warnings`, а не только `err`.
- `TrackAndPersist` требует `ModeTrack` без fallback. Ошибка записи кэша является ошибкой операции. Это подходящий режим для явной команды обновления.
- `Loader.Apply` применяет готовую схему через переданный target. Параллельные обновления сериализуются; запрос с истёкшим контекстом не ждёт завершения чужой операции. Отклонение кандидата target не заменяет последнюю принятую схему.
- `FetchCandidate` сам по себе только загружает файлы. Для проверенной рабочей схемы используйте `Resolve` или `Loader`, а не трактуйте успешный HTTP-ответ как результат проверки.

## Восстановление кэша

Три обычных файла `api.tl`, `mtproto.tl` и `meta.json` сохраняют прежний формат. При изменении содержимого трекер временно оставляет старые тела в зарезервированных `.gtg-previous-*.tl`. Атомарная замена `meta.json` выбирает поколение целиком; если запись обрывается раньше, загрузчик сверяет основной или резервный файл с размером и SHA-256 из старых метаданных. Следующее успешное обновление убирает резервные файлы. Это защита от ошибок записи и остановки процесса, а не гарантия против отказа носителя. Файлы в каталоге кэша не предназначены для независимой ручной правки.

## Командная строка

```sh
go run ./cmd/gtg schema fetch -cache ./schema-cache
go run ./cmd/gtg schema use -cache ./schema-cache offline
go run ./cmd/gtg schema verify -cache ./schema-cache
go run ./cmd/gtg schema diff -cache ./schema-cache
```

Первая команда использует сеть. `verify` проверяет и компилирует кэш офлайн, а `diff` сравнивает фактически доступные клиенту декларации, включая проверенные wire-оболочки. После переключения в `offline` проверка и сравнение выполняются локально. Понижение слоя требует явного разрешения `-allow-lower`. Для воспроизводимых интеграционных тестов в `schema/testdata/` есть локальные снимки соседних слоёв 236 и 237; это фикстуры, а не утверждение о последней версии Telegram.

When multiple TDLib trackers share a cache, the metadata commit is serialized.
A slower fetch cannot overwrite a verified later-observed revision of the same
layer. One immutable commit cannot change its source digests. Tracking can only
replace a newer layer with an older one when explicitly allowed. Resolve with
fallback reports the conflict and returns the verified cached generation;
strict tracking returns an error. Observation order uses the local clock, not
Git ancestry. An explicit manual Restore is not a tracking operation.

Logical TL declarations end at a semicolon, not a physical newline. The parser
and CRC checker accept several declarations on a line and line breaks between
tokens; `//` comments still end at the physical newline and `/* ... */` comments cannot create declarations, layer markers or active service annotations. A truncated
declaration invalidates the update instead of silently publishing a partial
registry.

Runtime.Adopt requires matching positive layer metadata and a registry corresponding
to the supplied schema. A registry built separately is checked by complete field
layout, not just names, constructor IDs or a checksum. A failed manual adoption
leaves the previous runtime usable.

TDLib fetches reject HTTP redirects without requesting the redirect target.
The layer must be a positive, unambiguous decimal constant in Version.h.
Malformed or conflicting optional API layer markers invalidate the candidate.

For complete TDLib snapshots GTG validates referenced named boxed types before installation: an absent return type or field type, including optional and vector fields, cannot replace the working cache. Partial user schemas remain supported by `tl.ParseSchema`.

Concurrent `Store.Refresh` calls for the same cache file cannot overwrite the winning revision with a late request: that request returns `ErrStaleCache`. On Windows the `*.gtg-refresh.lock` sidecar is used only for synchronization and does not contain schema data.

Equivalent TL vector spellings such as `xs:(Vector int)` and `xs:Vector<int>` have the same wire format. Nested results like `= Vector (Vector int)` are parsed as `Vector<Vector<int>>`.

Use `active, send := conn.BindSchema()` when constructing a dynamic method across asynchronous work. Build against `active`, then call `send(ctx, request)`. The native or managed client validates the captured generation under its operation lock; a replaced or restored schema returns `client.ErrSchemaChanged` without submitting the obsolete request. Rebuild instead of resending the old value. An injected managed session must explicitly implement schema binding; otherwise a bound call returns `client.ErrSchemaBindingUnsupported` and never falls back to an unguarded call. Ordinary `Call` is unchanged.


For a dynamic RPC that must not lose fields, use `client.CallStrict(ctx, request)` (available on native and managed clients), or the sender returned by `BindSchema()`. These validate names recursively, including items in a vector and nested bare or boxed constructors, and reject reserved flag bits before sending. Named optional fields continue to determine their declared flag bits. `Schema.EncodeStrict` and `EncodedSizeStrict` apply the same checks locally. The legacy `Encode` and unbound `Call` remain permissive about extra map keys, which older callers may use for local metadata. A stale reconstruction of a typed message leaves `Message.Raw` unset if known fields would be omitted; the typed message and original native attributes remain available.

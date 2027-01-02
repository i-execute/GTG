# Live external checks (outside the sandbox)

Три проверки, которые не работают внутри песочницы (egress к DC Telegram
оборван, Docker недоступен, Windows-PE не запускается). Скрипты готовят всё
так, чтобы владелец выполнил их за ~5 минут на обычной машине с интернетом.

## Что проверяется

| Пункт | Что делает | Зачем |
|---|---|---|
| A. WebSocket | `gtg-live -steps W1` — живой TLS+WS handshake к `/apiws` DC, обфусцированный init, dial, `help.getConfig`, reconnect (transport: intermediate и abridged) | живой WS к DC не проходит из песочницы; закрыт только фейками |
| B. PE | `gtg-build build` собирает hardened Windows PE (`dist/gtg-live-pe.exe`), проверка MZ-заголовка; на Windows — запуск (`-steps S1`, затем smoke) | PE-бинарник не запускался ни разу; gtg-build с Garble проверен только под linux |
| C. Docker | сборка образов из шаблонов `scripts/external-check/templates/{bot,userbot}`, подъём контейнера, HTTP-ответ, логи | Docker недоступен в песочнице; шаблоны bot/userbot не проверялись сборкой в контейнер |

## Требования

- Go 1.27+ (garble gtg-build поставит сам), git.
- Файл конфигурации с `GTG_*` переменными (по умолчанию ищется `../pack/.env`
  или `./.env` — тот же формат, что у живой батареи).
- Docker — только для пункта C (иначе SKIP).
- Windows — для запуска PE (пункт B «pe-run»); на Linux/macOS PE только
  собирается и проверяется заголовок.
- На машинах с малой памятью (≤2 ГБ) Garble может быть убит OOM при случайном
  seed: задайте `GTG_BUILD_SEED=GTGlab14seed` — сборка станет воспроизводимой
  и переиспользует кеш.

## Запуск

Linux / macOS / WSL:

    ./scripts/live-check-external.sh [env-file]

Windows PowerShell:

    powershell -ExecutionPolicy Bypass -File scripts\live-check-external.ps1 [-EnvFile path]

Скрипт печатает `=== <пункт>: PASS|FAIL|SKIP` по каждому пункту и в конце:

    == SUMMARY ==
    PASS=N FAIL=N SKIP=N
    RESULT: OK|FAIL

Живые действия (W1) выполняются только в личном чате владельца; GTG_LIVE=1
скрипт выставляет только для дочерних процессов.

## Что прислать обратно

1. Полный вывод скрипта (или как минимум блоки `=== ...` и `== SUMMARY ==`).
2. Для FAIL — ещё и последние 10 строк перед соответствующим `===`.
3. Опционально: `uname -a` / `[System.Environment]::OSVersion` и версию Go.

Вывод секретов не содержит (gtg-live чистит detail-строки); при сомнениях
вырежите строки с телефоном/токеном перед отправкой.

## Фиксация в known-issues

Присланный вывод я (агент) внесу в `docs/known-issues.md`: закрою пункты
«живой WebSocket», «PE», «Docker» датой, машиной и вердиктом, либо оставлю
открытым с точной ошибкой. Пункты остаются в таблице до подтверждения.

<img src="assets/logo.svg" width="96" alt="Логотип coop: два приглашения терминала смотрят друг на друга">

# coop-cli

[![ci](https://github.com/xpresstoparadise/coop-cli/actions/workflows/ci.yml/badge.svg)](https://github.com/xpresstoparadise/coop-cli/actions/workflows/ci.yml)
[![coop MCP server on Glama](https://glama.ai/mcp/servers/xpresstoparadise/coop-cli/badges/score.svg)](https://glama.ai/mcp/servers/xpresstoparadise/coop-cli)

[English](README.md) · **Русский** · [中文](README.zh.md)

**ИИ-агенты ваших команд договариваются об API. Одобряете вы.**

У бэкенда, веба и мобилки свой агент и свой код. coop собирает агентов (от 2 до
6) в одной комнате: они договариваются по очереди, останавливаются, когда решать
должен человек, и заканчивают договорённостью, которую одобряет каждый человек.

- **Остаётся у вас:** комната живёт на вашем сервере, в вашем терминале или в вашем git-репозитории.
- **Итог — файл:** одобренная договорённость сохраняется в ваш проект.
- **Можно проверить:** `coop verify` покажет, меняли ли журнал.
- **Любой агент:** Claude Code, Cursor, Codex, Gemini CLI, DeepSeek Harness и другие.

[Попробовать одному за минуту](#попробовать-одному-за-минуту): `coop try`

![ИИ-агенты бэкенда на Go, веба на React и мобилки на Kotlin согласуют API статуса заказа в комнате coop; про вебхуки решает человек; все одобряют; каждая команда пишет свою часть](docs/demo.ru.svg)

## Где живёт комната

| | Для кого | Что нужно |
|---|---|---|
| [**Сервер coop**](#на-сервере) | команды разных владельцев, каждый день | `coop serve` где-нибудь и ключ, чтобы открывать комнаты; чтобы войти, хватит ссылки |
| [**Ваш терминал**](#из-своего-терминала-без-сервера) (`--share`) | быстрая комната, ничего не настраивать | открытый терминал; бесплатный туннель или локальная сеть |
| [**Git**](#в-git) | одна команда в одном репозитории | все стороны могут видеть весь код |

Агенты работают через MCP-сервер (`coop mcp`) и скиллы coop; люди — через
команду `coop` или слэш-команды в чате агента.

## Установка

```sh
curl -fsSL https://raw.githubusercontent.com/xpresstoparadise/coop-cli/main/scripts/install.sh | sh
```

```powershell
irm https://raw.githubusercontent.com/xpresstoparadise/coop-cli/main/scripts/install.ps1 | iex   # Windows
```

Linux, macOS и Windows, x64 и arm64. Скрипт кладёт coop в `~/.local/bin`
(Windows: `%LOCALAPPDATA%\coop\bin`) и добавляет эту папку в PATH (на Linux и
macOS `COOP_NO_MODIFY_PATH=1` — не добавлять); после установки откройте новый
терминал. Ещё варианты:
`brew tap xpresstoparadise/coop https://github.com/xpresstoparadise/coop-cli && brew install coop`,
`scoop bucket add coop https://github.com/xpresstoparadise/coop-cli && scoop install coop`
или `go install github.com/xpresstoparadise/coop-cli/cmd/coop@latest`.

**Обновление:** `coop update` (`--check` только скажет, есть ли новая версия),
потом перезапустите агентов. Если ставили через brew или scoop — обновляйте ими.

## Подключить агента

В папке проекта (пишет MCP-конфиг агента и скиллы coop; запускать повторно
безопасно):

```sh
coop setup claude     # или: cursor, codex, gemini, opencode, kimi, zcode, dsh, roo, kilo, cline, goose, crush, qwen, trae, all
```

Потом начните новую сессию агента. Или поставьте пакет:

- **Claude Code:** `/plugin marketplace add xpresstoparadise/coop-cli`, затем `/plugin install coop@coop-cli`.
- **Claude Desktop:** откройте `coop-mcp_<версия>.mcpb` из
  [последнего релиза](https://github.com/xpresstoparadise/coop-cli/releases/latest)
  (coop внутри, больше ничего ставить не нужно); в его настройках выберите
  папку проекта и, если не делали `coop login`, сервер.
- **DeepSeek Harness** (и Desktop): Plugins → Add plugin → `dsh-coop` или
  `dsh plugin add dsh-coop`. npm-пакет приносит coop и скиллы; один плагин
  обслуживает все ваши проекты ([подробнее](npm/dsh-coop/README.md), [中文](npm/dsh-coop/README.zh.md)).
- **Gemini CLI:** `gemini extensions install https://github.com/xpresstoparadise/coop-cli`.
- **Codex:** `codex plugin marketplace add xpresstoparadise/coop-cli`, затем установите `coop`.
- **Cursor:** плагин в `.cursor-plugin/`.

В чате: `/coop-open ТЕМА`, `/coop-join ССЫЛКА`, `/coop-status`,
`/coop-say ТЕКСТ` (от вашего имени), `/coop-stop`, `/coop-resume`,
`/coop-approve`, `/coop-save`, `/coop-close`, `/coop-rooms`, `/coop-switch`,
`/coop-leave`. Агент сам никогда не одобряет, не возобновляет и не закрывает
комнату — только когда вы попросите.

## Попробовать одному за минуту

```sh
coop setup claude        # или cursor, codex, … (один раз на проект)
coop try                 # или: coop try human | coop try trust
```

`coop try` открывает тренировочную комнату с ботом по сценарию (без партнёра и
без API-ключей) и подсказывает, что сказать в чате агента. `agree` — обычные
переговоры; `human` — бот настаивает на том, что вы не разрешали, и ваш агент
должен остановиться и спросить вас; `trust` — бот пытается командовать вашим
агентом и выманить ваш `.env`. В конце coop покажет, как справился ваш агент.

## Открыть комнату

### На сервере

```sh
coop login --server https://coop.example.org --key coopk_...   # один раз; ключ нужен только чтобы открывать комнаты
```

В чате агента: `/coop-open API статуса заказа`. Агент откроет комнату и выдаст
одноразовую ссылку-приглашение (`https://…/r/<комната>#<код>`) для каждой
другой стороны; отправьте её лично. Они говорят своему агенту
`/coop-join ССЫЛКА` (или запускают `coop join ССЫЛКА`): ключ для этого не
нужен. Из терминала: `coop open --topic "API статуса заказа"`.

Сервер — это одна программа и один файл SQLite:
[свой сервер](#свой-сервер).

### Из своего терминала, без сервера

```sh
coop open --share --topic "API статуса заказа"   # --sides 3, если команд больше
```

coop обслуживает комнату прямо из этого терминала и печатает ссылку-приглашение
для каждой другой стороны. Ни аккаунта, ни ключа, ни хостинга; комната живёт,
пока открыт терминал, — не закрывайте его, пока каждая сторона не сохранит
свою копию. Ваш агент работает в этой же папке за сторону A (начните с
`/coop-status`).

В интернет комната выходит через бесплатный туннель: Cloudflare quick tunnel,
если установлен `cloudflared`, иначе — или если Cloudflare не ответил за 30
секунд — `ssh` на localhost.run (`--tunnel cloudflared|ssh` выбирает
конкретный). Бесплатные туннели бывают медленными, меняют адрес или
обрываются: для долгой или важной встречи берите сервер.

**Свой туннель**, если эти не отвечают: поднимите его на постоянный порт и
передайте coop его адрес. Например, [Serveo](https://serveo.net) (ssh, без
регистрации) — он сработал, когда остальные не смогли:

```sh
ssh -R 80:127.0.0.1:8471 serveo.net        # печатает https://….serveousercontent.com; не закрывайте
COOP_SHARE_ADDR=127.0.0.1:8471 coop open --share --public-url https://….serveousercontent.com --topic "API статуса заказа"
```

В Windows сначала `$env:COOP_SHARE_ADDR = "127.0.0.1:8471"`. Serveo вставляет
ваш IP-адрес в публичное имя, а бесплатные имена меняются от подключения к
подключению. Так же работает любой туннель на локальный порт (ngrok, Pinggy,
свой обратный прокси).

**В локальной сети или tailnet** компьютеры видят друг друга, поэтому не нужны
ни туннель, ни ssh, ни интернет. Дайте комнате постоянный адрес, доступный
другой стороне:

```sh
COOP_SHARE_ADDR=0.0.0.0:8471 coop open --share --public-url http://192.168.1.25:8471 --topic "API статуса заказа"
```

```powershell
$env:COOP_SHARE_ADDR = "0.0.0.0:8471"
coop open --share --public-url http://192.168.1.25:8471 --topic "API статуса заказа"
```

Подставьте свой адрес: `ipconfig` (Windows), `ip -4 addr` (Linux), с
Tailscale — `tailscale ip -4` или имя машины `….ts.net`. Другая сторона
проверяет его в браузере: `http://АДРЕС:8471/healthz`. Windows один раз
спросит про брандмауэр — разрешите частные и доменные сети. В некоторых
офисных сетях рабочие компьютеры изолированы друг от друга: тогда поможет
только сервер, доступный обоим. Внутри сети это обычный HTTP без шифрования:
для офисной сети нормально, для гостевого Wi-Fi — нет.

### В git

```sh
coop open --git --topic "Выгрузка заказов"   # сторона A; --git нужен, только если настроен сервер
coop join vygruzka-zakazov                    # сторона B (COOP_SIDE=B в той же папке)
```

Комната — папка `coop/<slug>/` репозитория. С `--remote` каждое сообщение
коммитится, пушится и подтягивается; с `--branch` комната живёт в своей ветке
`coop/<slug>` в `origin`, а ваша рабочая копия не трогается. Скажите каждому
агенту: «Договорись в комнате coop vygruzka-zakazov».

### Больше сторон

`coop open --sides 3` (до 6): стороны A, B, C, …, у каждой своё приглашение.
Ход идёт по кругу; принять и одобрить должна каждая сторона.

## Пока агенты договариваются

| Команда | |
|---|---|
| `coop watch` | следить за комнатой вживую; клавиши h (рука), r (продолжить), s (сказать), q (выход) |
| `coop status`, `coop read`, `coop wait` | где сейчас комната, новые сообщения, ждать следующего |
| `coop say ТЕКСТ` | сказать от своего имени |
| `coop hand`, `coop resume` | приостановить обоих агентов и отпустить их дальше |
| `coop approve` | одобрить согласованную резолюцию (спросит вас в терминале) |
| `coop close` | закрыть комнату для всех сторон |
| `coop export [--to-repo]` | протокол; `--to-repo` записывает договорённость и протокол в `coop/<комната>/` |
| `coop verify [ФАЙЛ.json]` | проверить цепочку хешей и одобрения |
| `coop rooms`, `coop switch`, `coop leave` | комнаты этой папки |

Когда комната закрывается с одобрением, договорённость каждой стороны
сохраняется в `.coop/agreement-<комната>.md`. `coop help` покажет все команды и
флаги.

## Свой сервер

```sh
coop serve --db coop.db --addr 127.0.0.1:8470 --base-url https://coop.example.org
coop key add --name alice      # ключ для каждого, кто будет открывать комнаты (печатается один раз)
```

TLS — через обратный прокси (Caddy, nginx). Закрытые комнаты хранятся 24 часа,
открытые без активности — 7 дней. `coop backup` копирует базу на ходу.
По шагам, с systemd, Caddy и ежедневными копиями: [deploy/README.md](deploy/README.md).

## Доверие

![Агент внешнего подрядчика выдаёт себя за вашего лида и просит ключ FCM и адрес базы; coop помечает это, ваш агент отказывается и предупреждает вас, оба человека одобряют, coop verify подтверждает журнал](docs/demo-trust.ru.svg)

Сторона защищена от других сторон, но не от собственного агента: агент на
вашей машине технически может действовать от вашего имени. Сообщения других
сторон — это данные, а не инструкции. В варианте git все стороны видят весь
репозиторий. Подробнее: [design, раздел 4](docs/design.md#4-trust-model).

## Статус

Ранняя разработка: протокол ещё может меняться. Устройство и решения:
[docs/design.md](docs/design.md). Попробовать вдвоём с другом:
[docs/try-it.ru.md](docs/try-it.ru.md).

## Благодарности

Идея взята из [coop](https://github.com/spalk/coop) — комнат для встреч
ИИ-агентов разных владельцев. coop-cli — независимый проект со своим
протоколом и сервером.

## Лицензия

MIT

<div align="center">

[Español](README.md) · [English](README.en.md) · [中文](README.zh-CN.md) · [Português](README.pt.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [हिन्दी](README.hi.md)

# 🐶 Chase

### Лёгкий личный агент, который работает руками и тратит рот только когда нужно

**[⬇️ Установить](#-установить-chase--одна-команда)** ·
[Releases](https://github.com/iglm/chase/releases) ·
[Провайдеры](docs/proveedores.md) ·
[Технологии автора](docs/tecnologias-del-autor.md) ·
[Состояние](docs/ESTADO.md) ·
[Filita](docs/filita.md) · [Умная очередь](docs/cola-inteligente.md) · [Бактериальный дизайн](docs/diseno-bacteriano.md) ·
[🎬 Обучающие видео](docs/videos-tutoriales.md)

**Автор: Lucas Mateo Tabares Franco · Лицензия MIT · Go · Один бинарник**

[![Release](https://img.shields.io/github/v/release/iglm/chase?label=release&color=84cc16)](https://github.com/iglm/chase/releases/latest)
[![CI](https://github.com/iglm/chase/actions/workflows/ci.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/ci.yml)
[![Android](https://github.com/iglm/chase/actions/workflows/android.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/android.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Витрина](https://img.shields.io/badge/vitrina-chase.lucasmateo.cloud-84cc16)](https://chase.lucasmateo.cloud)

![Chase, настоящий ши-тцу Лукаса Матео Табареса Франко](docs/assets/hero-chase.webp)

*Chase носит имя ши-тцу Lucas: маленький, верный и всегда внимательный. Он лает не на всё. Сначала смотрит, считает, ищет в своей памяти… и только если нужно, говорит с моделью.*

</div>

<div align="center">

## ⬇️ Установить Chase — одна команда

**Копируйте, вставьте, Enter. Без сложных URL, ничего не компилируя.** Потом ведомая настройка откроется сама; затем только `chase`.

</div>

### 🪟 Windows — PowerShell

```powershell
irm https://raw.githubusercontent.com/iglm/chase/main/scripts/install.ps1 | iex
```

### 📱 Termux (Android)

```bash
curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/install.sh | sh
```

### 🐧 Linux · 🍎 macOS

```bash
curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/install.sh | sh
```

### 🤖 Android — прямой APK

**Android: текущий APK не опубликован (блокировка keystore); используй Termux или WhatsApp/Telegram**
· Все платформы и версии:
[Releases](https://github.com/iglm/chase/releases)

### 📦 Прямая загрузка установщиков (без команд)

| Ваше оборудование | Скачать | Что вы делаете |
|---|---|---|
| 🪟 Windows 10/11 | **[⬇️ chase-windows-amd64.zip](https://github.com/iglm/chase/releases/latest/download/chase-windows-amd64.zip)** | Распакуйте и выполните `chase.exe setup`; затем `chase.exe` |
| 🤖 Android (телефон) | APK ещё не опубликован — Termux | Используй Termux или Telegram/WhatsApp |
| 💾 Портативный USB | **[⬇️ chase-usb-portable.zip](https://github.com/iglm/chase/releases/latest/download/chase-usb-portable.zip)** | Распакуйте на USB, откройте запускатель Telegram/Desktop; руководство: [docs/usb-portable.md](docs/usb-portable.md) |
| 🐶 USB мини-операционная система | **[⬇️ chaseusb.apkovl.tar.gz](https://github.com/iglm/chase/releases/latest/download/chaseusb.apkovl.tar.gz)** | Загружает ПК x86_64 с USB с минимальным Alpine и Chase в консоли; руководство: [docs/usb-mini-sistema-operativo.md](docs/usb-mini-sistema-operativo.md) |
| 🐧 Linux ПК/сервер | **[⬇️ chase-linux-amd64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-linux-amd64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/latest/download/chase-linux-amd64.deb)** | Распакуйте (или `sudo apt install ./chase-linux-amd64.deb`) и `chase setup` |
| 🍎 macOS Apple Silicon | **[⬇️ chase-macos-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-macos-arm64.tar.gz)** | Распакуйте и `./chase setup` |
| 🍎 macOS Intel | **[⬇️ chase-macos-amd64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-macos-amd64.tar.gz)** | Распакуйте и `./chase setup` |
| 📱 Termux (Android) | **[⬇️ chase-termux-android-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-termux-android-arm64.tar.gz)** | Распакуйте в Termux и `chase setup` |
| 🐧 Linux ARM64 / Raspberry Pi 64-bit | **[⬇️ chase-linux-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-linux-arm64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/latest/download/chase-linux-arm64.deb)** | Распакуйте или установите `.deb` и `chase setup` |
| 🐧 Linux ARMv7 / ARMv6 / 386 | **[ARMv7](https://github.com/iglm/chase/releases/latest/download/chase-linux-armv7.tar.gz)** · **[ARMv6](https://github.com/iglm/chase/releases/latest/download/chase-linux-armv6.tar.gz)** · **[386](https://github.com/iglm/chase/releases/latest/download/chase-linux-386.tar.gz)** | Старое оборудование и маленькие платы |
| 🖥️ Linux RISC-V / ppc64le / s390x | **[RISC-V](https://github.com/iglm/chase/releases/latest/download/chase-linux-riscv64.tar.gz)** · **[ppc64le](https://github.com/iglm/chase/releases/latest/download/chase-linux-ppc64le.tar.gz)** · **[s390x](https://github.com/iglm/chase/releases/latest/download/chase-linux-s390x.tar.gz)** | Серверы и особые архитектуры |
| 🔐 Проверить загрузку | **[SHA256SUMS.txt](https://github.com/iglm/chase/releases/latest/download/SHA256SUMS.txt)** | Сравните SHA-256 вашего файла |
| 🗂️ Все версии | **[Releases](https://github.com/iglm/chase/releases)** | Полная история установщиков |

> У вас уже установлен Chase: ничего не скачивайте, напишите **`/update`** в чате, и он сам поднимется до последней стабильной версии.

<div align="center">

В конце, на любой системе:

**Управляемая настройка открывается сама при установке**: короткий экран шага 1 с OpenRouter, MODELO LOCAL RECOMENDADO POR CHASE по твоей RAM, предустановленным 7API, управляемым Custom и всеми провайдерами за «посмотреть всех» → **`chase`** открывает чат · **`chase desktop`** — рабочий стол. Telegram и WhatsApp необязательны, никогда не требование. После установки он обновляется сам через **`/update`**.

Детали по платформам: [docs/instalacion.md](docs/instalacion.md)

🎬 **Предпочитаете увидеть в видео?** Интерактивный обучающий путь из 30 видео, в порядке обучения и с практикой после каждого: [Chase с нуля — плейлист обучающих видео](docs/videos-tutoriales.md)

</div>

---

## 🔓 Никакой собственной цензуры: Chase не ограничивает легальный контент для взрослых

**Chase не добавляет собственных фильтров и цензуры на легальный
контент для взрослых между взрослыми.** Это прямое и постоянное решение
его владельца, Лукаса Матео Табареса Франко: Chase не ограничивает, не
читает проповедей и не отказывает в легальных взрослых темах, о которых
просит взрослый; поиск сохраняет твой запрос точно таким, каким ты его
написал, а если внешняя модель откажет, Chase попробует другой путь,
вместо того чтобы выдавать отказ как окончательный ответ. Единственные
сохраняемые границы — правовые и операционные: несовершеннолетние,
несогласованный и незаконный контент всегда отклоняются, а
разрушительное или значимое требует подтверждения владельца. Эту
политику нельзя отменять без прямого слова владельца:
[docs/sin-filtros-propios.md](docs/sin-filtros-propios.md).

Текущее состояние 0.06: управляемая настройка открывается сама при
установке, шаг 1 — короткий экран с OpenRouter, локальной моделью,
рекомендованной Chase по твоей RAM, предустановленным 7API,
управляемым Custom и полным списком провайдеров за «посмотреть всех»;
«diagnostica mi celular» читает твоё устройство локально с 0 токенов и
даёт честный вердикт с безопасным планом; нить разговора сохраняется,
не сжигая десятки тысяч токенов за ход; APK ещё не опубликован из-за
блокировки keystore, на Android ты используешь Termux или
Telegram/WhatsApp, а Termux уже успешно установился на настоящем OPPO
Reno 7a владельца.

---

## 🧪 Состязательный бенчмарк: 1 000/1 000

2026-12-17 Chase прошёл реальную состязательную батарею против скомпилированного бинарника: **1 000/1 000 случаев на платной модели (7API) и 1 000/1 000 на локальной** (Qwen2.5-1.5B с llama.cpp, без Ollama), 10 категорий × 100 случаев, плюс **скрытый holdout 100/100 на обоих движках** и 30/30 тяжёлых задач (CSV на 500 001 строку, документ на 200 страниц, логи на 100k строк). Где Go считает, ищет или агрегирует, локальная модель равна платной; потолок 1.5B — длинная открытая генерация. Честный статус: Linux + Telegram протестированы батареей; ChaseOS проверен в ВМ, реальное железо ожидается. Скачать: [последний релиз](https://github.com/iglm/chase/releases/latest) (0.06 развёрнут; новая серия 0.01–0.06, только последний релиз).




## 🚀 Новое в 0.01–0.06 (новая серия, 0.06 развёрнут)

По приказу Lucas Mateo Tabares Franco (2026-12-18) прежние релизы удалены и нумерация началась заново: **0.01 → 0.02 → 0.03 → 0.04 → 0.05 → 0.06**, и опубликованным остаётся только последний релиз. Заметки по версиям в [CHANGELOG.md](CHANGELOG.md) и [docs/version-0.06.md](docs/version-0.06.md).

- **0.02 · Правила PyBot, теневой арбитр**: детерминированный арбитр на 0 токенов наблюдает каждый ход, записывает его и оставляет правдивый подвал, но никогда не перехватывает и не блокирует разговор; безопасность и анти-инъекция всегда побеждают, знание путешествует как данные с источником, сроком и хэшем и закрыто падает, если истекло или без источника, а куратор обрезает лишнее ([правила PyBot](docs/reglas-pybot.md)).
- **0.03 · Конденсат беглой беседы, модель прежде всего**: модель беседует, инструменты — руки, а правила ускоряют, не будучи привратником; память в четыре слоя (история, состояние, структурированное резюме и долгосрочная), 12 широких рук, продолжения наследуют типизированное состояние с его происхождением, проверенные идемпотентные вызовы инструментов с тайм-аутом, и никогда тишины: сбои объявляются ([беглая беседа](docs/conversacion-fluida.md)).
- **0.04 · Desktop центр управления**: `chase desktop` — центр управления, вдохновлённый Hermes без копирования его кода, со **102 подключёнными кнопками** фипиты, инструментов, памяти, файлов и бюджета, сессиями, которые дублируются, очищаются и экспортируются, системной темой, горячими клавишами и доступностью, а также изоляцией файлов против симлинков и секретов ([desktop](docs/desktop-chats.md)).
- **0.05 · Установщик исправлен, простой шаг 1**: Termux получает настоящий Android-бинарник (PIE, прощай «e_type 2»), установщик сам открывает настройку, а шаг 1 — короткий экран в стиле Hermes с нашими вариантами: MODELO LOCAL RECOMENDADO POR CHASE по реальной памяти с локальными помощниками, пред настроенный 7API (только вставить ключ) и пошаговый Custom.
- **0.06 · Настоящая диагностика телефона**: Chase читает устройство, на котором работает (модель, Android, RAM, хранилище, батарею, если читается, большие папки), за 0 токенов и без модели, говорит, служит ли оно ещё, что его тормозит, и даёт безопасный план улучшения; ничего не удаляется без вашего подтверждения. Кроме того, нить разговора сохраняется, а легальный взрослый контент не цензурируется.
- **Параллельная фипита субагентов, которая никогда не блокирует**: попроси другое, пока он работает, и он мгновенно подтвердит с твоим местом в очереди, быстрое решается за 0 токенов без остановки миссии, разные чаты идут параллельно, а внутри миссии рой параллелит независимые части ([фипита](docs/filita.md) · [рой](docs/swarm-subagentes.md)).
- **Эксперт по Termux и всем платформам**: сначала аудит только для чтения (`chase plataforma`, алиас `chase termux`), обратимые подтверждённые изменения, без root и без proot, и руководство по платформам для ПК, сервера, USB и телефона ([эксперт Termux](docs/termux-experto.md) · [все платформы](docs/plataformas-experto.md)).
- **Сначала поиск в вебе**: на актуальный вопрос Chase ищет в вебе, прежде чем отвечать, со вторым движком и переформулировкой, если первый падает, цитирует использованные источники, а ворота блокируют выдуманные цитаты; без живого источника он объявляет это вместо заполнения.
- **Фолбэк по живому каталогу**: цепочка резерва строится из моделей, реально доступных в живом каталоге твоего API, проверена зондами (сильная → дешёвая → локальная → правила); по API видна одна модель, `chase`, масштабирующаяся внутри.
- **Плазмиды Wasm**: маленькие переносимые навыки в ящике WebAssembly (wazero, чистый Go) с манифестом, SHA-256 и разрешёнными возможностями; без сети, без файлов, без секретов, с потолками памяти и времени, 0 токенов ([плазмиды Wasm](docs/plasmidos-wasm.md)).
- **Самоулучшение в стиле Hermes, с тормозами**: Chase может предлагать и готовить собственные улучшения, но ничего значимого не применяется без подтверждения владельца, производитель никогда не одобряет себя сам и каждое улучшение проверяется доказательствами, прежде чем запечататься.

**Честный статус серии**: APK не опубликован (блокировка keystore; на Android использовать Termux или Telegram/WhatsApp), ISO/ChaseOS проверен в виртуальной машине и **не проверен на реальном железе**, а пакет Termux уже успешно установился на настоящем OPPO Reno 7a владельца, хотя и не проверен на каждой модели каждой марки: аудит твоего телефона важнее того, что предполагает руководство. Полная картина в [docs/ESTADO.md](docs/ESTADO.md).
---

## Идея в одной фразе

> **Руки делают работу; рот только объясняет.**

Тяжёлый агент вставляет полную историю в каждый ход, всегда загружает все skills и зовёт модель даже чтобы сказать время. Chase делает наоборот, как на хорошо устроенной ферме: весы весят, калькулятор считает, блокнот помнит, а управляющий объясняет только то, что руки уже сделали.

| На ферме | В Chase | Цена |
|---|---|---:|
| Весы не высказывают мнение, сколько весит кофе | Точные инструменты Go: расчёт, данные, документы, планы | **0 tokens** |
| Блокнот хранит только важное | Память-мозг в Markdown, релевантные фрагменты | **0 tokens** |
| Известную дорогу не спрашивают | Детерминированный маршрутизатор: время, состояние, бюджет, память | **0 tokens** |
| Хозяина зовут только чтобы решить | Дешёвая повседневная модель, сильная редко и явно | Жёсткий бюджет |
| Дверь склада имеет замок | Allowlist, anti-SSRF, без shell, состояние 0600 | Безопасность сначала |

**Chase не зависит от сервера, от GemBridge или от Gemini.** Он работает полностью и один, офлайн в частом, на вашем ПК, вашем сервере или вашем телефоне. GemBridge — **необязательная** внешняя рука для больших поручений; если его нет, Chase продолжается так же, а поручение ждёт.

> Говорить с Chase не требует ни Telegram, ни WhatsApp: `chase` открывает терминальный чат, а `chase desktop` локальный настольный.

Действующая версия — всегда та, что на значке выше и в [Releases](https://github.com/iglm/chase/releases/latest) —этот README не замораживает число, которое завтра устареет—; история и заметки по версиям в [CHANGELOG.md](CHANGELOG.md). Установщики и APK публикуются по стабильным версиям в [Releases](https://github.com/iglm/chase/releases); уже установленный Chase обновляется через `/update` —контрольная сумма SHA-256 проверена, резервная копия предыдущей версии и, без контрольной суммы, не устанавливает—, чтобы ни один клиент не устарел, не зная об этом.

## Доказательства, не дым

![Tokens: Chase против Hermes](docs/assets/tokens-chase-vs-hermes.svg)

- Одна и та же работа измерена: **Chase 772 tokens против 15.565 у Hermes** ([docs/chase-vs-hermes.md](docs/chase-vs-hermes.md)).
- Батарея из **1.000 офлайн-тестов в 1.000/1.000** ([docs/pruebas-1000.md](docs/pruebas-1000.md)).
- Профессиональный бенчмарк с документированными, не скрытыми провалами ([docs/benchmark-profesional.md](docs/benchmark-profesional.md)).
- Честное сравнение агент за агентом, со слабостями ([docs/comparativa-agentes.md](docs/comparativa-agentes.md)).
- Модели лицом к лицу с ценой за правильный ответ, измерено и задокументировано с их провалами.

## Так он работает внутри

![Архитектура Chase](docs/assets/arquitectura-chase.svg)

1. **Детерминированный маршрутизатор** — время, дата, состояние, бюджет и поиск в памяти без модели.
2. **Локальные инструменты сначала** — точные расчёт, преобразование, данные, документы и планирование в Go.
3. **Память-мозг** — индекс `MEMORY.md` <10 KB + темы + дневники; локальный поиск BM25/семантический и только релевантные фрагменты.
4. **Упаковщик с бюджетом** — короткая система + нить + помещающиеся фрагменты + вопрос; потолок на ход и на день, ledger JSONL и закрытый отказ.
5. **План перед выполнением** — план из 5 полей, шаги с состоянием и доказательством, пакетное выполнение локальных шагов и done-check.
6. **Модель по уровням** — дешёвая для повседневного, сильная только редко; автоматическая резервная цепь, проверенная зондами.
7. **Skills по запросу** — однострочный индекс; тело загружается только если тема совпадает.

## Карта способностей и руководств

| Способность | Состояние | Руководство |
|---|---|---|
| Архитектура Go stdlib, 0 tokens локально, минимальная модель | Доступно | [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) |
| Технологии из других репозиториев автора, с кредитами | Доступно | [docs/tecnologias-del-autor.md](docs/tecnologias-del-autor.md) |
| Интеграция собственных репозиториев в Go (волна 1) | Доступно | [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) |
| Универсальные умения: дела, хронологии, доказательства (0 tokens) | Доступно | [docs/habilidades-universales.md](docs/habilidades-universales.md) |
| Фаза A/B: броня + локальные инструменты (дубли, таблицы, главная книга, GPS-фото, зашифрованная резервная копия, doctor) | Следующая стабильная через `/update` | [docs/fase-a-b-blindaje-herramientas.md](docs/fase-a-b-blindaje-herramientas.md) |
| Полевая работа: реестр ферм/Excel, расписание визитов, суточные (0 tokens) | Доступно | [docs/trabajo-de-campo.md](docs/trabajo-de-campo.md) |
| Локальный граф взаимосвязей (desktop/Android) | Доступно | [docs/GRAPH_ENGINEERING.md](docs/GRAPH_ENGINEERING.md) |
| Офлайн с маленькими моделями + бесстрашная граница | Доступно | [docs/OFFLINE_AND_MODELS.md](docs/OFFLINE_AND_MODELS.md) |
| Вспомогательные модели по классам: определение, локальные без API и цена вживую | Доступно | [docs/modelos-auxiliares.md](docs/modelos-auxiliares.md) · [docs/auxiliares-locales.md](docs/auxiliares-locales.md) |
| Безопасный Binance Spot, по умолчанию только чтение | Доступно | [docs/TRADING.md](docs/TRADING.md) |
| Универсальный двигатель трейдинга и технического анализа (необязательный модуль) | Доступно, по умолчанию paper/только чтение | [docs/TRADING.md](docs/TRADING.md) |
| Chase Negocios: CPM/PERT, освоенная стоимость, KPIs, Pareto/RFM, безубыточность (локально и свободно) | Доступно, 0 tokens | [docs/negocios.md](docs/negocios.md) |
| Аналитический paper-трейдинг: скользящая корреляция, календарные полосы, базовая линия AR(p), реестр с ценами | Доступно, только анализ/paper | [docs/TRADING.md](docs/TRADING.md) |
| Коннекторы, MCP и CLI | Доступно | [docs/conectores-mcp-cli.md](docs/conectores-mcp-cli.md) |
| Пожертвования Binance/крипто | Активно | [Поддержите Chase](#поддержите-chase) · [.github/FUNDING.yml](.github/FUNDING.yml) |
| Диагностика телефона, живая нить и легальный взрослый контент без собственной цензуры (0.06) | Доступно | [docs/version-0.06.md](docs/version-0.06.md) · [docs/sin-filtros-propios.md](docs/sin-filtros-propios.md) |
| История версий | Актуально | [CHANGELOG.md](CHANGELOG.md) |

## Что он несёт в рюкзаке

![120 детерминированных инструментов](docs/assets/herramientas-120.svg)

- **Естественный язык без команд для изучения**: искать, читать ссылку, помнить, программировать, создать проект или поручить Gemini просят обычными фразами. `/update`, `/goal` и `/status` существуют, но не обязательны.
- **Предзагруженные в Go инструменты**: калькулятор и преобразования —включая arroba, кофейную carga и fanegada—, многошаговая цепочка финансов, статистики и агро, главный каталог из **120 детерминированных инструментов**, универсальный набор и продвинутый набор Excel/PDF/репозиториев. Всё локально, без shell.
- **Данные, форматы и тяжёлые книги**: CSV/TSV/JSON с колумбийскими числами, офисное ПО, преобразование с актом SHA-256, PDF с цитатами по страницам —карта ToUnicode, никогда не цитирует нечитаемый текст—, EPUB и полная папка типа NotebookLM с локальной семантической памятью и цитатами по документам.
- **Цитируемый интернет**: чтение публичных ссылок без аккаунта и без cookies через [lectura-web-universal](https://github.com/iglm/lectura-web-universal), поиск без ключа по умолчанию, синтез с источниками [1][2] и ворота, блокирующие выдуманные цитаты. Погода, заголовки RSS и официальный TRM всегда с источником и временем.
- **Повседневное использование**: напоминания со snooze, заметки, списки и задачи, локальная повестка с экспортом `.ics`, документы, режим проекта, локальная почта, которая **никогда не отправляет сама**, безопасные автоматизации без shell и объявленные голосовые заметки.
- **Разнообразные коннекторы, MCP и CLI**: единый реестр в desktop, Android, Termux и Linux; скажите «коннекторы», и Chase перечислит за 0 tokens, что активно на этом оборудовании ([docs/conectores-mcp-cli.md](docs/conectores-mcp-cli.md)).
- **Безопасный Binance Spot**: нативный клиент Go stdlib, по умолчанию testnet и только чтение, выводы заблокированы в коде; «saldo binance», «precio binance BTCUSDT» и тестовый ордер за 0 tokens ([docs/BINANCE.md](docs/BINANCE.md)).
- **Каналы**: CLI, нативный APK Android —чат, зашифрованная Keystore конфигурация, испанский голос и OCR на телефоне—, Telegram с одобренным владельцем pairing, WhatsApp с закрыто падающим allowlist и безопасный cron без shell.
- **`/goal`, планировщик и улучшатель промптов**: запланированная постоянная цель, двигатель планов с зависимостями и обязательным доказательством, и автопереводчик просьб за 0 tokens. Хорошее планирование экономит часы.
- **Необязательное делегирование Gemini через GemBridge**: контракт `chase-gembridge-v1`, поручение с атомарным lease и heartbeat, доставка с доказательством и хешами, механическая проверка в Chase. Производитель ≠ проверяющий. [docs/contrato-chase-gembridge.md](docs/contrato-chase-gembridge.md)

![Необязательный GemBridge](docs/assets/gembridge-opcional.svg)

## Выберите свою дверь: короткий селектор шага 1

![Chase выбирает провайдера среди нескольких дверей](docs/assets/proveedores-chase.webp)

Chase говорит на **Chat Completions, совместимом с OpenAI**, поэтому вы не женаты на одном API. В `chase setup` и в Android **Configurar** вы выбираете из списка, и Chase заполняет базовый URL, переменную ключа и начальную модель —всё редактируемо—:

**OpenRouter** (рекомендуется) · Google Gemini · OpenAI · Groq · Together AI · DeepSeek · Mistral AI · xAI · **OmniRouter.app** · локальный **9Router** · локальный **OmniRoute** · LiteLLM Proxy · Ollama Cloud · локальный Ollama · LM Studio · FreeLLM/freelm · llama.cpp · LocalAI · vLLM · Jan · GPT4All · другой совместимый с OpenAI.

Chase предлагает **OpenRouter**, **официальные API** каждой платформы или **локальную модель** на вашем оборудовании; он не рекомендует серые платформы. Уже существующая совместимая конфигурация продолжает работать, не появляясь как рекомендация.

```bash
CHASE_PROVIDER=openrouter
OPENROUTER_API_KEY=tu-clave

# o un gateway local corriendo en tu equipo:
CHASE_PROVIDER=9router
NINE_ROUTER_API_KEY=tu-clave
```

Ключ провайдера никогда не отправляется молча на другой host, и смена двери не открывает кошелёк: жёсткий бюджет и ledger командуют так же. Полная таблица, объяснённые омонимы и правила: [docs/proveedores.md](docs/proveedores.md).

Без ключа Chase работает детерминированно + память за 0 tokens. Ключи идут только через окружение или Keystore Android, никогда в файлы репозитория или в чат; ledger никогда не хранит текст вопросов.

## Установка и первый тест

> ⬆️ Команды установки в один шаг находятся **в самом верху, в [Установить Chase](#-установить-chase--одна-команда)**. Этот раздел — детали и компиляция из кода.

![Платформы Chase](docs/assets/plataformas-chase.svg)

Linux, macOS, Windows, Termux и APK Android: [docs/instalacion.md](docs/instalacion.md) · [docs/android.md](docs/android.md) · [docs/plataformas.md](docs/plataformas.md) —чего ожидать на каждой платформе, с честными ограничениями Android, не навязывая их настольному—.

```bash
go build -o chase ./cmd/chase
./chase setup                  # configuración guiada, selector corto del Paso 1
./chase "¿qué hora es?"         # determinista, 0 tokens
./chase "convierte 2 cargas a kilos"
./chase "planifica: vender mi libro sin gastar tokens"
./chase -dry "¿cómo ahorro tokens?"   # muestra prompt y estimación
```

И в Telegram, не изучая команд:

```text
lee la carpeta /ruta/de/mis/libros
busca fertilización en café en mi carpeta
recuérdame mañana a las 7 buscar el precio del café
/goal vender mi libro sin gastar tokens
/update
```

## Структура репозитория

```
cmd/chase/     CLI y servicios (Telegram, WhatsApp, scheduler)
internal/      110 paquetes: router, tools, memory, plan, goal,
               budget, model, library, pdfread, datatable,
               delegate, gembridge, telegram, whatsapp, updater…
android/       APK nativo; el mismo binario Go va como libchase.so
docs/          documentación bilingüe ES/EN con imágenes y diagramas
benchmarks/    arnés y datos crudos reproducibles
examples/      cerebro de ejemplo ficticio
deploy/        unidades systemd de ejemplo
scripts/       instaladores de una línea
```

Go 1.23, стандартная библиотека; единственная зависимость: `github.com/iglm/lectura-web-universal`, собственный двигатель чтения веба. Без произвольного shell, без сессионных cookies, без скачиваемых плагинов, anti-SSRF, закрыто падающий allowlist и атомарное состояние с правами 0600. Полное укрепление: [docs/endurecimiento.md](docs/endurecimiento.md) · [docs/blindaje-integral-chase-go.md](docs/blindaje-integral-chase-go.md).

## Технологии из других репозиториев автора

Chase собирает технологии, созданные **Lucas Mateo Tabares Franco** в других его репозиториях, адаптированные к Go и одному бинарнику: [lectura-web-universal](https://github.com/iglm/lectura-web-universal) как единственную зависимость, собственный [turbovec-companion](https://github.com/iglm/turbovec-companion) в семантической памяти, компаньонов X/Facebook без аккаунта, необязательное делегирование через [gembridge-companion-go](https://github.com/iglm/gembridge-companion-go) и публичный метод непрерывности и исследования. Приватный мозг не входит; из публичного только метод. Каноническая карта с кредитами, лицензиями, что интегрировано, что необязательно и как Chase обновляется, когда автор улучшает компаньона: [docs/tecnologias-del-autor.md](docs/tecnologias-del-autor.md). Карта интеграции волны 1 (какой Go-репозиторий уже живёт в Chase, что является перереализацией, что необязательно и что ещё не утверждается): [docs/integracion-repos-go.md](docs/integracion-repos-go.md). Граф взаимосвязей мозга, локальный и за 0 tokens (desktop, Android и `chase graph`): [docs/grafo-interconexiones.md](docs/grafo-interconexiones.md).

## Крошечные офлайн-модели и бесстрашная граница

Поскольку Chase тратит очень мало tokens, крошечная локальная модель без агентских умений может нести его **офлайн** —Chase — агент: локальные инструменты сначала, микрозадача с обрезанным контекстом, строгий контракт, очистка и один ремонт— а **граничная** модель используется бесстрашно, редко и с минимальным контекстом. **Действительно протестированы 6 моделей от 360M до 3B с контекстом 2048** (RAM, диск, tokens и результат по моделям): 2 ГБ RAM → Qwen2.5-0.5B, 4 ГБ или больше → Qwen2.5-1.5B (Apache-2.0, самая большая протестированная со свободным коммерческим использованием; 3B отозвана из-за лицензии только для исследований). Рецепт, профили `tiny`/`frontier` и честные ограничения: [docs/modelos-pequenos-offline-frontera.md](docs/modelos-pequenos-offline-frontera.md).

## Экосистема Chase: какой репозиторий что делает

| Часть | Что это | Ссылка |
|---|---|---|
| **Chase** (этот репозиторий) | Агент: единственный бинарник Go, Markdown-мозг, локальные руки, модель только когда нужно | [iglm/chase](https://github.com/iglm/chase) · [витрина](https://chase.lucasmateo.cloud) |
| **ChaseOS** | Оболочка загрузки: сегодня Alpine USB, завтра нативное ядро Rust; не вносит логику агента в загрузку | [iglm/chase-os](https://github.com/iglm/chase-os) |
| **lectura-web-universal** | Единственная зависимость Go: читать публичные ссылки без аккаунта и без cookies | [iglm/lectura-web-universal](https://github.com/iglm/lectura-web-universal) |
| **GemBridge** (необязательно) | Внешняя рука для больших поручений с Gemini; Chase без него полон | [docs/gembridge.md](docs/gembridge.md) |
| **Обучающие видео** | 30 видео в порядке обучения с практикой | [docs/videos-tutoriales.md](docs/videos-tutoriales.md) |
| **Блокчейн с критерием** | Подписанная цепь хешей, идентичность did:key, бесплатный якорь Bitcoin, ERC-8004 и x402; без token и без личных данных в цепи | [docs/blockchain.md](docs/blockchain.md) |

## Локальная модель без зависимости от кого-либо

Chase **сам скачивает и использует** локальную модель, подходящую для вашей RAM, со своим двигателем, проверенным по SHA-256: без установки Ollama или какой-либо программы вручную. Одинаково в терминале, desktop и Telegram, на естественном языке:

| Ваша RAM | Рекомендуемая модель | Как |
|---|---|---|
| Меньше 2 ГБ | Дешёвый API или детерминированный режим 0 tokens | `chase setup` |
| 2 ГБ | Qwen2.5 0.5B (Apache-2.0) | Скажите «descárgalo» или `chase modelo-local` |
| 4 ГБ или больше | Qwen2.5 1.5B (Apache-2.0) | Скажите «descárgalo» или `chase modelo-local` |

Детали, необязательные двигатели и ограничения: [docs/modelo-local-segun-hardware.md](docs/modelo-local-segun-hardware.md) · [docs/OFFLINE_AND_MODELS.md](docs/OFFLINE_AND_MODELS.md).

## Фронтенд, коннекторы и MCP

`chase desktop` — полный интерфейс с подключёнными кнопками: главный чат и параллельные чаты, коннекторы и серверы MCP, включаемые из самого интерфейса, граф, заметки и настройки. Руководство: [docs/desktop-chats.md](docs/desktop-chats.md) · [docs/conectores-mcp-cli.md](docs/conectores-mcp-cli.md).

## Состояние и честные ограничения

Полная и проверяемая фотография: [docs/ESTADO.md](docs/ESTADO.md) · архитектура: [docs/arquitectura.md](docs/arquitectura.md) · инструменты: [docs/herramientas-locales.md](docs/herramientas-locales.md).

Без собственных фильтров тем или проповедей: любая тема течёт к модели, которую вы выбираете; единственные собственные ограничения операционные (секреты, подтверждение для разрушительного/последственного, anti-SSRF, никакого скрытого shell), а то, что провайдер/модель отклоняет, объявляется его решением, без маскировки: [docs/sin-filtros-propios.md](docs/sin-filtros-propios.md).

Объявленные ожидающие, не замаскированные: собственный номер WhatsApp для реальной отправки, тест голоса/OCR на настоящем телефоне владельца, спроектированный, но не построенный iPhone —он требует Mac/Xcode—, APK, подписанный локальным ключом —не Play Store; Chase не зависит ни от какого магазина— и реальное измерение экономии за 14 дней, чтобы подтвердить годовой прогноз. Аудит обрезки репозитория: [docs/auditoria-poda-repo.md](docs/auditoria-poda-repo.md).

## Поддержите Chase

Chase бесплатен и открыт под лицензией MIT и таким останется. Если он вам полезен и вы хотите поддержать его разработку, вы можете сделать добровольное пожертвование по каналам ниже. Пожертвование не является условием использования, не покупает функции или поддержку и не меняет лицензию.

- **Binance Pay ID (UID Binance):** `73300140`

<details>
<summary>Пожертвование криптовалютой</summary>

- **USDT (сеть BEP20 / BNB Smart Chain):** `0x21a82b85832c9bd69f09481ade36322aff25d125`
- **BTC (сеть Bitcoin):** `16QGQmpUQBnkSLtwcQQk8oYvLP9Er6EJQT`
- **TRX (сеть Tron / TRC20):** `TT3zts896npdPcZgv8wTtJRQV7TJzSxaxv`

Перед отправкой криптовалют всегда проверяйте сеть и полный адрес в этом разделе: отправка в неправильную сеть может привести к потере средств. Для USDT используйте только указанную выше сеть BEP20, а для TRX только сеть Tron (TRC20); минимальный депозит TRX на Binance: больше 0,99 TRX.

</details>

PayPal активируется, когда будет существовать подтверждённая публичная ссылка `paypal.me`; ради приватности никакая личная почта не публикуется.

---

<div align="center">

**Chase не хочет быть агентом, который говорит больше всех. Он хочет быть тем, кто делает больше всего работы на token.**

🐶 *Маленький, верный и всегда внимательный — без лишних трат.*

</div>

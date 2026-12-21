# Chase for Android (native APK)

[Español](android.md) · [English](android.en.md)

Chase also lives on the phone as an **Android app** — no Termux,
no server, no commands to learn. The real Chase Go binary is
embedded in the APK (`libchase.so`, arm64-v8a: real phones) and the
app shows **the same Windows desktop interface adapted to a phone
screen**: same design, same sections and visible capabilities, with
a phone-only section inside the same sidebar for settings, status,
Telegram/cron, speak, listen, read photo, 14-day savings, and the
native graph. There is no parallel interface. Cerebro memory, token
ledger, assignments and cron all live in the app's private storage.

## Install

Download `Chase.apk` from
[Releases](https://github.com/iglm/chase/releases) and open it on
the phone (Android will ask to allow installs from that source the
first time). Requires Android 8.0+ (API 26). Verify the published
SHA-256 next to the APK. To update, install the new APK over the
previous one: with the stable key your data and configuration are
kept, with nothing to uninstall.

## Use

1. Open Chase; you will see the same desktop interface adapted to the phone. If you already have Chase configured in Termux on that phone, the APK detects it by itself: it requests the Termux command permission on open and, when you grant it, imports your configuration (any provider in the catalog, encrypted in the Keystore, never overwriting its own configuration) and enters with a model, with nothing to configure again; the "Importar configuración de Termux" button repeats it whenever you want. Without Termux, in the sidebar phone section, tap **Configurar** (Settings): OpenRouter key (recommended) or official/local, your own
   Telegram bot token (BotFather) and your numeric owner ID. Keys
   are stored **encrypted with the Android Keystore** and only enter
   the Chase process; without a model key it answers deterministically
   and from memory, 0 tokens.
2. Write naturally: "search who is…", paste a link, "remind me
   tomorrow at 7…", "ask Gemini to…", or a long text (chunked under
   budget).
3. **Telegram/cron** starts the foreground service (visible
   notification, as Android requires): the bot answers on Telegram
   and cron jobs run from the phone. Tap again to stop it.

Web search on the phone: configure your own SearXNG or a
Brave/Tavily key in Settings; reading links works without it.

## Build from source

No Gradle: Go + JDK 17+ + Android SDK (platform 35, build-tools
35).

```bash
bash android/build-apk.sh   # -> android/dist/Chase.apk + .sha256
```

The script builds Chase for `android/arm64`,
embeds it as a native library, compiles the Java UI with `javac`,
dexes with `d8`, packages with `aapt2`, aligns and signs with
`apksigner`. Without `CHASE_KEYSTORE` it generates a local debug
key; for Play, sign with the owner's key (`CHASE_KEYSTORE`,
`CHASE_KEYSTORE_PASS`, `CHASE_KEY_ALIAS`) and build the AAB with the
full listing. CI (`.github/workflows/android.yml`) builds and
verifies the APK on every `android/`, `cmd/` or `internal/` change.

Author: Lucas Mateo Tabares Franco · MIT License

## API, model and automatic fallback

In **Settings** you pick the provider from a **dropdown**:
**OpenRouter is the recommended default**, alongside official APIs, local 9Router,
OmniRouter.app, Google, OpenAI, Groq, Together, DeepSeek, Mistral,
xAI, local OmniRoute, LiteLLM, Ollama Cloud/local, LM Studio and
any other OpenAI-compatible API. Choosing fills in editable base
URL and starting model. Local gateways must be running and
reachable from the phone. Table: [proveedores.en.md](proveedores.en.md).
You can add **fallback models** on the same API (comma-separated)
and **other fallback APIs**
(`https://api.example.com/v1|model|key`, `;`-separated): if the
primary fails (network, key, rate limit, 5xx), Chase walks the
chain automatically, in order, Hermes-style. Android DNS is fixed
too: when the system resolver is missing or loopback
(`[::1]:53`), Chase uses public DNS (or `CHASE_DNS`).

Web search is **on by default** in the APK (DuckDuckGo Lite + Wikipedia, no key); your own SearXNG/Brave/Tavily only improve it.

In **Settings** you can also add the **Google API** (official free
tier) as fallback with its AI Studio key and model
(`gemini-3.1-flash-lite` by default). It is only a compatibility
option: **OpenRouter stays the recommended preset**. One key/account, no rotation or
quota evasion.

## Voice, OCR and savings on the phone

Buttons **🎙 Hablar** (system dictation, on-device when the phone offers it), **🔊 Escuchar** (local speech), **📷 Leer foto** (on-device Tesseract OCR when its payload is bundled at the stable release; without the engine it is declared and the photo never leaves the phone) and **Ahorro 14 días** (real ledger measurement). Design, honest limits and why not ML Kit in this build: [voz-ocr-android.en.md](voz-ocr-android.en.md) · [medicion-ahorro.en.md](medicion-ahorro.en.md).

## Wired to Termux

The APK also uses Termux:API through the official RUN_COMMAND bridge (📱 Termux panel with traffic lights, brakes and panic mode) and grabs your Termux configuration automatically when you grant the permission, proven on the owner's OPPO Reno7 (0.43, 2026-12-21: "it worked"): [apk-termux.en.md](apk-termux.en.md).

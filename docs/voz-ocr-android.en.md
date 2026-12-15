# Native voice and OCR on Android, without inflating tokens

[Español](voz-ocr-android.md) · [English](voz-ocr-android.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

The APK gains two buttons that work **on the phone** and never
touch the model API: **🎙 Hablar** (dictation) and **📷 Leer foto**
(OCR), plus **🔊 Escuchar** (the answer read aloud) and **Ahorro
14 días** (the [real measurement](medicion-ahorro.en.md)). The
design rule is the usual one: frequent things at 0 tokens, and no
sending audio or photos to a model by default.

## 🎙 Hablar: system speech recognition

- Uses Android's framework `SpeechRecognizer`, no new
  dependencies. When the phone offers **on-device** recognition
  (Android 12+ with a language pack), that is used and audio never
  leaves the phone. Otherwise the phone's voice service is used
  with offline preference — on many phones that service is
  Google's and **may use the internet**; Chase declares this on
  screen the first time instead of promising offline behavior it
  does not control.
- Either way it **costs no Chase tokens**, no audio file is stored,
  and the microphone permission is asked only when the button is
  tapped. No wake word, no background listening: Android does not
  allow it for an app like this and Chase does not pretend
  otherwise.
- The transcript enters the **same natural flow as typed text**:
  deterministic router first. Spoken "what time is it?" costs
  0 tokens; "remind me tomorrow at 7…" sets the reminder at
  0 tokens; only an open question reaches the model, under the
  same budget and ledger as always.
- Honest limits: quality and offline language depend on the phone
  and OEM; with no voice service or no Spanish pack, Chase says so
  plainly and asks you to type. Telegram/WhatsApp voice notes still
  exist (API STT transcription, billed per minute and declared);
  APK dictation is the free path when the phone is in your hand.

## 🔊 Escuchar: local speech

Framework `TextToSpeech`, fully local, 0 tokens. Reads the last
answer cleaned of markdown, links and emoji (which engines spell
out), capped at 1500 characters with an honest "the rest is on
screen" when trimmed. Tap again to stop. The concrete voice
depends on the engine installed on the phone.

## 📷 Leer foto: on-device OCR (Tesseract)

- The photo arrives via the system picker or by sharing it to
  Chase from gallery/camera (no camera permission). It is decoded
  downscaled (max 2048 px), EXIF-straightened and grayscaled, all
  locally. **The photo never leaves the phone by default.**
- The engine is **Tesseract 5 in Spanish** (Tesseract4Android,
  Apache 2.0), loaded by reflection only when its AAR is bundled
  in the APK (`android/vendor/`, coordinates and SHA-256 in
  `android/vendor/README.md`). Android's framework has no general
  OCR and Chase's build is dependency-free (javac + d8, no
  Gradle), so the engine is added deliberately at the stable
  release: a single resource-free AAR, ~7.5 MB of arm64 libraries
  + ~2.3 MB Spanish model (`spa.traineddata`, tessdata_fast).
  Without that payload, the button declares up front that this
  build has no OCR engine and that the photo was sent nowhere; it
  never fakes reading it or silently sends it to a vision model.
- Extracted text is shown **for owner confirmation**, with
  Tesseract's mean confidence when available, editable, with free
  default actions: **Save note (0 tokens)** — enters as the
  deterministic "anota que…" — or **Copy**. **Ask** only prefills
  the input box: spending model tokens on the OCR is your explicit
  decision when you send, never automatic. Cap of 6000 extracted
  characters, declared when trimmed.
- Honest limits: Tesseract reads printed Spanish well on sharp,
  straight photos; it does poorly on handwriting, blur, glare or
  skewed receipts, and takes seconds (not milliseconds). That is
  why human confirmation comes before any action.

### Why not ML Kit (evaluated with data)

ML Kit Text Recognition (bundled variant, model inside the APK, no
per-call cost) reads better and faster, but its real dependency
tree — verified in Google Maven POMs on 2026-12-15 — is **67
artifacts** with resources and manifest merging: that requires
Gradle/Android Gradle Plugin. Hand-wiring it into the javac+d8
build would be fragile and dishonest to maintain. If the build
ever migrates to Gradle, ML Kit
(`com.google.mlkit:text-recognition:16.0.1`) is the documented
alternative, under Google's proprietary terms; meanwhile Apache
2.0 Tesseract fits the current build and the house license. The
`NativeOcr` interface isolates the engine: the rest of the app
does not change if the engine does.

## What it does not do (on purpose)

- No background listening, no wake word.
- No uploading photos or audio to any model by default; the only
  spending path is you sending a question, recorded in the ledger.
- No runtime downloads of engines or models: what is not in the
  APK is declared absent.
- No promise of handwriting OCR or perfect dictation: confidence,
  echo and confirmation are there so you can correct it.

## Verification

- Pure logic (transcript cleaning, TTS text, OCR caps and note
  command) with dependency-free tests:
  `android/test/cloud/lucasmateo/chase/PureLogicTest.java`
  (javac + java, see the file header).
- All Android Java compiles against platform 35 `android.jar`. The
  Tesseract API used was verified against the real 4.9.0 AAR
  (`javap` on `TessBaseAPI`).
- Since v0.9.0 the OCR payload ships inside the stable-release
  APK: the release workflow downloads it from the pinned
  coordinates and verifies its SHA-256 before building
  (`android/vendor/README.md`). The real-phone test (dictation,
  TTS, receipt OCR) remains the owner's: until that test, quality
  on his device is not announced as done.

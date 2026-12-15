# Vendor libraries / Librerías vendorizadas

Default builds bundle **nothing** from here and stay dependency-free.
The only sanctioned vendor payload is the on-device OCR engine,
added deliberately at a stable release: the release workflow
(`.github/workflows/release.yml`, stable tags only) downloads it
from the pinned coordinates below and verifies SHA-256 before
building, failing loud on mismatch. Never downloaded at runtime,
never fetched by default/local builds:

La compilación por defecto no empaqueta **nada** de aquí. El único
payload vendorizado sancionado es el motor OCR en el teléfono, que se
agrega a propósito en una versión estable: el workflow de release
(`.github/workflows/release.yml`, solo tags estables) lo descarga
de las coordenadas fijadas abajo y verifica su SHA-256 antes de
compilar, fallando en voz alta si no coincide. Nunca se descarga
en ejecución ni en compilaciones por defecto/locales:

1. `tesseract4android-4.9.0.aar` (Tesseract4Android, Apache 2.0)
   from JitPack:
   `https://jitpack.io/cz/adaptech/tesseract4android/tesseract4android/4.9.0/tesseract4android-4.9.0.aar`
   SHA-256 (verified 2026-12-15):
   `bce5d6413a1a5ae3d7240033fbbc851ba3217d0a08d9769400e17a077f42cb2a`
   Place it in this directory (`android/vendor/`).
2. `spa.traineddata` (Spanish model, tessdata_fast, Apache 2.0):
   `https://raw.githubusercontent.com/tesseract-ocr/tessdata_fast/main/spa.traineddata`
   SHA-256 (verified 2026-12-15; upstream main moves, a different
   hash means re-verify before shipping):
   `6f2e04d02774a18f01bed44b1111f2cd7f3ba7ac9dc4373cd3f898a40ea6b464`
   Place it in `android/app/src/main/assets/tessdata/`.

Then `bash android/build-apk.sh` dexes the AAR's `classes.jar`,
ships only its `jni/arm64-v8a/*.so` (~7.5 MB) and the traineddata
asset (~2.3 MB). Without these files the APK builds exactly as
before and the OCR button declares honestly that this build has no
OCR engine. Design and limits: `docs/voz-ocr-android.md`.

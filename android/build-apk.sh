#!/usr/bin/env bash
# Build the native Chase Android APK without Gradle:
#   Go binary (android/arm64) embedded as
#   libchase.so, Java UI compiled with javac, dexed with d8,
#   packaged with aapt2, zipaligned and signed with apksigner.
#
# Requirements: Go, JDK 17+, Android SDK (platform 35, build-tools
# 35) in $ANDROID_SDK_ROOT or /opt/android-sdk.
# Output: android/dist/Chase.apk (+ .sha256). Signing key: a local
# debug keystore is generated if CHASE_KEYSTORE is not set; for a
# Play release, sign with the owner's keystore instead:
#   CHASE_KEYSTORE=... CHASE_KEYSTORE_PASS=... CHASE_KEY_ALIAS=...
set -euo pipefail
cd "$(dirname "$0")/.."
ROOT="$PWD"
SDK="${ANDROID_SDK_ROOT:-${ANDROID_HOME:-/opt/android-sdk}}"
BT="$SDK/build-tools/35.0.0"
PLATFORM="$SDK/platforms/android-35/android.jar"
VERSION="${CHASE_VERSION:-0.13.0}"
# versionCode grows with the release version (0.13.0 -> 1300) so
# Android accepts each stable APK as an update over the previous one.
IFS=. read -r _MAJOR _MINOR _PATCH <<<"$VERSION"
CODE="${CHASE_VERSION_CODE:-$((10#${_MAJOR:-0} * 10000 + 10#${_MINOR:-0} * 100 + 10#${_PATCH:-0}))}"
OUT="$ROOT/android/dist"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
mkdir -p "$OUT"

echo "== Chase Go binaries for Android =="
mkdir -p "$WORK/lib/arm64-v8a"
CGO_ENABLED=0 GOOS=android GOARCH=arm64 go build -trimpath -ldflags="-s -w -X github.com/iglm/chase/internal/buildinfo.Version=$VERSION" \
  -o "$WORK/lib/arm64-v8a/libchase.so" ./cmd/chase
# android/amd64 needs cgo/NDK; real phones are arm64, so the APK
# ships arm64-v8a only (documented in docs/android.md).

echo "== Resources =="
"$BT/aapt2" compile --dir android/app/src/main/res -o "$WORK/res.zip"
"$BT/aapt2" link -o "$WORK/base.apk" -I "$PLATFORM" \
  --manifest android/app/src/main/AndroidManifest.xml \
  --version-code "$CODE" --version-name "$VERSION" \
  --min-sdk-version 26 --target-sdk-version 35 \
  "$WORK/res.zip"

echo "== Java + dex =="
mkdir -p "$WORK/classes"
find android/app/src/main/java -name '*.java' > "$WORK/sources.txt"
javac -encoding UTF-8 -source 17 -target 17 -cp "$PLATFORM" -d "$WORK/classes" @"$WORK/sources.txt"

# Optional vendor libraries (android/vendor/*.aar|*.jar): the only
# sanctioned way to bundle the Tesseract OCR engine (see
# docs/voz-ocr-android.md for exact coordinates and the Spanish
# traineddata asset). Default build has none and stays
# dependency-free; NativeOcr then declares honestly that this
# build has no OCR engine. When present, each AAR's classes.jar
# joins the dex, its jni/arm64-v8a/*.so join lib/, and its
# assets/ join the APK assets. AAR resources (res/) are NOT
# merged: Tesseract4Android needs none; if a future vendor lib
# needs resources, that is a deliberate build change, not a
# silent one.
VENDOR_JARS=()
if [ -d android/vendor ]; then
  for aar in android/vendor/*.aar; do
    [ -e "$aar" ] || continue
    echo "== Vendor AAR: $aar =="
    vdir="$WORK/vendor-$(basename "$aar" .aar)"
    mkdir -p "$vdir"
    (cd "$vdir" && unzip -q -o "$ROOT/$aar")
    [ -f "$vdir/classes.jar" ] && VENDOR_JARS+=("$vdir/classes.jar")
    if [ -d "$vdir/jni/arm64-v8a" ]; then
      mkdir -p "$WORK/lib/arm64-v8a"
      cp "$vdir"/jni/arm64-v8a/*.so "$WORK/lib/arm64-v8a/" 2>/dev/null || true
    fi
    if [ -d "$vdir/assets" ]; then
      mkdir -p "$WORK/vendor-assets"
      cp -r "$vdir/assets/." "$WORK/vendor-assets/"
    fi
  done
  for jar in android/vendor/*.jar; do
    [ -e "$jar" ] || continue
    echo "== Vendor JAR: $jar =="
    VENDOR_JARS+=("$ROOT/$jar")
  done
fi
"$BT/d8" --lib "$PLATFORM" --min-api 26 --output "$WORK" \
  $(find "$WORK/classes" -name '*.class') "${VENDOR_JARS[@]}"

echo "== Package =="
cp "$WORK/base.apk" "$WORK/chase-unsigned.apk"
cd "$WORK"
mkdir -p assets
cp -r "$ROOT/android/app/src/main/assets/cerebro" assets/
# OCR Spanish model, when the owner vendored it (docs/voz-ocr-android.md).
[ -d "$ROOT/android/app/src/main/assets/tessdata" ] && cp -r "$ROOT/android/app/src/main/assets/tessdata" assets/
[ -d "$WORK/vendor-assets" ] && cp -r "$WORK/vendor-assets/." assets/
zip -q -r chase-unsigned.apk classes.dex assets lib
"$BT/zipalign" -f 4 chase-unsigned.apk chase-aligned.apk

KEYSTORE="${CHASE_KEYSTORE:-$OUT/chase-debug.keystore}"
if [ ! -f "$KEYSTORE" ]; then
  keytool -genkeypair -keystore "$KEYSTORE" -storepass android -keypass android \
    -alias chase -keyalg RSA -keysize 2048 -validity 10000 \
    -dname "CN=Chase, O=Lucas Mateo Tabares Franco, C=CO" >/dev/null 2>&1
fi
"$BT/apksigner" sign --ks "$KEYSTORE" \
  --ks-pass "pass:${CHASE_KEYSTORE_PASS:-android}" \
  --ks-key-alias "${CHASE_KEY_ALIAS:-chase}" \
  --out "$OUT/Chase.apk" chase-aligned.apk
"$BT/apksigner" verify --verbose "$OUT/Chase.apk"
(cd "$OUT" && sha256sum Chase.apk > Chase.apk.sha256)
ls -la "$OUT/Chase.apk"
cat "$OUT/Chase.apk.sha256"

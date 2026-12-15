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
VERSION="${CHASE_VERSION:-0.7.0}"
CODE="${CHASE_VERSION_CODE:-9}"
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
javac -source 17 -target 17 -cp "$PLATFORM" -d "$WORK/classes" @"$WORK/sources.txt"
"$BT/d8" --lib "$PLATFORM" --min-api 26 --output "$WORK" \
  $(find "$WORK/classes" -name '*.class')

echo "== Package =="
cp "$WORK/base.apk" "$WORK/chase-unsigned.apk"
cd "$WORK"
mkdir -p assets
cp -r "$ROOT/android/app/src/main/assets/cerebro" assets/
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

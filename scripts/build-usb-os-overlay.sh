#!/bin/sh
# Build chaseusb.apkovl.tar.gz for Alpine diskless boot.
# Usage: build-usb-os-overlay.sh /path/to/chase-linux-amd64 [output]
set -eu
BIN=${1:?usage: build-usb-os-overlay.sh /path/to/chase-linux-amd64 [output]}
OUT=${2:-chaseusb.apkovl.tar.gz}
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
STAGE=$(mktemp -d)
trap 'rm -rf "$STAGE"' EXIT INT TERM
cp -a "$ROOT/portable-os/rootfs/." "$STAGE/"
mkdir -p "$STAGE/usr/local/bin" "$STAGE/usr/local/share/chase"
install -m 0755 "$BIN" "$STAGE/usr/local/bin/chase"
# TLS roots for model/API calls in a minimal Alpine rootfs, when available.
for ca in /etc/ssl/certs/ca-certificates.crt /etc/pki/tls/certs/ca-bundle.crt; do
  if [ -f "$ca" ]; then
    install -m 0644 "$ca" "$STAGE/usr/local/share/chase/ca-certificates.crt"
    break
  fi
done
find "$STAGE" -type d -exec chmod 0755 {} +
find "$STAGE" -type f -exec chmod 0644 {} +
chmod 0755 "$STAGE/usr/local/bin/chase" "$STAGE/usr/local/bin/chase-usb-init" "$STAGE/usr/local/bin/chase-usb-console" "$STAGE/etc/local.d/chase-usb.start"
# Deterministic tar where GNU tar is available; plain tar fallback elsewhere.
if tar --version >/dev/null 2>&1; then
  (cd "$STAGE" && tar --sort=name --owner=0 --group=0 --numeric-owner -cf - .) | gzip -n > "$OUT"
else
  (cd "$STAGE" && tar -cf - .) | gzip -n > "$OUT"
fi
printf '%s\n' "$OUT"

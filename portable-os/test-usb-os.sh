#!/bin/sh
set -eu
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT INT TERM
mkdir -p "$TMP/data/config" "$TMP/data/cerebro"
printf '%s\n' 'CHASE_LANG=es' > "$TMP/data/config/chase.env"
cat > "$TMP/fake-chase" <<'FAKE'
#!/bin/sh
printf 'ARGS=%s\nDATA=%s\nROLE=%s\nKIND=%s\n' "$*" "$CHASE_PORTABLE_DIR" "$CHASE_TELEGRAM_ROLE" "$CHASE_INSTANCE_KIND"
FAKE
chmod +x "$TMP/fake-chase" "$ROOT/portable-os/rootfs/usr/local/bin/chase-usb-init"
out=$(CHASE_USB_DATA="$TMP/data" CHASE_BIN="$TMP/fake-chase" "$ROOT/portable-os/rootfs/usr/local/bin/chase-usb-init" chat)
printf '%s\n' "$out" | grep -q 'ROLE=standby'
printf '%s\n' "$out" | grep -q 'KIND=usb-os'
out=$(CHASE_USB_DATA="$TMP/data" CHASE_BIN="$TMP/fake-chase" "$ROOT/portable-os/rootfs/usr/local/bin/chase-usb-init" telegram)
printf '%s\n' "$out" | grep -q 'ARGS=-telegram'
printf '%s\n' "$out" | grep -q 'ROLE=active'
CHASE_USB_DATA="$TMP/data" CHASE_USB_DRY_RUN=1 "$ROOT/portable-os/rootfs/usr/local/bin/chase-usb-init" desktop | grep -q 'MODE=desktop'
sh "$ROOT/scripts/build-usb-os-overlay.sh" "$TMP/fake-chase" "$TMP/chaseusb.apkovl.tar.gz" >/dev/null
tar -tzf "$TMP/chaseusb.apkovl.tar.gz" | grep -q './usr/local/bin/chase$'
tar -tzf "$TMP/chaseusb.apkovl.tar.gz" | grep -q './etc/inittab$'
tar -tzf "$TMP/chaseusb.apkovl.tar.gz" | grep -q './etc/runlevels/default/local$'
echo "usb-os tests ok"

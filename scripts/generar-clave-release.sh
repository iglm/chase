#!/bin/sh
# Genera un par de claves Ed25519 OFFLINE para firmar SHA256SUMS.txt
# de las releases de Chase (internal/updater/firma.go).
#
# La clave PRIVADA nunca entra al repo: guárdala en un gestor seguro
# y como secreto de GitHub Actions: CHASE_RELEASE_SIGNING_KEY.
# La clave PÚBLICA (64 hex) se embebe en releasePubKeyHex en
# internal/updater/firma.go.
set -eu

OUT_DIR="${1:-./chase-signing-key}"
if [ -e "$OUT_DIR" ]; then
  echo "ERROR: $OUT_DIR ya existe; no sobrescribo claves." >&2
  exit 1
fi
mkdir -p "$OUT_DIR"
chmod 700 "$OUT_DIR"
openssl genpkey -algorithm ED25519 -out "$OUT_DIR/private.pem"
chmod 600 "$OUT_DIR/private.pem"
openssl pkey -in "$OUT_DIR/private.pem" -pubout -out "$OUT_DIR/public.pem"
# Extraer los 32 bytes crudos de la clave pública (últimos 32 bytes DER) en hex:
openssl pkey -in "$OUT_DIR/private.pem" -pubout -outform DER | tail -c 32 | od -An -tx1 | tr -d ' \n' > "$OUT_DIR/public.hex"
echo "" >> "$OUT_DIR/public.hex"
echo "Claves creadas en $OUT_DIR (NO LAS COMMITEES):"
echo "  - private.pem  -> guardar como secreto CHASE_RELEASE_SIGNING_KEY en GitHub Actions + respaldo offline"
echo "  - public.hex   -> copiar en releasePubKeyHex en internal/updater/firma.go"

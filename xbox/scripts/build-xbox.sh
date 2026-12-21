#!/usr/bin/env bash
# Construye y firma Chase Xbox desde Linux, sin Windows ni Visual Studio.
# Requiere: pip install 'openappx[sign]'
set -euo pipefail
cd "$(dirname "$0")/.."
VERSION="0.38.0.0"
mkdir -p dist private
if [ ! -f private/chase-xbox-dev.pfx ]; then
  openappx sign --make-test-cert 'CN=LucasMateoTabaresFranco' \
    --cert-out private/chase-xbox-dev
fi
openappx validate --root layout
openappx pack --root layout --out "dist/ChaseXbox-${VERSION}-x64-unsigned.msix"
openappx sign --package "dist/ChaseXbox-${VERSION}-x64-unsigned.msix" \
  --pfx private/chase-xbox-dev.pfx \
  --out "dist/ChaseXbox-${VERSION}-x64.msix"
rm -f "dist/ChaseXbox-${VERSION}-x64-unsigned.msix"
cp private/chase-xbox-dev.cer dist/ChaseXbox-dev.cer
openappx inspect --package "dist/ChaseXbox-${VERSION}-x64.msix"
sha256sum dist/*

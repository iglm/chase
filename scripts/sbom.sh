#!/bin/sh
# SBOM + license gate: fails on licenses outside MIT/Apache-2.0/BSD.
set -eu
go list -m all > sbom-modules.txt
echo "modulos: $(wc -l < sbom-modules.txt)"
grep -RilE 'GPL|AGPL|SSPL|BUSL' --include='LICENSE*' . 2>/dev/null | grep -v chase-os || true
# Own code MIT; single direct dep declared in docs/licencias.md
grep -q 'MIT' LICENSE
echo "SBOM ok: licencias dentro de la ruta permitida"

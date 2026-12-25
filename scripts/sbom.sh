#!/bin/sh
# SBOM + license gate: fails on copyleft licenses outside MIT/Apache-2.0/BSD
# and emits a minimal CycloneDX 1.5 JSON SBOM alongside sbom-modules.txt.
set -eu
go list -m all > sbom-modules.txt
echo "modulos: $(wc -l < sbom-modules.txt)"

python3 - <<'PYEOF'
import datetime, json

components = []
with open("sbom-modules.txt", encoding="utf-8") as f:
    lines = [l.strip() for l in f if l.strip()]

for i, line in enumerate(lines):
    if i == 0:
        continue
    parts = line.split()
    name = parts[0]
    ver = parts[1] if len(parts) > 1 else ""
    components.append({
        "type": "library",
        "name": name,
        "version": ver,
        "purl": f"pkg:golang/{name}@{ver}" if ver else f"pkg:golang/{name}",
    })

doc = {
    "bomFormat": "CycloneDX",
    "specVersion": "1.5",
    "version": 1,
    "metadata": {
        "timestamp": datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
        "component": {"type": "application", "name": "github.com/iglm/chase"},
    },
    "components": components,
}
with open("sbom-cyclonedx.json", "w", encoding="utf-8") as f:
    json.dump(doc, f, indent=2)
    f.write("\n")
PYEOF

BAD="$(grep -RilE '\b(GPL|AGPL|SSPL|BUSL)\b' --include='LICENSE*' . 2>/dev/null | grep -v 'chase-os' || true)"
if [ -n "$BAD" ]; then
  echo "ERROR: licencia copyleft detectada fuera de la ruta permitida:" >&2
  echo "$BAD" >&2
  exit 1
fi

grep -q 'MIT' LICENSE
echo "SBOM ok: CycloneDX generado y licencias dentro de la ruta permitida"

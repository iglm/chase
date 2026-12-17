#!/usr/bin/env python3
"""Verifica la integracion de los 11 paquetes Go de fortalecimiento de Chase.

Uso:
    python3 verificar-integracion-chase.py [ruta-al-repo]

Comprueba, sin modificar nada:
  1. Que esten los 11 paquetes en internal/<paquete>/, cada uno con codigo
     y al menos un archivo _test.go.
  2. Que ningun paquete importe dependencias externas (solo biblioteca
     estandar y el propio modulo github.com/iglm/chase).
  3. Si Go esta en el PATH: go vet ./internal/... y go test ./internal/...

Codigo de salida: 0 = todo presente y en verde; 1 = faltan paquetes o hay
imports externos; 2 = go vet o go test fallaron.
"""
import re
import shutil
import subprocess
import sys
from pathlib import Path

PAQUETES = [
    "toolcontract", "router2", "taskstate", "verifier", "decimalx",
    "budget", "fieldgeo", "policy", "filetx", "ingest", "colombia",
]
MODULO = "github.com/iglm/chase"
IMPORT_RE = re.compile(r'^\s*(?:[\w.]+\s+)?"([^"]+)"', re.M)


def imports_externos(archivo: Path):
    externos = []
    texto = archivo.read_text(encoding="utf-8", errors="replace")
    for bloque in re.findall(r"import\s*\((.*?)\)", texto, re.S):
        for ruta in IMPORT_RE.findall(bloque):
            if "." in ruta.split("/")[0] and not ruta.startswith(MODULO):
                externos.append(ruta)
    for ruta in re.findall(r'^import\s+(?:[\w.]+\s+)?"([^"]+)"', texto, re.M):
        if "." in ruta.split("/")[0] and not ruta.startswith(MODULO):
            externos.append(ruta)
    return externos


def main() -> int:
    raiz = Path(sys.argv[1] if len(sys.argv) > 1 else ".").resolve()
    internal = raiz / "internal"
    print(f"Repo: {raiz}")
    faltantes, sin_pruebas, externos = [], [], []
    for nombre in PAQUETES:
        carpeta = internal / nombre
        fuentes = sorted(carpeta.glob("*.go")) if carpeta.is_dir() else []
        codigo = [f for f in fuentes if not f.name.endswith("_test.go")]
        pruebas = [f for f in fuentes if f.name.endswith("_test.go")]
        if not codigo:
            faltantes.append(nombre)
            print(f"  FALTA   internal/{nombre}/")
            continue
        estado = "OK     " if pruebas else "SIN TEST"
        if not pruebas:
            sin_pruebas.append(nombre)
        print(f"  {estado} internal/{nombre}/  ({len(codigo)} archivo(s), {len(pruebas)} de prueba)")
        for f in fuentes:
            for ruta in imports_externos(f):
                externos.append(f"{nombre}/{f.name}: {ruta}")
    print(f"\nPaquetes presentes: {len(PAQUETES) - len(faltantes)}/{len(PAQUETES)}")
    if faltantes:
        print("Faltan por copiar:", ", ".join(faltantes))
    if sin_pruebas:
        print("Sin archivo de pruebas:", ", ".join(sin_pruebas))
    if externos:
        print("Imports externos (debe ser solo stdlib):")
        for e in externos:
            print("  ", e)
    else:
        print("Imports: solo biblioteca estandar y el propio modulo.")

    if faltantes or sin_pruebas or externos:
        print("\nResultado: integracion incompleta; no se corrieron vet/test.")
        return 1

    if not shutil.which("go"):
        print("\nGo no esta en el PATH: estructura e imports OK, vet/test NO corridos.")
        return 0
    for cmd in (["go", "vet", "./internal/..."],
                ["go", "test", "./internal/...", "-count=1"]):
        print(f"\n$ {' '.join(cmd)}")
        r = subprocess.run(cmd, cwd=raiz)
        if r.returncode != 0:
            print(f"Resultado: {' '.join(cmd[:2])} fallo (codigo {r.returncode}).")
            return 2
    print("\nResultado: 11/11 paquetes, vet limpio y pruebas en verde.")
    return 0


if __name__ == "__main__":
    sys.exit(main())

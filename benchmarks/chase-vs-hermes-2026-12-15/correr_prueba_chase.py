#!/usr/bin/env python3
"""Prueba comparativa Chase vs Hermes — lado Chase.

Offline tool-first: cada corrida va en `unshare -rn` (namespace de red
vacío: sin internet de verdad), con `env -i` (sin claves de modelo,
sin GemBridge) y CHASE_WEB_DEFAULT_SEARCH=off. Modelo frontera: cero
llamadas; la tarea abierta solo se mide con -dry (prompt empacado y
estimación) y sin modelo configurado (fallback honesto).

Mide por corrida: ruta y tokens que Chase reporta en stderr
([ruta X · A+B tokens]), delta de líneas/tokens del ledger JSONL,
exit code y tiempo de pared. 3 repeticiones por tarea; la 1ª de
carpeta/PDF puede incluir indexación en frío.
"""
import json, os, re, statistics, subprocess, sys, time
from pathlib import Path

BASE = Path(__file__).resolve().parent
BIN = BASE / "chase-bin"
FIX = BASE / "fixtures"
CEREBRO = FIX / "cerebro"
LEDGER = BASE / "ledger-prueba.jsonl"
HOME_FIX = BASE / "home-fixture"

def write(p: Path, text: str):
    p.parent.mkdir(parents=True, exist_ok=True)
    p.write_text(text, encoding="utf-8")

def make_pdf(path: Path):
    # PDF mínimo de 2 páginas, texto sin comprimir, generado a mano.
    pages = [
        "Guia de manejo de la broca del cafe. La broca (Hypothenemus hampei) "
        "perfora el grano y reduce el rendimiento. El control cultural recoge "
        "los granos caidos y el repase baja la infestacion por debajo del 2 por ciento.",
        "La roya del cafe (Hemileia vastatrix) produce manchas amarillas en el "
        "enves de la hoja. La renovacion con variedades resistentes y la "
        "fertilizacion oportuna reducen el dano de la roya en el cafetal.",
    ]
    objs = []
    def obj(body: bytes) -> int:
        objs.append(body); return len(objs)
    font = obj(b"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")
    page_ids = []
    for text in pages:
        lines, cur = [], ""
        for w in text.split():
            if len(cur) + len(w) > 78:
                lines.append(cur); cur = w
            else:
                cur = (cur + " " + w).strip()
        if cur: lines.append(cur)
        stream = "BT /F1 11 Tf 56 760 Td 14 TL " + " ".join(
            f"({l.replace('(', '').replace(')', '')}) Tj T*" for l in lines) + " ET"
        content = obj(f"<< /Length {len(stream)} >>\nstream\n{stream}\nendstream".encode())
        page_ids.append((content, None))
    pages_id_placeholder = len(objs) + len(page_ids) + 1
    real_page_ids = []
    for content, _ in page_ids:
        pid = obj(f"<< /Type /Page /Parent {pages_id_placeholder} 0 R /MediaBox [0 0 612 792] "
                  f"/Contents {content} 0 R /Resources << /Font << /F1 {font} 0 R >> >> >>".encode())
        real_page_ids.append(pid)
    pages_id = obj(f"<< /Type /Pages /Kids [{' '.join(f'{i} 0 R' for i in real_page_ids)}] "
                   f"/Count {len(real_page_ids)} >>".encode())
    assert pages_id == pages_id_placeholder, (pages_id, pages_id_placeholder)
    catalog = obj(f"<< /Type /Catalog /Pages {pages_id} 0 R >>".encode())
    out = bytearray(b"%PDF-1.4\n")
    offsets = []
    for i, body in enumerate(objs, 1):
        offsets.append(len(out))
        out += f"{i} 0 obj\n".encode() + body + b"\nendobj\n"
    xref = len(out)
    out += f"xref\n0 {len(objs)+1}\n0000000000 65535 f \n".encode()
    for off in offsets:
        out += f"{off:010d} 00000 n \n".encode()
    out += (f"trailer\n<< /Size {len(objs)+1} /Root {catalog} 0 R >>\n"
            f"startxref\n{xref}\n%%EOF\n").encode()
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_bytes(bytes(out))

def fixtures():
    write(CEREBRO / "MEMORY.md",
          "# MEMORY.md — índice (fixture de prueba)\n\n"
          "- Identidad del autor: ver `memory/topics/identidad.md`.\n"
          "- Presupuesto de tokens: ver `memory/topics/presupuesto.md`.\n")
    write(CEREBRO / "memory/topics/identidad.md",
          "# Identidad\n\n"
          "Lucas Mateo Tabares Franco es ingeniero agrónomo y autor de libros "
          "técnicos sobre café, publicados con su nombre completo. Trabaja como "
          "extensionista cafetero en Sevilla, Valle del Cauca, Colombia.\n")
    write(CEREBRO / "memory/topics/presupuesto.md",
          "# Presupuesto\n\nEl agente liviano responde lo frecuente con "
          "herramientas locales a 0 tokens y solo llama al modelo en "
          "preguntas abiertas, con tope por turno y por día.\n")
    write(FIX / "cosecha.csv",
          "vereda,kilos,cargas\n"
          "El Venado,1250,10\nEl Venado,750,6\nPalmichal,1000,8\n"
          "Palmichal,500,4\nMorroazul,625,5\n")
    carpeta = FIX / "carpeta"
    write(carpeta / "broca.md",
          "# Manejo de la broca\n\nLa broca del café se controla con repase, "
          "cosecha oportuna y recolección de granos caídos. La infestación "
          "meta es menor al 2 % en campo.\n")
    write(carpeta / "roya.txt",
          "Roya del cafe: manchas amarillas en el enves de la hoja. "
          "Variedades resistentes y fertilizacion oportuna reducen el dano.\n")
    write(carpeta / "notas-cosecha.md",
          "# Notas de cosecha\n\nSe recogieron 35 cargas en la semana. "
          "El factor de rendimiento fue 92. La humedad del pergamino seco "
          "quedó en 11 %.\n")
    make_pdf(FIX / "guia.pdf")
    HOME_FIX.mkdir(parents=True, exist_ok=True)

TASKS = [
    ("T01-conversion-cargas", "cuántos kg son 7,5 cargas de café",
     ["937"], "7,5 × 125 kg = 937,5 kg"),
    ("T02-calculo", "cuánto es (1250+340)*12/100",
     ["190"], "(1250+340)*12/100 = 190,8"),
    ("T03-identidad-memoria-citada", "busca: Lucas Mateo Tabares Franco",
     ["Lucas Mateo Tabares Franco", "identidad"], "snippet citado de memory/topics/identidad.md"),
    ("T04-identidad-factual-offline", "¿quién es Lucas Mateo Tabares Franco?",
     [], "sin web ni modelo: fallback honesto o memoria citada, 0 tokens, sin inventar"),
    ("T05-carpeta-resumen-busqueda", f"resume la carpeta {FIX}/carpeta y busca broca",
     ["broca"], "ficha de biblioteca + hits citados de broca"),
    ("T06-csv-suma-por-vereda", f"suma kilos por vereda en {FIX}/cosecha.csv",
     ["2000", "1500", "625"], "El Venado 2000, Palmichal 1500, Morroazul 625"),
    ("T07-pdf-resumen-busqueda", f"resume {FIX}/guia.pdf y busca broca",
     ["broca"], "ficha del PDF + cita de página con broca"),
    ("T08-pregunta-abierta-sin-modelo",
     "¿qué opinas de renovar el cafetal este año y por qué?",
     [], "sin modelo: respuesta honesta 0 tokens, no inventa síntesis"),
]

ROUTE_RE = re.compile(r"\[ruta (\S+) · (\d+)\+(\d+) tokens\]")
DRY_RE = re.compile(r"\[dry · ~(\d+) tokens de entrada · (\d+) fragmentos\]")

def ledger_stats():
    if not LEDGER.exists():
        return 0, 0
    lines = [l for l in LEDGER.read_text(encoding="utf-8").splitlines() if l.strip()]
    toks = 0
    for l in lines:
        e = json.loads(l); toks += e.get("input_tokens", 0) + e.get("output_tokens", 0)
    return len(lines), toks

def run_once(prompt: str, dry=False):
    before = ledger_stats()
    cmd = ["unshare", "-rn", "env", "-i",
           f"HOME={HOME_FIX}", "PATH=/usr/bin:/bin",
           "CHASE_WEB_DEFAULT_SEARCH=off", "CHASE_TZ=America/Bogota",
           str(BIN), "-cerebro", str(CEREBRO), "-ledger", str(LEDGER)]
    if dry:
        cmd.append("-dry")
    cmd.append(prompt)
    t0 = time.perf_counter()
    p = subprocess.run(cmd, capture_output=True, text=True, timeout=60)
    wall = time.perf_counter() - t0
    after = ledger_stats()
    m = ROUTE_RE.search(p.stderr)
    d = DRY_RE.search(p.stderr)
    return {
        "cmd": " ".join(cmd), "exit": p.returncode, "wall_s": round(wall, 4),
        "route": m.group(1) if m else None,
        "tokens_in": int(m.group(2)) if m else None,
        "tokens_out": int(m.group(3)) if m else None,
        "dry_est_input_tokens": int(d.group(1)) if d else None,
        "dry_snippets": int(d.group(2)) if d else None,
        "ledger_delta_lines": after[0] - before[0],
        "ledger_delta_tokens": after[1] - before[1],
        "stdout": p.stdout.strip(), "stderr": p.stderr.strip(),
    }

def main():
    fixtures()
    if LEDGER.exists():
        LEDGER.unlink()
    # índice de biblioteca en frío: borrar si una corrida previa lo dejó
    idx = FIX / "carpeta/.chase-library.json"
    if idx.exists():
        idx.unlink()
    results = []
    for tid, prompt, expect, truth in TASKS:
        runs = [run_once(prompt) for _ in range(3)]
        ok = all(r["exit"] == 0 for r in runs) and all(
            all(e.lower() in r["stdout"].lower() for e in expect) for r in runs)
        results.append({"task": tid, "prompt": prompt, "ground_truth": truth,
                        "expect_substrings": expect, "check_ok": ok, "runs": runs})
        print(tid, "OK" if ok else "REVISAR",
              [(r["route"], r["tokens_in"], r["tokens_out"], r["wall_s"]) for r in runs])
    # T08b: misma pregunta abierta con -dry (prompt empacado, sin llamar modelo)
    dry = run_once(TASKS[-1][1], dry=True)
    results.append({"task": "T08b-pregunta-abierta-dry", "prompt": TASKS[-1][1] + "  [con -dry]",
                    "ground_truth": "estimación de entrada del prompt empacado bajo tope 2000/turno",
                    "expect_substrings": [], "check_ok": dry["exit"] == 0, "runs": [dry]})
    print("T08b-dry", dry["dry_est_input_tokens"], "tokens est,", dry["dry_snippets"], "fragmentos")
    out = BASE / "resultados-chase.json"
    out.write_text(json.dumps({"binary": str(BIN), "tasks": results},
                              ensure_ascii=False, indent=2), encoding="utf-8")
    print("escrito", out)
    print("ledger final:", ledger_stats(), LEDGER)

if __name__ == "__main__":
    main()

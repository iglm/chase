#!/usr/bin/env python3
"""Benchmark profesional Chase: offline, reproducible, sin claves.
Uso: CHASE_BIN=/ruta/chase python3 correr_benchmark.py [--repeticiones 3]
Cada tarea: prompt exacto en tareas*.json, verdad de terreno y substrings
esperados. Corre en unshare -rn (sin red) y env -i (sin claves).
Salida: resultados.json + resultados.csv con ruta, tokens, tiempo y acierto.
"""
import csv, glob, json, os, re, statistics, subprocess, time
from pathlib import Path
BASE=Path(__file__).resolve().parent
BIN=os.environ.get("CHASE_BIN", str(BASE/"chase-bin"))
CEREBRO=BASE.parent/"chase-vs-hermes-2026-12-15/fixtures/cerebro"
ROUTE=re.compile(r"\[ruta (\S+) · (\d+)\+(\d+) tokens\]")
def cargar():
    tareas=[]
    for f in sorted(glob.glob(str(BASE/"tareas*.json"))):
        d=json.loads(Path(f).read_text(encoding="utf-8")); tareas += d["tareas"] if isinstance(d,dict) else d
    return tareas
def correr(prompt):
    cmd=["unshare","-rn","env","-i","HOME=/tmp","PATH=/usr/bin:/bin",
         "CHASE_WEB_DEFAULT_SEARCH=off",f"CHASE_PDF_DIR={BASE.parent}/chase-vs-hermes-2026-12-15/fixtures","CHASE_TZ=America/Bogota",
         BIN,"-cerebro",str(CEREBRO),"-ledger",str(BASE/"ledger-benchmark.jsonl"),prompt]
    t0=time.perf_counter(); p=subprocess.run(cmd,capture_output=True,text=True,timeout=60)
    m=ROUTE.search(p.stderr)
    return {"exit":p.returncode,"segundos":round(time.perf_counter()-t0,4),
            "ruta":m.group(1) if m else None,
            "tokens_entrada":int(m.group(2)) if m else None,
            "tokens_salida":int(m.group(3)) if m else None,
            "respuesta":p.stdout.strip()}
def main():
    import argparse; ap=argparse.ArgumentParser(); ap.add_argument("--repeticiones",type=int,default=3); a=ap.parse_args()
    ledger=BASE/"ledger-benchmark.jsonl"
    if ledger.exists(): ledger.unlink()
    salida=[]
    for t in cargar():
        prompt=t["prompt"].replace("{FIX}",str(BASE.parent/"chase-vs-hermes-2026-12-15/fixtures"))
        corridas=[correr(prompt) for _ in range(a.repeticiones)]
        ok=all(c["exit"]==0 and all(e.lower() in c["respuesta"].lower() for e in t.get("espera",[])) for c in corridas)
        salida.append({**t,"prompt_ejecutado":prompt,"acierto":ok,"corridas":corridas,
                       "mediana_segundos":statistics.median(c["segundos"] for c in corridas)})
        print(t["id"],"OK" if ok else "FALLA",[(c["ruta"],c["tokens_entrada"],c["tokens_salida"]) for c in corridas])
    (BASE/"resultados.json").write_text(json.dumps(salida,ensure_ascii=False,indent=2),encoding="utf-8")
    with open(BASE/"resultados.csv","w",newline="",encoding="utf-8") as f:
        w=csv.writer(f); w.writerow(["id","categoria","prompt","verdad","acierto","ruta","tokens_entrada","tokens_salida","mediana_segundos"])
        for s in salida: w.writerow([s["id"],s.get("categoria",""),s["prompt"],json.dumps(s.get("verdad",""),ensure_ascii=False),s["acierto"],s["corridas"][0]["ruta"],s["corridas"][0]["tokens_entrada"],s["corridas"][0]["tokens_salida"],s["mediana_segundos"]])
    print(f"Total {len(salida)} tareas, aciertos {sum(s['acierto'] for s in salida)}, tokens {sum((c['tokens_entrada'] or 0)+(c['tokens_salida'] or 0) for s in salida for c in s['corridas'])}")
if __name__=="__main__": main()

#!/usr/bin/env python3
"""Modelo economico Chase vs Hermes — reproducible, sin dependencias salvo matplotlib (opcional).
Uso: python3 modelo.py [--supuestos supuestos.csv] [--salida resultados.csv]
Formula (por agente y escenario):
  turnos_modelo/dia = N * (1 - f0)
  costo_llamada = ((Tin*(1-h))*Pin + (Tin*h)*Pcache + Tout*Pout) / 1e6   [USD]
  costo_dia = turnos_modelo * llamadas_por_turno * costo_llamada + fijo_dia
  costo_ano = costo_dia * dias_ano
Todas las entradas viven en supuestos.csv; nada esta escondido en el codigo.
"""
import argparse, csv, json, sys
from pathlib import Path

def cargar(ruta):
    filas = []
    with open(ruta, newline="", encoding="utf-8") as f:
        for r in csv.DictReader(f):
            if not r.get("escenario") or r["escenario"].startswith("#"):
                continue
            filas.append(r)
    return filas

def num(r, k, defecto=0.0):
    v = (r.get(k) or "").strip()
    return float(v) if v else defecto

def calcular(r):
    N, f0 = num(r, "turnos_dia"), num(r, "fraccion_cero_tokens")
    llamadas = num(r, "llamadas_por_turno_modelo", 1)
    tin, tout, h = num(r, "tokens_entrada_llamada"), num(r, "tokens_salida_llamada"), num(r, "fraccion_cache")
    pin, pcache, pout = num(r, "precio_entrada_usd_mtok"), num(r, "precio_cache_usd_mtok"), num(r, "precio_salida_usd_mtok")
    fijo, dias, fx = num(r, "costo_fijo_dia_usd"), num(r, "dias_ano", 365), num(r, "cop_por_usd", 0)
    costo_llamada = (tin * (1 - h) * pin + tin * h * pcache + tout * pout) / 1e6
    turnos_modelo = N * (1 - f0)
    dia = turnos_modelo * llamadas * costo_llamada + fijo
    return {
        "escenario": r["escenario"], "agente": r.get("agente", ""), "modelo_precio": r.get("modelo_precio", ""),
        "turnos_modelo_dia": round(turnos_modelo, 2),
        "tokens_dia": round(turnos_modelo * llamadas * (tin + tout)),
        "costo_llamada_usd": round(costo_llamada, 6),
        "costo_dia_usd": round(dia, 4), "costo_mes_usd": round(dia * 365 / 12, 2),
        "costo_ano_usd": round(dia * dias, 2),
        "costo_ano_cop": round(dia * dias * fx) if fx else "",
        "costo_por_turno_usd": round(dia / N, 6) if N else "",
    }

def sensibilidad(base, param, valores):
    """Varia un parametro de la fila base y devuelve costo_ano por valor."""
    salida = []
    for v in valores:
        copia = dict(base); copia[param] = str(v)
        salida.append((v, calcular(copia)["costo_ano_usd"]))
    return salida

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--supuestos", default=str(Path(__file__).parent / "supuestos.csv"))
    ap.add_argument("--salida", default=str(Path(__file__).parent / "resultados.csv"))
    ap.add_argument("--graficos", action="store_true", help="genera PNG con matplotlib")
    a = ap.parse_args()
    filas = cargar(a.supuestos)
    res = [calcular(r) for r in filas]
    with open(a.salida, "w", newline="", encoding="utf-8") as f:
        w = csv.DictWriter(f, fieldnames=list(res[0].keys())); w.writeheader(); w.writerows(res)
    print(json.dumps(res, ensure_ascii=False, indent=1))
    # Sensibilidad sobre el primer escenario Hermes y el primero Chase
    for agente in ("Chase", "Hermes"):
        base = next((r for r in filas if r.get("agente") == agente), None)
        if not base: continue
        print(f"\nSensibilidad {agente} ({base['escenario']}), costo USD/ano:")
        for param, vals in [("turnos_dia", [10, 25, 50, 100, 200]),
                            ("fraccion_cero_tokens", [0, 0.3, 0.5, 0.7, 0.9]),
                            ("llamadas_por_turno_modelo", [1, 2, 3, 5, 8]),
                            ("tokens_entrada_llamada", [1000, 2000, 5000, 10000, 20000, 40000]),
                            ("precio_entrada_usd_mtok", [0.15, 0.30, 2, 4, 8])]:
            print(" ", param, sensibilidad(base, param, vals))
    if a.graficos:
        import matplotlib
        matplotlib.use("Agg")
        import matplotlib.pyplot as plt
        nombres = [r["escenario"] for r in res]; anos = [r["costo_ano_usd"] for r in res]
        fig, ax = plt.subplots(figsize=(10, 5))
        ax.barh(nombres[::-1], anos[::-1]); ax.set_xlabel("USD / ano (escala log)"); ax.set_xscale("log")
        ax.set_title("Chase vs Hermes: costo anual por escenario (supuestos.csv)"); ax.set_xlim(right=max(anos)*3)
        for i, v in enumerate(anos[::-1]): ax.text(v * 1.15, i, f"${v:,.2f}", va="center", fontsize=8)
        fig.tight_layout(); fig.savefig(Path(__file__).parent / "grafico-escenarios.png", dpi=150)
        # Curva: costo/ano segun fraccion cero-tokens, mismo precio barato
        fig, ax = plt.subplots(figsize=(8, 5))
        for agente in ("Chase", "Hermes"):
            base = next((r for r in filas if r.get("agente") == agente), None)
            if not base: continue
            xs = [i / 20 for i in range(0, 20)]
            ax.plot(xs, [y for _, y in sensibilidad(base, "fraccion_cero_tokens", xs)], marker="o", label=agente)
        ax.set_xlabel("Fraccion de turnos a 0 tokens (f0)"); ax.set_ylabel("USD / ano")
        ax.set_title("Sensibilidad a f0 (demas supuestos fijos)"); ax.legend(); ax.grid(alpha=.3)
        fig.tight_layout(); fig.savefig(Path(__file__).parent / "grafico-sensibilidad-f0.png", dpi=150)
        print("\nGraficos: grafico-escenarios.png, grafico-sensibilidad-f0.png")

if __name__ == "__main__":
    main()

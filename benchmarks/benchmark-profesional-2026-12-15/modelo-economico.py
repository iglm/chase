#!/usr/bin/env python3
"""Modelo económico Chase vs Hermes / Chase vs Hermes economic model.

Proyección anual reproducible, solo biblioteca estándar de Python 3.
Reproducible annual projection, Python 3 standard library only.

Uso / Usage:
    python3 modelo-economico.py
    python3 modelo-economico.py --formato markdown
    python3 modelo-economico.py --formato json --sin-archivos
    python3 modelo-economico.py --verificar
    python3 modelo-economico.py --sensibilidad

Todas las entradas viven en ``supuestos-economicos.csv`` (18 escenarios:
Chase/Hermes x barato/medio/frontera x 10/50/200 turnos/día). Nada de
precios, tokens ni tasa de cambio está escondido en el código: para
actualizar la TRM o una tarifa se edita el CSV y se vuelve a correr.

Fórmula por escenario / Formula per scenario:
    turnos_modelo_dia = turnos_dia * (1 - fraccion_cero_tokens)
    costo_llamada_usd = (Tin*(1-h)*Pin + Tin*h*Pcache + Tout*Pout) / 1e6
    costo_dia_usd     = turnos_modelo_dia * llamadas_por_turno * costo_llamada
                        + costo_fijo_dia_usd
    costo_ano_usd     = costo_dia_usd * dias_ano
    costo_mes_usd     = costo_ano_usd / 12
    costo_ano_cop     = costo_ano_usd * cop_por_usd

Alcance y límites / Scope and limits:
- Es una proyección bajo supuestos, no una factura ni una medición.
  La fracción a 0 tokens, los tokens por llamada y las llamadas por
  turno son hipótesis etiquetadas en el CSV hasta medirlas en ledger
  (Chase) y en uso real (Hermes).
- ``costo_fijo_dia_usd = 0`` excluye VPS, suscripciones, electricidad
  y tiempo humano; súmese en el CSV si se quiere costo total.
- ``cop_por_usd`` es un supuesto redondo del CSV, no la TRM en vivo.
- El ahorro y la razón Hermes/Chase comparan el mismo nivel de precio
  y el mismo volumen de turnos; no comparan calidad de respuesta.
"""
from __future__ import annotations

import argparse
import csv
import json
import sys
from dataclasses import dataclass, replace
from decimal import Decimal, InvalidOperation, ROUND_HALF_UP
from itertools import groupby
from pathlib import Path

AQUI = Path(__file__).resolve().parent
COLUMNAS_REQUERIDAS = [
    "escenario", "agente", "nivel_precio", "modelo_precio", "turnos_dia",
    "fraccion_cero_tokens", "llamadas_por_turno_modelo",
    "tokens_entrada_llamada", "tokens_salida_llamada",
    "fraccion_cache_entrada", "precio_entrada_usd_mtok",
    "precio_cache_usd_mtok", "precio_salida_usd_mtok",
    "costo_fijo_dia_usd", "dias_ano", "cop_por_usd", "fuente_o_estado",
]
NIVELES = ("barato", "medio", "frontera")
AGENTES = ("Chase", "Hermes")
VOLUMENES_ESPERADOS = (Decimal(10), Decimal(50), Decimal(200))


class ErrorSupuestos(ValueError):
    """Supuesto inválido: se reporta con escenario y columna."""


@dataclass(frozen=True)
class Supuesto:
    escenario: str
    agente: str
    nivel_precio: str
    modelo_precio: str
    turnos_dia: Decimal
    fraccion_cero_tokens: Decimal
    llamadas_por_turno_modelo: Decimal
    tokens_entrada_llamada: Decimal
    tokens_salida_llamada: Decimal
    fraccion_cache_entrada: Decimal
    precio_entrada_usd_mtok: Decimal
    precio_cache_usd_mtok: Decimal
    precio_salida_usd_mtok: Decimal
    costo_fijo_dia_usd: Decimal
    dias_ano: Decimal
    cop_por_usd: Decimal
    fuente_o_estado: str


def _decimal(fila: dict, columna: str, escenario: str) -> Decimal:
    bruto = (fila.get(columna) or "").strip()
    if not bruto:
        raise ErrorSupuestos(f"{escenario}: columna {columna} vacía")
    try:
        valor = Decimal(bruto)
    except InvalidOperation as exc:
        raise ErrorSupuestos(
            f"{escenario}: {columna}={bruto!r} no es un número") from exc
    if not valor.is_finite():
        raise ErrorSupuestos(f"{escenario}: {columna} no es finito")
    return valor


def _validar(s: Supuesto) -> None:
    def exige(condicion: bool, mensaje: str) -> None:
        if not condicion:
            raise ErrorSupuestos(f"{s.escenario}: {mensaje}")

    exige(s.agente in AGENTES, f"agente debe ser uno de {AGENTES}")
    exige(s.nivel_precio in NIVELES, f"nivel_precio debe ser uno de {NIVELES}")
    exige(s.turnos_dia > 0, "turnos_dia debe ser > 0")
    exige(0 <= s.fraccion_cero_tokens <= 1,
          "fraccion_cero_tokens debe estar en [0, 1]")
    exige(s.llamadas_por_turno_modelo > 0,
          "llamadas_por_turno_modelo debe ser > 0")
    exige(s.tokens_entrada_llamada >= 0, "tokens_entrada_llamada >= 0")
    exige(s.tokens_salida_llamada >= 0, "tokens_salida_llamada >= 0")
    exige(0 <= s.fraccion_cache_entrada <= 1,
          "fraccion_cache_entrada debe estar en [0, 1]")
    for campo in ("precio_entrada_usd_mtok", "precio_cache_usd_mtok",
                  "precio_salida_usd_mtok", "costo_fijo_dia_usd"):
        exige(getattr(s, campo) >= 0, f"{campo} debe ser >= 0")
    exige(s.dias_ano > 0, "dias_ano debe ser > 0")
    exige(s.cop_por_usd > 0, "cop_por_usd debe ser > 0")
    exige(bool(s.fuente_o_estado.strip()),
          "fuente_o_estado es obligatorio (procedencia del supuesto)")


def cargar_supuestos(ruta: Path) -> list[Supuesto]:
    with ruta.open(newline="", encoding="utf-8") as f:
        lector = csv.DictReader(f)
        faltantes = [c for c in COLUMNAS_REQUERIDAS
                     if c not in (lector.fieldnames or [])]
        if faltantes:
            raise ErrorSupuestos(f"faltan columnas en {ruta.name}: {faltantes}")
        supuestos: list[Supuesto] = []
        vistos: set[str] = set()
        for fila in lector:
            escenario = (fila.get("escenario") or "").strip()
            if not escenario or escenario.startswith("#"):
                continue
            if escenario in vistos:
                raise ErrorSupuestos(f"escenario duplicado: {escenario}")
            vistos.add(escenario)
            numericos = {
                c: _decimal(fila, c, escenario)
                for c in COLUMNAS_REQUERIDAS
                if c not in ("escenario", "agente", "nivel_precio",
                             "modelo_precio", "fuente_o_estado")
            }
            s = Supuesto(
                escenario=escenario,
                agente=(fila.get("agente") or "").strip(),
                nivel_precio=(fila.get("nivel_precio") or "").strip(),
                modelo_precio=(fila.get("modelo_precio") or "").strip(),
                fuente_o_estado=(fila.get("fuente_o_estado") or "").strip(),
                **numericos,
            )
            _validar(s)
            supuestos.append(s)
    if not supuestos:
        raise ErrorSupuestos(f"{ruta.name}: sin escenarios")
    return supuestos


def _redondear(valor: Decimal, decimales: int) -> float:
    paso = Decimal(1).scaleb(-decimales)
    return float(valor.quantize(paso, rounding=ROUND_HALF_UP))


def calcular(s: Supuesto) -> dict:
    """Costo de un escenario. Decimal de punta a punta; redondea al salir."""
    turnos_modelo = s.turnos_dia * (1 - s.fraccion_cero_tokens)
    llamadas_dia = turnos_modelo * s.llamadas_por_turno_modelo
    costo_llamada = (
        s.tokens_entrada_llamada * (1 - s.fraccion_cache_entrada)
        * s.precio_entrada_usd_mtok
        + s.tokens_entrada_llamada * s.fraccion_cache_entrada
        * s.precio_cache_usd_mtok
        + s.tokens_salida_llamada * s.precio_salida_usd_mtok
    ) / Decimal(1_000_000)
    costo_dia = llamadas_dia * costo_llamada + s.costo_fijo_dia_usd
    costo_ano = costo_dia * s.dias_ano
    tokens_dia = llamadas_dia * (s.tokens_entrada_llamada
                                 + s.tokens_salida_llamada)
    return {
        "escenario": s.escenario,
        "agente": s.agente,
        "nivel_precio": s.nivel_precio,
        "turnos_dia": _redondear(s.turnos_dia, 0),
        "turnos_modelo_dia": _redondear(turnos_modelo, 2),
        "llamadas_modelo_dia": _redondear(llamadas_dia, 2),
        "tokens_dia": _redondear(tokens_dia, 0),
        "tokens_ano": _redondear(tokens_dia * s.dias_ano, 0),
        "costo_llamada_usd": _redondear(costo_llamada, 6),
        "costo_dia_usd": _redondear(costo_dia, 4),
        "costo_mes_usd": _redondear(costo_ano / 12, 2),
        "costo_ano_usd": _redondear(costo_ano, 2),
        "costo_ano_cop": _redondear(costo_ano * s.cop_por_usd, 0),
        "costo_mes_cop": _redondear(costo_ano * s.cop_por_usd / 12, 0),
        "costo_por_turno_usd": _redondear(costo_dia / s.turnos_dia, 6),
        # Se completan en comparar() contra el par del otro agente.
        "ahorro_ano_usd_vs_otro": "",
        "ahorro_ano_cop_vs_otro": "",
        "razon_hermes_sobre_chase": "",
        "_costo_ano_exacto": costo_ano,  # interno; no se exporta
    }


def comparar(resultados: list[dict], supuestos: list[Supuesto]) -> list[dict]:
    """Ahorro de Chase y razón Hermes/Chase por (nivel, volumen)."""
    por_clave = {(r["agente"], r["nivel_precio"], r["turnos_dia"]): r
                 for r in resultados}
    cop = {s.escenario: s.cop_por_usd for s in supuestos}
    for r in resultados:
        chase = por_clave.get(("Chase", r["nivel_precio"], r["turnos_dia"]))
        hermes = por_clave.get(("Hermes", r["nivel_precio"], r["turnos_dia"]))
        if chase is None or hermes is None:
            continue
        ahorro = hermes["_costo_ano_exacto"] - chase["_costo_ano_exacto"]
        r["ahorro_ano_usd_vs_otro"] = _redondear(
            ahorro if r["agente"] == "Chase" else -ahorro, 2)
        r["ahorro_ano_cop_vs_otro"] = _redondear(
            (ahorro if r["agente"] == "Chase" else -ahorro)
            * cop[r["escenario"]], 0)
        if chase["_costo_ano_exacto"] > 0:
            r["razon_hermes_sobre_chase"] = _redondear(
                hermes["_costo_ano_exacto"] / chase["_costo_ano_exacto"], 1)
    return resultados


def proyectar(supuestos: list[Supuesto]) -> list[dict]:
    orden_agente = {a: i for i, a in enumerate(AGENTES)}
    orden_nivel = {n: i for i, n in enumerate(NIVELES)}
    supuestos = sorted(
        supuestos,
        key=lambda s: (orden_agente[s.agente], orden_nivel[s.nivel_precio],
                       s.turnos_dia))
    return comparar([calcular(s) for s in supuestos], supuestos)


def verificar(supuestos: list[Supuesto], resultados: list[dict]) -> list[str]:
    """Invariantes del benchmark: matriz completa y monotonía."""
    errores: list[str] = []
    claves = {(s.agente, s.nivel_precio, s.turnos_dia) for s in supuestos}
    esperadas = {(a, n, v) for a in AGENTES for n in NIVELES
                 for v in VOLUMENES_ESPERADOS}
    if claves != esperadas:
        errores.append(
            f"matriz incompleta: faltan {sorted(esperadas - claves)}; "
            f"sobran {sorted(claves - esperadas)}")
    # A igual agente y nivel, más turnos nunca cuestan menos (fijo >= 0).
    for _, grupo in groupby(resultados,
                            key=lambda r: (r["agente"], r["nivel_precio"])):
        costos = [r["_costo_ano_exacto"] for r in grupo]
        if costos != sorted(costos):
            errores.append(f"costo anual no monótono en volumen: {costos}")
    # Recalculo independiente de una fila contra la fórmula del docstring.
    if supuestos:
        s = supuestos[0]
        manual = (
            s.turnos_dia * (1 - s.fraccion_cero_tokens)
            * s.llamadas_por_turno_modelo
            * (s.tokens_entrada_llamada * (1 - s.fraccion_cache_entrada)
               * s.precio_entrada_usd_mtok
               + s.tokens_entrada_llamada * s.fraccion_cache_entrada
               * s.precio_cache_usd_mtok
               + s.tokens_salida_llamada * s.precio_salida_usd_mtok)
            / Decimal(1_000_000) + s.costo_fijo_dia_usd
        ) * s.dias_ano
        if manual != resultados[0]["_costo_ano_exacto"]:
            errores.append("recalculo manual no coincide con calcular()")
    return errores


def sensibilidad(supuestos: list[Supuesto]) -> list[str]:
    """Qué pasa si la hipótesis clave se mueve (base: 50 turnos, medio)."""
    lineas = ["Sensibilidad (50 turnos/día, nivel medio, USD/año):"]
    for agente in AGENTES:
        base = next((s for s in supuestos if s.agente == agente
                     and s.nivel_precio == "medio"
                     and s.turnos_dia == 50), None)
        if base is None:
            continue
        for campo, valores in (
            ("fraccion_cero_tokens",
             [Decimal(x) for x in ("0", "0.3", "0.5", "0.7", "0.9")]),
            ("llamadas_por_turno_modelo",
             [Decimal(x) for x in ("1", "2", "3", "5")]),
            ("tokens_entrada_llamada",
             [Decimal(x) for x in ("1000", "5000", "20000", "40000")]),
            ("cop_por_usd",
             [Decimal(x) for x in ("3500", "4000", "4500", "5000")]),
        ):
            puntos = []
            for v in valores:
                r = calcular(replace(base, **{campo: v}))
                if campo == "cop_por_usd":
                    puntos.append(f"{v}=COP {r['costo_ano_cop']:,.0f}")
                else:
                    puntos.append(f"{v}=USD {r['costo_ano_usd']:,.2f}")
            lineas.append(f"  {agente} {campo}: " + " · ".join(puntos))
    return lineas


def _exportable(resultados: list[dict]) -> list[dict]:
    return [{k: v for k, v in r.items() if not k.startswith("_")}
            for r in resultados]


def tabla_texto(resultados: list[dict]) -> str:
    lineas = [
        f"{'Agente':<7} {'Nivel':<9} {'Turnos/día':>10} {'USD/mes':>11} "
        f"{'USD/año':>13} {'COP/año':>16} {'Hermes/Chase':>13}",
        "-" * 84,
    ]
    for r in resultados:
        lineas.append(
            f"{r['agente']:<7} {r['nivel_precio']:<9} {r['turnos_dia']:>10.0f} "
            f"{r['costo_mes_usd']:>11,.2f} {r['costo_ano_usd']:>13,.2f} "
            f"{r['costo_ano_cop']:>16,.0f} "
            f"{r['razon_hermes_sobre_chase']:>12}x")
    lineas.append(
        "\nProyección bajo supuestos-economicos.csv (hipótesis etiquetadas; "
        "fijo=0; COP/USD del CSV, no TRM en vivo).")
    return "\n".join(lineas)


def tabla_markdown(resultados: list[dict]) -> str:
    lineas = [
        "| Agente | Nivel | Turnos/día | USD/mes | USD/año | COP/año | "
        "Ahorro Chase USD/año | Hermes/Chase |",
        "|---|---|---:|---:|---:|---:|---:|---:|",
    ]
    for r in resultados:
        ahorro = (f"{r['ahorro_ano_usd_vs_otro']:,.2f}"
                  if r["agente"] == "Chase" else "—")
        lineas.append(
            f"| {r['agente']} | {r['nivel_precio']} | {r['turnos_dia']:.0f} "
            f"| {r['costo_mes_usd']:,.2f} | {r['costo_ano_usd']:,.2f} "
            f"| {r['costo_ano_cop']:,.0f} | {ahorro} "
            f"| {r['razon_hermes_sobre_chase']}x |")
    return "\n".join(lineas)


def main(argv: list[str] | None = None) -> int:
    ap = argparse.ArgumentParser(
        description="Proyección anual Chase vs Hermes (USD/COP), stdlib.")
    ap.add_argument("--supuestos", type=Path,
                    default=AQUI / "supuestos-economicos.csv")
    ap.add_argument("--salida-csv", type=Path,
                    default=AQUI / "proyeccion-economica.csv",
                    help="CSV de resultados (defecto: proyeccion-economica.csv)")
    ap.add_argument("--salida-json", type=Path, default=None,
                    help="si se da, también escribe los resultados en JSON")
    ap.add_argument("--formato", choices=("tabla", "markdown", "json", "csv"),
                    default="tabla", help="formato de salida por stdout")
    ap.add_argument("--sin-archivos", action="store_true",
                    help="no escribir archivos, solo imprimir")
    ap.add_argument("--verificar", action="store_true",
                    help="comprueba matriz 2x3x3 y monotonía; sale != 0 si falla")
    ap.add_argument("--sensibilidad", action="store_true",
                    help="imprime sensibilidad a f0, llamadas, Tin y COP/USD")
    args = ap.parse_args(argv)

    try:
        supuestos = cargar_supuestos(args.supuestos)
    except (OSError, ErrorSupuestos) as exc:
        print(f"error: {exc}", file=sys.stderr)
        return 2
    resultados = proyectar(supuestos)
    exportables = _exportable(resultados)

    if args.verificar:
        errores = verificar(supuestos, resultados)
        if errores:
            for e in errores:
                print(f"verificación FALLÓ: {e}", file=sys.stderr)
            return 1
        print(f"verificación OK: {len(resultados)} escenarios "
              "(2 agentes x 3 niveles x 3 volúmenes), monotonía y "
              "recalculo manual coinciden.", file=sys.stderr)

    if not args.sin_archivos:
        with args.salida_csv.open("w", newline="", encoding="utf-8") as f:
            w = csv.DictWriter(f, fieldnames=list(exportables[0].keys()))
            w.writeheader()
            w.writerows(exportables)
        print(f"escrito: {args.salida_csv}", file=sys.stderr)
        if args.salida_json:
            args.salida_json.write_text(
                json.dumps(exportables, ensure_ascii=False, indent=2) + "\n",
                encoding="utf-8")
            print(f"escrito: {args.salida_json}", file=sys.stderr)

    if args.formato == "json":
        print(json.dumps(exportables, ensure_ascii=False, indent=2))
    elif args.formato == "markdown":
        print(tabla_markdown(resultados))
    elif args.formato == "csv":
        w = csv.DictWriter(sys.stdout, fieldnames=list(exportables[0].keys()))
        w.writeheader()
        w.writerows(exportables)
    else:
        print(tabla_texto(resultados))
    if args.sensibilidad:
        print()
        print("\n".join(sensibilidad(supuestos)))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

#!/usr/bin/env python3
"""Oráculo Python (solo biblioteca estándar) de paridad para la oleada 3 campo.

Reimplementa las fórmulas de referencia de cada capacidad con fixtures
sintéticos y escribe fixtures.json. La prueba Go paridad_test.go compara
cada valor contra el paquete correspondiente. Uso: python3 oraculo.py
"""
import json
import math
import os
from datetime import date, timedelta

casos = []


def num(cap, nombre, valor):
    casos.append({"capacidad": cap, "nombre": nombre, "esperado": valor})


def txt(cap, nombre, valor):
    casos.append({"capacidad": cap, "nombre": nombre, "esperado_texto": valor})


# 61 unidades
num(61, "ha_m2", 2.5 * 10000)
num(61, "carga_kg", 3 * 125)
num(61, "kgha_gm2", 150 / 10)
num(61, "ppm_kgha", 20 * 20 * 1.0 / 10)
num(61, "meq_ppm_k", 0.4 * 39.10 * 10)
num(61, "fanegada_ha", 6400 / 10000)

# 62 finanzas
flujos = [-1000, 500, 500, 500]
num(62, "vpn", sum(f / 1.10**t for t, f in enumerate(flujos)))
lo, hi = -0.99, 10.0
for _ in range(200):
    mid = (lo + hi) / 2
    if sum(f / (1 + mid)**t for t, f in enumerate(flujos)) > 0:
        lo = mid
    else:
        hi = mid
num(62, "tir", (lo + hi) / 2)
num(62, "cuota", 1000000 * 0.01 / (1 - 1.01**-12))
num(62, "ea", (1 + 0.12 / 12)**12 - 1)
num(62, "payback", 2 + 200 / 400)

# 63 calendario Colombia (Ley 51/1983 + Ley 2578/2026 desde 2026)
def pascua(anio):
    a, b, c = anio % 19, anio // 100, anio % 100
    d, e = b // 4, b % 4
    f = (b + 8) // 25
    g = (b - f + 1) // 3
    h = (19 * a + b - d - g + 15) % 30
    i, k = c // 4, c % 4
    l = (32 + 2 * e + 2 * i - h - k) % 7
    m = (a + 11 * h + 22 * l) // 451
    return date(anio, (h + l - 7 * m + 114) // 31, (h + l - 7 * m + 114) % 31 + 1)


def al_lunes(f):
    return f + timedelta(days=(0 - f.weekday()) % 7)


def festivos(anio):
    p = pascua(anio)
    fijos = [date(anio, 1, 1), date(anio, 5, 1), date(anio, 7, 20),
             date(anio, 8, 7), date(anio, 12, 8), date(anio, 12, 25),
             p - timedelta(days=3), p - timedelta(days=2)]
    moviles = [date(anio, 1, 6), date(anio, 3, 19), date(anio, 6, 29),
               date(anio, 8, 15), date(anio, 10, 12), date(anio, 11, 1),
               date(anio, 11, 11), p + timedelta(days=39),
               p + timedelta(days=60), p + timedelta(days=68)]
    if anio >= 2026:
        moviles.append(date(anio, 7, 9))
    return sorted(fijos + [al_lunes(f) for f in moviles])


num(63, "festivos_2025", len(festivos(2025)))
num(63, "festivos_2026", len(festivos(2026)))
txt(63, "pascua_2026", pascua(2026).isoformat())
txt(63, "chiquinquira_2026", al_lunes(date(2026, 7, 9)).isoformat())
txt(63, "reyes_2026", al_lunes(date(2026, 1, 6)).isoformat())

# 64 recurrencias (expansión manual del fixture)
lunes = date(2026, 1, 5)
semanal = []
sem = 0
while len(semanal) < 5:
    for delta in (0, 2):  # lunes y miércoles
        semanal.append(lunes + timedelta(days=7 * sem + delta))
    sem += 1
txt(64, "rrule_semanal_5a", semanal[4].isoformat())
# mensual día -1 desde 2026-01-10: 31 ene, 28 feb, 31 mar
txt(64, "rrule_mensual_ultimo_3o", date(2026, 3, 31).isoformat())
# cron "30 6 * * 1-5" desde viernes 2026-01-02 07:00 -> lunes 05 06:30
txt(64, "cron_siguiente", "2026-01-05 06:30")
num(64, "rrule_diaria_conteo", 4)

# 65 grados-día / horas frío
def gdd(tmax, tmin, base=10, techo=30):
    hi, lo_ = min(tmax, techo), max(tmin, base)
    return max(0.0, (hi + lo_) / 2 - base)


num(65, "gdd", gdd(28, 16))
num(65, "gdd_techo", gdd(34, 16))
horaria = [5, 6, 7.2, 8, 12, 20, 1]
num(65, "horas_frio", sum(1 for t in horaria if t <= 7.2))
def utah(t):
    if t < 1.4: return 0
    if t < 2.4: return 0.5
    if t < 9.1: return 1
    if t < 12.4: return 0.5
    if t < 15.9: return 0
    if t < 18.0: return -0.5
    return -1
num(65, "utah", sum(utah(t) for t in horaria))

# 66 ET0 FAO-56 (ejemplo Uccle) y componentes
def es(t):
    return 0.6108 * math.exp(17.27 * t / (t + 237.3))

tmax, tmin, lat, alt, dia = 21.5, 12.3, 50.8, 100, 187
tmedia = (tmax + tmin) / 2
delta = 4098 * es(tmedia) / (tmedia + 237.3)**2
presion = 101.3 * ((293 - 0.0065 * alt) / 293)**5.26
gamma = 0.000665 * presion
es_media = (es(tmax) + es(tmin)) / 2
ea = (es(tmin) * 84 / 100 + es(tmax) * 63 / 100) / 2
phi = math.radians(lat)
dr = 1 + 0.033 * math.cos(2 * math.pi * dia / 365)
decl = 0.409 * math.sin(2 * math.pi * dia / 365 - 1.39)
ws = math.acos(max(-1, min(1, -math.tan(phi) * math.tan(decl))))
ra = 24 * 60 / math.pi * 0.0820 * dr * (
    ws * math.sin(phi) * math.sin(decl) + math.cos(phi) * math.cos(decl) * math.sin(ws))
rs = 22.07
rso = (0.75 + 2e-5 * alt) * ra
rns = 0.77 * rs
rnl = 4.903e-9 * ((tmax + 273.16)**4 + (tmin + 273.16)**4) / 2 * \
    (0.34 - 0.14 * math.sqrt(ea)) * (1.35 * min(rs / rso, 1) - 0.35)
rn = rns - rnl
u2 = 2.78
et0 = (0.408 * delta * rn + gamma * 900 / (tmedia + 273) * u2 * (es_media - ea)) / \
      (delta + gamma * (1 + 0.34 * u2))
num(66, "et0_fao", et0)
num(66, "es25", es(25))
num(66, "delta25", 4098 * es(25) / (25 + 237.3)**2)
num(66, "ra_uccle", ra)
# Hargreaves lat 4,4 día 100, 28/16
phi2 = math.radians(4.4)
dr2 = 1 + 0.033 * math.cos(2 * math.pi * 100 / 365)
decl2 = 0.409 * math.sin(2 * math.pi * 100 / 365 - 1.39)
ws2 = math.acos(max(-1, min(1, -math.tan(phi2) * math.tan(decl2))))
ra2 = 24 * 60 / math.pi * 0.0820 * dr2 * (
    ws2 * math.sin(phi2) * math.sin(decl2) + math.cos(phi2) * math.cos(decl2) * math.sin(ws2))
num(66, "hargreaves", 0.0023 * (22 + 17.8) * math.sqrt(12) * ra2 * 0.408)

# 67 balance hídrico
taw = (0.32 - 0.18) * 0.6 * 1000
raw = 0.5 * taw
num(67, "taw", taw)
num(67, "raw", raw)
num(67, "ks_medio", (taw - 63) / ((1 - 0.5) * taw))
dr1 = 40 + 4
ks2 = (taw - dr1) / ((1 - 0.5) * taw)
dr2 = dr1 + ks2 * 4 - 0.8 * 50
num(67, "dr_dia2", dr2)

# 69 fertilización NPK
dap_kg = 46 / 0.46
kcl_kg = 60 / 0.60
urea_kg = (120 - dap_kg * 0.18) / 0.46
num(69, "dap_kg", dap_kg)
num(69, "urea_kg", urea_kg)
num(69, "costo_total", urea_kg * 2000 + dap_kg * 3000 + kcl_kg * 2500)
num(69, "grado_n_mezcla", (50 * 0.46) / 100 * 100)

# 70 enmiendas
num(70, "cal_al", 2 * 1.65)
num(70, "cal_bases", 10 * (0.7 - 0.4) * 0.5 * (10000 * 0.2 * 1.0 * 1000) / 1e6)
delta_na = 20 * (20 - 5) / 100
num(70, "yeso", delta_na * 0.86 * (10000 * 0.3 * 1.3 * 1000) / 1e6 / 0.9)
txt(70, "eleccion_mg_alto", "calcitica")
txt(70, "eleccion_mg_bajo", "dolomitica")

# 71 aspersión
num(71, "caudal_boquilla", 200 * 6 * 0.5 / 600)
num(71, "producto_tanque", 2 * 400 / 200)
num(71, "dilucion", 2.4 * 200 / 480)
num(71, "cv", 20.0)

# 72 riego
num(72, "tiempo_aspersion", 25 / (1200 / 144))
num(72, "tiempo_goteo", (20 * (10000 / 5000) / 0.9) / 4)
num(72, "cu", 100 * (1 - (2 + 2) / (2 * 10)))
num(72, "hazen", 10.67 * 100 * 0.01**1.852 / (150**1.852 * 0.075**4.87))

# 73 población/rendimiento
num(73, "plantas_marco", 10000 / (2 * 1))
num(73, "tresbolillo", 10000 / 9 * 2 / math.sqrt(3))
num(73, "humedad", 1000 * 80 / 88)
num(73, "cargas", 1250 / 125)

# 74 suelo
txt(74, "textura_franco", "franco")
txt(74, "textura_arcilloso", "arcilloso")
cic = 4 + 1.5 + 0.4 + 0.1 + 1 + 0.5
num(74, "cic", cic)
num(74, "sat_bases", (4 + 1.5 + 0.4 + 0.1) / cic * 100)
num(74, "ca_mg", 4 / 1.5)

# 75 calidad de agua
num(75, "ras", 6 / math.sqrt((4 + 2) / 2))
num(75, "tds", 1.2 * 640)
txt(75, "ussl", "C3-S1")
num(75, "dureza", (4 + 2) * 50)

# 76 fenología
floracion = date(2026, 3, 15)
txt(76, "ventana_cafe_inicio", (floracion + timedelta(days=210)).isoformat())
txt(76, "ventana_cacao_fin", (floracion + timedelta(days=180)).isoformat())
num(76, "etapas_cafe", 18)
num(76, "duracion_etapa65", 20)

destino = os.path.join(os.path.dirname(os.path.abspath(__file__)), "fixtures.json")
with open(destino, "w", encoding="utf-8") as f:
    json.dump(casos, f, ensure_ascii=False, indent=1)
print(f"{len(casos)} casos escritos en {destino}")
for cap in sorted({c['capacidad'] for c in casos}):
    print(cap, sum(1 for c in casos if c['capacidad'] == cap))

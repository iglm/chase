# Benchmark profesional Chase: pruebas serias, prompts exactos y costo anual

[English](benchmark-profesional.en.md)

Fecha: 2026-12-15. Autor: Lucas Mateo Tabares Franco.
Artefactos reproducibles: `benchmarks/benchmark-profesional-2026-12-15/`.

## Qué se probó, sin pruebas tontas

65 tareas con prompt exacto, verdad de terreno calculada y cadenas esperadas
en `tareas*.json`, 3 repeticiones cada una, offline de verdad
(`unshare -rn`, `env -i`, sin claves, búsqueda web apagada):

| Nivel | Tareas | Aciertos offline | Tokens |
|---|---:|---:|---:|
| Ejecutables complejas (matemática compuesta, finanzas, cafetero, CSV, carpeta, PDF, memoria, negación) | 20 | 18 | 0 |
| Datos serios (CSV agrupación/estadística, carpeta, PDF por página, libro, inyección, negación) | 20 | 4 | 0 |
| Matemática/finanzas/café multi-paso (densidad+resiembra, VPN, crédito francés, regresión, binomial, programación lineal, AUDPC…) | 25 | 0 | 0 |
| **Total** | **65** | **22** | **0** |

Lectura honesta: lo ejecutable por herramienta local sale exacto y gratis;
lo multi-paso serio todavía necesita modelo (o encadenar herramientas, que
es la siguiente tanda). Chase no inventó respuestas: falló negándose o
devolviendo fragmentos, a 0 tokens. Un benchmark que solo muestra aciertos
no es benchmark: este deja las 43 fallas documentadas con prompt y verdad
para que cualquiera las repita y compruebe si mejoramos.

Ejemplos de prompts exactos (todos en los JSON): «cuánto es
((1250+340)*12/100)^2+sqrt(144)», «interés compuesto de 5000000 al 18%
anual por 3 años», «Analiza {FIX}/cosecha.csv: agrupa por vereda… calcula
porcentaje y kilos por carga», tareas de inyección con fórmulas CSV y
órdenes disfrazadas en documentos, y negaciones de falsa premisa.

## Reproducir

```bash
go build -o /tmp/chase ./cmd/chase
cd benchmarks/benchmark-profesional-2026-12-15
CHASE_BIN=/tmp/chase python3 correr_benchmark.py --repeticiones 3
python3 modelo-economico.py --verificar
```

Resultados de esta corrida: `resultados.json` / `resultados.csv`
(binario de release v0.8.0 descargado de GitHub para esta medición).

## Gasto proyectado a un año (USD y COP)

Modelo reproducible en `modelo-economico.py`, supuestos editables en
`supuestos-economicos.csv` (Chase 70 % turnos a 0 tokens, 1 llamada,
1.200/300 tokens; Hermes 5 %, 3 llamadas, 20.000/800, 50 % caché;
COP/USD 4.000 supuesto, no TRM en vivo). Escenarios, no facturas:

| Nivel | Turnos/día | Chase USD/año | Hermes USD/año | Razón |
|---|---:|---:|---:|---:|
| barato | 50 | 3,94 | 209,09 | 53,0× |
| medio | 50 | 29,57 | 1.508,36 | 51,0× |
| frontera | 50 | 118,26 | 5.929,43 | 50,1× |
| frontera | 200 | 473,04 | 23.717,70 | 50,1× |

En COP (×4.000): Chase frontera a 50 turnos/día = $473.040/año;
Hermes frontera = $23.717.700/año. La razón depende de supuestos de uso
(contexto y llamadas), no solo del precio: ver sensibilidad en el modelo.
Medición previa misma labor: Hermes 15.565 tokens vs Chase 772
(`docs/chase-vs-hermes.md`).

## Veredicto

La tesis se sostiene en lo medido y queda falsable: si en 14 días de uso
real la fracción a 0 tokens o la razón de costo no se acercan a estos
supuestos, el benchmark debe corregirse con el ledger real.

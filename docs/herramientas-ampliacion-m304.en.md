# Chase local tools expansion (M-304)

[Español](herramientas-ampliacion-m304.md) · [English](herramientas-ampliacion-m304.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Chase's free version must be **complete and functional**, not a cut
down sample. This expansion adds **60 new local tools** in 12
real-life families, on top of the existing 120-tool master catalog,
the universal tools, the advanced suite and the local auxiliary
helpers. Everything runs inside the binary, in Go with the standard
library only, with no network, no shell and **0 tokens**: on an old
PC, in Termux, on Android, on USB and on the server it behaves the
same.

Usage: the agent offers them in natural language from the catalog;
the deterministic dispatcher accepts `name: data` and Spanish
aliases with a colon, for example `escala receta: de=4, a=6 | arroz:400`
(an alias without a colon is conversation and is not hijacked). Type
`catalogo ampliado` to see the live list.

## The 12 families

| Family | Tools | Who it serves |
|---|---|---|
| Home, cooking and shopping | `escalar-receta`, `comparador-precio-unitario`, `inventario-vencimientos`, `costo-porcion`, `lista-mercado-agrupada` | Cooking, groceries, wasting neither food nor money |
| Field, water and land | `caudal-riego`, `lluvia-captacion-techo`, `mezcla-aspersora`, `area-poligono-coordenadas`, `pendiente-terreno` | Farm, garden, irrigation and honest approximate measuring |
| Business and sales | `precio-venta-margen`, `punto-reorden`, `abc-inventario`, `cotizacion-items`, `conversion-ventas` | Shops and small business without a spreadsheet |
| Data and office | `csv-a-json`, `json-a-csv`, `ordenar-csv-columna`, `filtrar-csv-igual`, `perfil-csv-vacios` | Office work, reports and table cleanup |
| Text and documents | `ordenar-lineas-texto`, `numerar-lineas`, `reemplazar-texto`, `iniciales-nombre`, `envolver-texto` | Writing and documents without a model |
| Code and web | `color-hex-rgb-hsl`, `contraste-wcag`, `subred-cidr`, `semver-comparar`, `query-string-parse` | Development and web accessibility |
| Time and productivity | `pomodoro-plan`, `priorizar-ice`, `estimacion-pert`, `capacidad-semana`, `vencimientos-ordenados` | Realistic schedules and priorities |
| Personal finance | `presupuesto-503020`, `fondo-emergencia`, `suscripciones-anual`, `precio-hora-servicio`, `flujo-caja-simple` | Household, freelance and pocket money |
| Education and study | `nota-necesaria`, `asistencia-porcentaje`, `plan-repaso-espaciado`, `tiempo-lectura-libro`, `escala-notas` | Students and self-learners |
| Travel and mobility | `distancia-coordenadas`, `reparto-combustible`, `costo-parqueadero`, `velocidad-tramos`, `presupuesto-peajes` | Routes, cars and travel budgets |
| Security and privacy | `entropia-clave`, `enmascarar-pii`, `detectar-pii`, `permisos-unix`, `riesgo-url` | Sharing without exposing data |
| Energy and environment | `consumo-electrico`, `bateria-respaldo`, `panel-solar-estimado`, `agua-tanque-dias`, `huella-km-factor` | Home, backup power and conscious consumption |

## Formulation: everything that can happen

A Chase local tool must survive real life, not just the pretty
example:

1. **No internet, no money:** frequent work resolves locally; the
   model and the API are for language, not for adding, converting,
   sorting, filtering or comparing.
2. **Humble hardware:** no new dependencies, no cgo, no shell,
   bounded inputs and deterministic, testable results.
3. **People who do not know commands:** the catalog announces every
   tool with an example; the agent picks it and asks only for the
   missing datum, with no URLs or programmer syntax.
4. **Imperfect data:** clear intent with invalid data returns a human
   error with an example; it never invents a number to get by.
   Ordinary conversation is not hijacked.
5. **Privacy:** no tool in this expansion sends data to the network.
   PII tools mask and count without storing the text; the entropy
   tool never receives or repeats the password, only its length and
   character classes.
6. **Security:** no shell, no opening links (`riesgo-url` only looks
   at local signals), no touching files outside the authorized root
   in the tools that already did that.
7. **Honest factors:** prices, rates, emission factors, efficiency
   and losses are declared by the user or marked as estimates. Chase
   does not invent the footprint factor or the tariff.
8. **Declared limits:** coordinate area is a flat approximation, not
   a legal boundary; sprayer mix reminds you to follow the label;
   finance and budgeting are guides, not advice; nothing here
   diagnoses or gives medical or legal advice.
9. **Declared format limits:** in `reemplazar-texto` the find/replace
   texts contain no commas or `|`.
10. **Accessibility:** real WCAG contrast, wrappable and numberable
   text, clear Spanish output and short lists that fit Telegram and
   terminal alike.
11. **Language and region:** Spanish aliases, comma or dot numbers,
    farm and Colombian home examples without biasing the product: it
    works the same in any country.

## Acceptance standard for a new tool

- Unique name across the whole catalog, family and an example that
  runs in the tests.
- Deterministic: same data, same output; no hidden clock unless the
  user can pin the date (`hoy=`, `inicio=`).
- 0 tokens, no network, no shell, standard library; a new dependency
  only through the license gate.
- Human error with an example when data is missing or wrong.
- Does not hijack ordinary conversation: dispatch by explicit name
  or alias.
- Documented in Spanish and English and announced in `Catalog()` so
  desktop, Telegram, terminal and Android know it equally.
- Ships in the next stable version with regenerated installers,
  tested `/update` and updated server; no binary change is announced
  as delivered without a release.

## Next candidates, with no promised dates

Local OCR and transcription when the built-in engine sustains them,
more chart formats from CSV, calendars with declared-country
holidays, currency conversion only with a declared rate or cited
source, and home and business document templates. Each one passes
the same standard above before entering.

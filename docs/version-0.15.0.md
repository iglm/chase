# Chase v0.15.0 — Suite avanzada Excel/PDF/repos

[Español](version-0.15.0.md) · [English](version-0.15.0.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

14 herramientas deterministas nuevas en `internal/tools`, a
0 tokens, sin shell, sin red y sin dependencias nuevas en
`go.mod`. Despacho solo por nombre explícito «nombre: datos»;
«suite avanzada» lista el catálogo. La conversación normal no se
secuestra.

## Qué entra

- **Excel/tablas:** `auditor-hojas-calculo`,
  `diff-planillas`, `consolidador-tablas`,
  `costos-desde-tabla`. Formatos numéricos colombiano
  `1.234,56` y estándar `1,234.56`.
- **PDF:** `buscar-en-pdf` con cita de página,
  `diagnostico-pdf` con escaneado/cifrado declarado y
  `tablas-pdf` heurístico declarado.
- **Repos:** `mapa-repo`, `extraer-reglas-repo`,
  `idea-a-plan-repo`, `impacto-aplicacion`,
  `auditor-readme-secretos` (sin mostrar valores),
  `auditor-cerebros-sync` (solo metadatos) y
  `selector-stack-ubuntu`.

## Seguridad y límites honestos

Entrada acotada a 8.000 runas. Rutas solo dentro de la raíz
autorizada (`filepath.Clean` + `EvalSymlinks`); sin raíz, las
herramientas de archivo deniegan. El recorrido de repos no sigue
enlaces simbólicos y tiene topes de archivos/bytes. La
extracción de tablas PDF es heurística sobre texto extraído, no
maquetación garantizada, y no hay OCR: un PDF escaneado se
declara. Instaladores y APK se recompilan por versión estable
cuando el dueño lo ordene; los clientes reciben la mejora por
`/update`.

# Auditoría y poda del repo Chase — 2026-12-15

[Español](auditoria-poda-repo.md) · [English](auditoria-poda-repo.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

## Método

Inventario completo del árbol (416 archivos antes de podar, 4,6 MB),
búsqueda de temporales (`*.bak*`, `*.tmp`, `*~`, `*.orig`, `*.swp`),
archivos vacíos, archivos >1 MB, duplicados por SHA-256, enlaces
Markdown rotos y patrones de secretos. Nada se borró: lo retirado
se movió a `_archivo/` local (ignorado por git) con hashes.

## Basura encontrada y movida a `_archivo/`

- **28 ZIP `internal/agent/chase-copia-*.zip`** (539–542 B cada uno):
  copias generadas por pruebas de «haz copia de mis datos» dentro del
  paquete. Ya estaban en `.gitignore`, pero ensuciaban el árbol.
- **1 `internal/agent/notes.json`** (955 B, 0600): estado generado por
  pruebas, también ignorado por git.
- Total movido: **29 archivos** a
  `_archivo/poda-2026-12-15/internal-agent/`, con
  `_archivo/poda-2026-12-15/SHA256SUMS.txt` de respaldo verificable.
- `.gitignore` ganó la regla `_archivo/` para que la poda nunca
  entre al repo.

## Revisado y NO es basura

- Duplicados por hash: cerebro de ejemplo en `examples/` y en
  assets del APK (intencional, el APK lo embebe); iconos launcher
  normal/redondo idénticos (convención Android).
- `benchmarks/`: arnés y datos crudos reproducibles, se quedan.
- 0 archivos vacíos, 0 temporales clásicos, 0 archivos >1 MB,
  0 enlaces Markdown rotos, 52 pares de docs ES/EN completos.
- Secretos: solo valores ficticios en pruebas del detector; ningún
  secreto real. `.env.example` trae solo nombres.

## Candidatos a poda final (esperan palabra del dueño)

- Borrar definitivamente `_archivo/poda-2026-12-15/` tras verificar
  que ninguna copia se necesita (son salidas de prueba regenerables).
- `docs/ESTADO.md` declaraba v0.9.1 con el código en 0.15.0: se
  corrigió la versión en esta tanda; su tabla de herramientas merece
  una pasada de actualización completa en la siguiente.
- Notas de versión antiguas se conservan: son historial, no basura.

## Prevención

Las pruebas que generan copias/estado deben escribir en directorios
temporales, no en el paquete; `.gitignore` ya cubre
`chase-copia-*.zip`, `notes.json` y ahora `_archivo/`.

## Depuración 2026-12-18 (Chase 0.06)

Auditoría completa del árbol (1.081 archivos, 10,8 MB) por orden del
dueño de que el repositorio no tenga basura antigua. Salió solo basura
clara, recuperable en el historial de git:

- `docs/cola-fortalecimiento.md`: cola interna de trabajo de la
  numeración anterior, con prohibiciones ya superadas por los hechos.
- `docs/reporte-1000-pruebas-7api-vs-local.md`: marcador crudo huérfano,
  duplicado por `docs/pruebas-1000.md` y los datos de `benchmarks/`.
- `bateria/documentos-ocr-integracion.md` y
  `bateria/documentos-ocr-pr.md`: bitácoras internas de integración y
  de release de la numeración anterior, fuera de `docs/` y sin enlaces.
- Referencias vigentes a la numeración retirada (0.51.0) en
  `scripts/termux.sh` y las guías de Termux/plataformas: corregidas a
  la serie nueva.

Conservado a propósito, marcado como histórico cuando aplica:
`benchmarks/` con datos crudos reproducibles, el panel mensual de LLM
que se regenera solo, las notas de versión 0.01–0.06, las ideas del
2026-12-17 como banco histórico, la sonda de catálogo histórica, la
medición de RAM/CPU de su fecha, la foto oficial de Chase y los
duplicados intencionales (cerebro de ejemplo en el APK, iconos
launcher, icono desktop). Paquetes Go no importados por el binario
(campo, datos, ocr, parsers y otros) no se borraron: son biblioteca con
pruebas, no basura demostrada; su destino es decisión del dueño.

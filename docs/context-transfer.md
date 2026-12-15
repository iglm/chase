# /context-transfer: handoff anti-degradación semántica

[English](context-transfer.en.md)

Cuando un chat se llena, se compacta o el trabajo pasa a otro agente,
el contexto se degrada: se pierden rutas exactas, se confunde lo hecho
con lo pendiente y el siguiente rellena huecos inventando. Chase lo
resuelve con un bloque estructurado de **6 puntos fijos**, generado en
Go determinista a **0 tokens** desde el estado real (meta, plan,
nota del dueño), listo para pegar en un chat nuevo o en un encargo.

## Uso

- `/context-transfer` — bloque desde la meta y el plan activos.
- `/context-transfer <nota literal>` — la nota del dueño entra literal
  en el punto 4, sin reescribirla.
- También: `transferencia de contexto`.

## Los 6 puntos

1. **Objetivo principal y metas** (meta activa o objetivo del plan).
2. **Tareas hechas y pendientes**, separadas: hechas solo con
   evidencia; pendientes con su estado y ruta.
3. **Personas / agentes y su rol**.
4. **Decisiones tomadas y por qué** (incluye criterios de la meta).
5. **Links y archivos mencionados**, literales: repo, `plan_id`,
   cerebro local, versión. Nada se acorta ni se «corrige».
6. **Siguiente paso exacto** (siguiente paso elegible del plan).

## Reglas anti-invención

- Lo que no consta se marca `pendiente / no verificado`; quien recibe
  el bloque no debe rellenarlo: verificarlo o preguntarlo.
- Posibles secretos se enmascaran antes de renderizar (tipo sí, valor
  jamás); las líneas de evidencia `sha256: <hash>  <ruta>` se
  conservan literales porque son prueba, no credencial.
- Salida acotada a 8.000 runas (tope de chat): si excede, el
  truncamiento se declara y el punto 6 va íntegro al final.
- Perímetro de rutas con `filepath.Clean` + `EvalSymlinks`
  (`transfer.ValidatePath`): sin raíz autorizada o con escape por
  `..`/symlink, falla cerrado.
- Sin servidor, sin GemBridge y sin modelo: funciona 100 % local.
  GemBridge/Gemini pueden *recibir* el bloque en un encargo, pero
  Chase no depende de ellos para generarlo.

Implementación: `internal/transfer` (bloque, redacción, perímetro) y
cableado en `internal/agent/meta.go`. Pruebas: conservación literal,
pendientes marcados, secretos enmascarados, truncamiento seguro y
perímetro de rutas.

# Arnés recursivo (cosecha de Harness²)

Cosecha de [google-research/harness2](https://github.com/google-research/harness2)
(Apache-2.0) en Go nativo, sin Python: `internal/arnes`.

## Qué se cosechó

- **Recursión de tarea Propose–Probe–Compose**: un editor propone
  ediciones, cada una se sonda sola contra la base y el contraste
  conductual (delta, errores nuevos, críticos) decide qué se compone,
  sin verdad de terreno. Presupuesto `k`, modo paralelo (explora ancho,
  sondas acotadas) y secuencial (refina hondo acarreando lo compuesto y
  la evidencia).
- **Ocho componentes editables**: prompt-sistema, guardarraíles, memoria,
  guía-herramientas, subagentes, skills, scripts y plugins.
- **Recursión de arnés**: lecciones persistentes en NDJSON append-only
  0600 con cadena de hash, solo con evidencia, secretos redactados,
  que guían los ciclos siguientes.

## Contraste con la automejora Hermes existente

Hermes ya daba registro redactado, propuesta con caso y prueba,
cuarentena, curador y rollback, y el registro gobernado
(`internal/autonomia/automejora`) compuerta de regresión con aprobación
humana. Lo que faltaba era el ciclo: nadie proponía, sondaba ni
contrastaba, y el registro gobernado no tenía llamador. El arnés llena
ese hueco y deposita el candidato en ese registro, en cuarentena.

## Gobierno (brakes que quedan)

- Componer **no activa**: el candidato nace en cuarentena; activarlo
  exige compuerta de regresión y palabra humana.
- Guardarraíles, scripts y plugins **nunca se componen solos**: quedan
  pendientes del dueño.
- Edición prohibida por freno de la casa, error crítico, error nuevo,
  delta bajo umbral o mejora sin evidencia: no se compone.
- Ninguna lección sin evidencia; ningún secreto en lección ni candidato.

## Activación exacta

En cualquier canal, como dueño: «arnes recursivo» da el estado real de
las lecciones; «ejecuta ciclo de arnes recursivo» corre un ciclo
determinista a 0 tokens y deja el candidato en cuarentena en
`~/.chase/arnes/` (o `CHASE_ARNES_DIR`). Comando: `/arnes [ciclo]`.

## Límites honestos

La sonda del canal es determinista contra invariantes de la casa; el
ejecutor es inyectable para sondas reales de tarea (modelo, herramientas)
sin cambiar el paquete. El candidato no se aplica solo a ningún
componente vivo.

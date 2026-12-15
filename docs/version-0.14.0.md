# Chase 0.14.0 — Motor determinista de planificación y ejecución

[English](version-0.14.0.en.md)

Implementa la arquitectura `internal/plan` completa: máquina de
estados de plan y paso, DAG sin ciclos, plantillas deterministas,
placeholders de artefactos, verificación por reglas, caché por hash,
rachas locales de hasta 12 pasos a 0 tokens, puerta de presupuesto,
reanudación con el dato faltante, pausa/cancelación/omisión y
`plan doctor`. Sin dependencias nuevas: Go stdlib puro.

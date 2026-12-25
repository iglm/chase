---
name: automejora-por-uso
description: Aprende hábitos, correcciones y fallos recurrentes del usuario en uso.json generando propuestas reversibles con frenos
trigger: mi uso, aprende:, automejora proponer, estadisticas de uso, recuerda preferir
---

# automejora-por-uso

Registra de forma redactada (`uso.json` y `automejora.jsonl` encadenado por SHA-256) los comandos más usados, correcciones repetidas (umbral ≥2) y fallos de herramientas (umbral ≥3). Emite propuestas con caso originario y prueba.

## Ejemplos

«aprende: estilo = directo» · «automejora proponer» · «mi uso»

## Límites

Jamás se reescribe en silencio, jamás guarda secretos y jamás afloja controles de seguridad. Toda propuesta espera aprobación del dueño.

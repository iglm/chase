---
name: documentacion-oficial
metadata:
  version: "1.0.0"
  publisher: chase
  category: Conocimiento
  requires_cloud: "no"
  adapted_from: google/skills (Apache-2.0)
description: >-
  Busca primero en la documentación oficial del producto antes de responder de memoria. Use when a question depends on current API, flags, limits or versions. Don't use for general knowledge that does not change.
trigger: documentación oficial, cómo se usa esta API, sintaxis actual
---

# documentacion-oficial

Patrón de retrieving-developer-knowledge adaptado: fuente oficial primero, cita de la página leída, y si la doc contradice la memoria, manda la doc. Vale para cualquier oficio con manual vivo.

## Ejemplos

«revisa la documentación oficial de esta API antes de programar»

## Límites

No inventar flags ni límites; lo no leído va [por verificar].

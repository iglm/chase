---
name: documentos-y-datos
description: Lee, resume y transforma documentos y tablas: PDF, Excel, Word, CSV, con evidencia
trigger: resume este documento, analiza esta tabla, convierte a excel, extrae de este pdf
---

# documentos-y-datos

Lee el documento completo que el usuario entregó, responde con ficha compacta y evidencia, y conserva el documento en el hilo para preguntas siguientes. En tablas usa el motor determinista: filtros, grupos, cruces y pivotes exactos a cero tokens.

## Ejemplos

«resume este PDF y dime las cifras clave» · «agrupa estas ventas por mes y dime el líder»

## Límites

Un PDF escaneado sin texto se declara como tal; no se finge haberlo leído.

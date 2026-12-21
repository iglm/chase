---
name: datos-y-analitica
metadata:
  version: "1.0.0"
  publisher: chase
  category: Datos
  requires_cloud: "opcional"
  adapted_from: google/skills (Apache-2.0)
description: >-
  Consulta datos grandes con costo estimado, límite y resultado verificable. Use when analyzing sales, visits, inventory or web analytics at scale. Don't use for small tables Chase already handles locally.
trigger: analiza mis ventas, bigquery, analítica web, cuántas visitas
---

# datos-y-analitica

Patrones BigQuery y Analytics adaptados: primero local y gratis; si el dato vive en la nube, estimar costo antes de consultar, limitar filas, guardar la consulta y citar la fuente. El cálculo exacto lo hace código, el modelo solo explica.

## Ejemplos

«cuántas visitas tuvo mi página este mes y de dónde vinieron?»

## Límites

Nunca correr una consulta cara sin estimar y confirmar; datos de clientes no salen sin permiso del dueño.

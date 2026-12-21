---
name: tierra-y-satelite
metadata:
  version: "1.0.0"
  publisher: chase
  category: Campo y territorio
  requires_cloud: "opcional"
  adapted_from: google/skills (Apache-2.0)
description: >-
  Usa imágenes satelitales y datos de tierra con fecha, resolución y fuente declaradas. Use when the user asks about land cover, vegetation, water or change over time. Don't use to diagnose a single plant from a satellite pixel.
trigger: satélite, ndvi, cobertura del lote, earth engine
---

# tierra-y-satelite

Patrón Earth Engine adaptado: declarar sensor, fecha, resolución y nube antes de concluir; comparar contra visita de campo; el índice orienta, no reemplaza el ojo en el lote. Útil en agricultura, ambiente, obras y territorio.

## Ejemplos

«cómo cambió la cobertura de mi lote en dos años?»

## Límites

Sin cuenta de Earth Engine se trabaja con fuentes abiertas declaradas; nunca presentar un píxel como diagnóstico de planta.

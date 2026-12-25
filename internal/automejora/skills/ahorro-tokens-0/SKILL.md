---
name: ahorro-tokens-0
description: Reduce tokens y ruido antes de invocar modelos usando normalización, deduplicación, recorte cabeza+cola y TOON medido
trigger: ahorrar tokens, compactar texto, comprimir salida, menos tokens, toon
---

# ahorro-tokens-0

Primero comprime y mide a 0 tokens (`compactar texto:`, `chase compact`, `herramienta_toon`, `herramienta_compresion`). Reporta siempre bytes/tokens reales ahorrados antes y después; no inventes porcentajes.

## Ejemplos

«compactar texto: <log largo con líneas repetidas>»

## Límites

No recortar líneas con `error`, `fail`, `panic`, rutas de archivo ni hashes SHA-256 sin avisar.

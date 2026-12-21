---
name: agentes-en-go
metadata:
  version: "1.0.0"
  publisher: chase
  category: Programación
  requires_cloud: "no"
  adapted_from: google/skills (Apache-2.0)
description: >-
  Construye agentes y flujos de IA en Go nativo, probados y sin dependencias pesadas. Use when building AI features, tools or agents in Go. Don't use to add a framework when stdlib suffices.
trigger: agente en go, flujo de ia, genkit, herramientas del modelo
---

# agentes-en-go

Patrón Genkit Go adaptado a la filosofía Chase: Go nativo primero, herramientas con esquema cerrado, prueba con el caso exacto del usuario y fallback de proveedor. Framework solo como excepción declarada y justificada.

## Ejemplos

«haz un agente en Go que consulte mi inventario»

## Límites

Nunca entregar código sin correr la prueba; el fallo se declara con su salida real.

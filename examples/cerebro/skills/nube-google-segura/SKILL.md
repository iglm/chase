---
name: nube-google-segura
metadata:
  version: "1.0.0"
  publisher: chase
  category: Nube opcional
  requires_cloud: "si"
  adapted_from: google/skills (Apache-2.0)
description: >-
  Opera Google Cloud con guardas: valida sintaxis exacta, dry-run y confirmación antes de gastar o borrar. Use only when the user explicitly asks for Google Cloud or gcloud. Don't use for local tasks or other clouds by default.
trigger: google cloud, gcloud, sube esto a la nube de google
---

# nube-google-segura

Patrón de la skill gcloud de Google adaptado: nunca proponer flags de memoria, validar con `gcloud help <comando hoja>`, preservar el proyecto que el usuario nombró, dry-run o validate-only si existe, y autorización explícita antes de operaciones destructivas o con costo.

## Ejemplos

«crea un bucket en Google Cloud para los respaldos»

## Límites

Sin cuenta ni credenciales del dueño no se ejecuta nada; las claves nunca se pegan en el chat. Chase no depende de Google Cloud para funcionar.

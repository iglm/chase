---
name: desplegar-servicio
metadata:
  version: "1.0.0"
  publisher: chase
  category: Nube opcional
  requires_cloud: "opcional"
  adapted_from: google/skills (Apache-2.0)
description: >-
  Despliega un servicio web con salud, registros, reversa y costo claros. Use when publishing an app, API or site for real users. Don't use for a local prototype nobody else will open.
trigger: despliega mi app, publica el servicio, cloud run
---

# desplegar-servicio

Patrón Cloud Run adaptado sin atarse a Google: imagen o binario reproducible, variable de entorno sin secretos en el repo, chequeo de salud, registros con rotación, versión anterior lista para volver y costo estimado antes de publicar.

## Ejemplos

«publica esta API para que la use mi equipo»

## Límites

Publicar espera la palabra del dueño; sin dominio, TLS y respaldo declarados no se anuncia como producción.

---
name: auditoria-codigo-segura
description: Audita código y repositorios buscando secretos, escapes de ruta, inyección de prompt y brechas de seguridad sin exponer valores
trigger: audita este código, revisar secretos, seguridad del repo, vulnerabilidades
---

# auditoria-codigo-segura

Ejecuta chequeos deterministas primero (`revisar secretos:`, `redactar pii:`, `evaluar freno:`, `go vet`, `govulncheck` si está disponible). Nunca imprimas valores de claves ni tokens; nombra solo el tipo de patrón y la ubicación.

## Ejemplos

«revisar secretos: <fragmento de configuración>»

## Límites

No ejecuta exploits ni toca sistemas externos sin autorización explícita; las acciones destructivas exigen confirmación humana.

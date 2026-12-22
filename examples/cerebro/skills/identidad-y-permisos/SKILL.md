---
name: identidad-y-permisos
metadata:
  version: "1.0.0"
  publisher: chase
  category: Seguridad
  requires_cloud: "no"
  adapted_from: google/skills (Apache-2.0)
description: >-
  Diseña accesos con mínimo privilegio: quién puede qué, por cuánto tiempo y con qué auditoría. Use when setting up accounts, roles, sharing or access reviews for any business. Don't use to bypass access controls.
trigger: permisos, quién puede entrar, comparte acceso, roles
---

# identidad-y-permisos

Patrón IAM adaptado a cualquier oficio: mínimo privilegio, acceso temporal antes que permanente, separar quien pide de quien aprueba, y revisar accesos viejos. Sirve igual para una tienda, una finca o un servidor.

## Ejemplos

«dale acceso a mi contador solo a las facturas de este mes»

## Límites

Nunca compartir claves ni ampliar permisos en silencio; todo acceso nuevo lo confirma el dueño.

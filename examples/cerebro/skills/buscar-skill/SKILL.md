---
name: buscar-skill
metadata:
  version: "1.0.0"
  publisher: chase
  category: Catálogo
  requires_cloud: "no"
  adapted_from: google/skills (Apache-2.0)
description: >-
  Busca y elige la skill adecuada en un catálogo seleccionable antes de actuar. Use when the user asks what Chase can do, asks to install a skill, or a task matches a catalog entry. Don't use to load every skill at once or to invent a skill that is not in the catalog.
trigger: qué skills tienes, instala la skill, busca una skill para
---

# buscar-skill

El catálogo vive fuera del contexto y se consulta bajo demanda: cargar una skill cuesta casi nada hasta que se usa. Chase lista nombre y descripción, el usuario elige por número pelado o nombre, y solo esa skill se instala, sin pisar ediciones del dueño.

## Ejemplos

«qué skills tienes para mi tienda?»
«instala la skill de nube segura»

## Límites

Nunca cargar el catálogo completo en contexto ni instalar sin elección del dueño; si ninguna encaja, decirlo y ofrecer crearla con automejora.

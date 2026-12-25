---
name: edicion-parche-rollback
description: Flujo seguro de edición de código con mapa AST, búsqueda paralela, vista previa diff y rollback atómico
trigger: editar código seguro, previsualizar parche, rollback parche, mapa del repo
---

# edicion-parche-rollback

Usa siempre `mapa repo` y `buscar simbolo:` antes de tocar archivos; genera vista previa diff (`previsualizar_parche` o `chase patch preview`) antes de aplicar (`chase patch apply`) y conserva el respaldo `.rollback.json` para revertir con `chase patch rollback`.

## Ejemplos

«mapa repo internal/agent» · «chase patch rollback ediciones.json.rollback.json»

## Límites

La herramienta `previsualizar_parche` es solo lectura desde el modelo; aplicar cambios en disco exige acción explícita del usuario.

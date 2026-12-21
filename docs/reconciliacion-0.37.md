# Acta de reconciliación — Chase 0.37 (2026-12-20 noche)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

## Hechos verificados

- `c7b04e33` «Chase 0.31: cierre conjunto oleadas 5-9, README y conteo
  honesto» publicó las oleadas 5 a 9 (151 archivos, +27.213 líneas,
  catálogo 132 entradas / 251 nombres) con CI en verde (test, race, apk,
  sbom y descarga en success). El verificador en frío dictaminó PASA sobre
  ese commit y NO PASA sobre el main posterior.
- `24f3c936` «Chase 0.31: /status y /restart reales y set completo de
  comandos» se subió desde un clon anterior a las oleadas y, al diferir
  contra `origin/main`, eliminó 132 archivos (121 de oleadas,
  `internal/agent/oleadas56789.go` y el cableado, −27.215 líneas),
  reutilizando el número 0.31. Su CI quedó en rojo (test y race failure).
- Encima se publicaron `f344d299` «Chase 0.32: gestión general» (CI en
  rojo), `bf292c7` «Chase 0.33: herramientas locales fortalecidas»
  (catálogo 128/247, CI en rojo), la reconciliación parcial `6a0a080`
  «Chase 0.34» con oleadas restauradas, `6cdc5f0` «Chase 0.35: /model
  acepta el número pelado» y la serie Excel `ef411c2`–`5a5b3c5`
  «Chase 0.36», que volvió a pisar frentes al subir desde bases viejas.
  Causa raíz común: subir un árbol diferido contra `origin/main` desde un
  clon desactualizado convierte todo lo nuevo ajeno en borrado.

## Reconciliación

- `0f6d5e6` «Chase 0.37: árbol reconciliado sin perder frentes» deja un
  solo árbol sobre el HEAD vigente con todos los frentes: oleadas 5 a 9
  (`internal/nucleo`, `internal/cienciageneral`, `internal/campovivo`,
  `internal/datosgis`, `internal/autonomia`,
  `internal/agent/oleadas56789.go`, `internal/tools/oleada5.go` a
  `oleada9.go` y su cableado en agente, herramientas y catálogo), comandos
  con `/status` y `/restart` reales, gestión general
  (`herramienta_gestion` y respaldo determinista), herramientas locales
  fortalecidas con descubrimiento sin modelo, `/model` con número pelado
  y Excel de precios con el HTTP 400 local reparado. La colisión de
  numeración se resuelve subiendo a la siguiente versión coherente, 0.37.
- Catálogo real calculado del código (`ToolCounts()` y generador
  `scripts/generar-catalogo-herramientas.go -check`): **133 entradas**,
  maestro de 120, 0 solapes, **252 nombres invocables**. El README en los
  10 idiomas declara 133/252 y el comentario de `internal/tools/tools.go`
  queda corregido de 236/117 a 252/133 en el commit de esta acta.
- Reparaciones del CI rojo heredado: race de inicialización perezosa de
  gestión, pedido compuesto memoria+cálculo sin secuestro, ayuda general
  con enjambre y límites declarados, y batería de herramientas sin exigir
  determinismo a ejemplos de red viva.

## Evidencia

- CI de `0f6d5e6` en destino: test, race, apk, sbom y descarga en
  success (verificado por la API de GitHub, check-runs del commit).
- Servidor `srv1825270` desplegado en Chase 0.37 y verificado en destino:
  `/opt/chase/chase -version` responde «Chase 0.37» y los servicios
  `chase-api`, `chase-telegram`, `chase-whatsapp` y `chase-scheduler`
  están activos.
- Instaladores e ISO no se tocaron en toda la reconciliación: siguen en
  espera de la palabra de Lucas («no lo hagas aun» vigente).

## Regla que queda

Ningún frente sube desde un clon sin refrescar: antes de publicar se
hace fetch de `origin/main`, se difiere el árbol contra ese HEAD y se
verifica que el diff no borre archivos ajenos; si el HEAD avanzó, se
reconcilia sobre el HEAD nuevo y la versión sube a la siguiente
coherente. Detalle de la versión: [version-0.37.md](version-0.37.md).

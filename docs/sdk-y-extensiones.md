# SDK, API pública y extensiones verificadas (ideas 91–93)

## API pública (92) — ya existe, aquí se declara el contrato
- `POST /v1/chat/completions` y `GET /v1/models` (forma OpenAI) en
  `internal/desktop/openai_api.go`; Bearer `CHASE_AGENT_API_TOKEN`,
  sin token solo loopback. Modelos estrictos: `chase`, `chase-strong`.
- CLI agente JSON Lines (`chase agent`) con sesión por línea.
- Paridad de canales probada por la misma batería
  (`internal/canal.Bateria`, ver `docs/matriz-canales.md`).
- Sandbox para integradores: canal simulado (`internal/canal`) con
  allowlist, dedup y cercado, sin cuentas ni red.

## Extensiones y flujos (91, 93)
Todo plugin/flujo compartido trae manifiesto (`internal/extensiones`):
nombre, versión `X.Y.Z`, autor (procedencia obligatoria), permisos de
una lista cerrada (`leer-notas`, `escribir-notas`, `leer-archivos`,
`red`, `enviar-mensajes`, `gastar`, `borrar`) y `sha256` del contenido.
`Validar` rechaza permisos desconocidos y manifiestos sin hash;
`VerificarHash` comprueba el contenido; `RiesgoAlto` (gastar/enviar/
borrar) exige confirmación reforzada (idea 66). Instalar o publicar
sigue siendo acción expresa del dueño: nada se instala solo.
Ejemplo versionado: `examples/flujos/riego-por-umbral.json`.

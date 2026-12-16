# Conectores, MCP y CLI diversos

Chase trae un registro único de conectores, servidores MCP y CLI
locales (`internal/connectors`), el mismo en terminal, desktop,
Android, Termux y Linux. Nada es obligatorio: sin configurar
ninguno, Chase sigue completo en local y lo frecuente cuesta
0 tokens. Listar nunca gasta tokens.

## Ver la lista

- Chat (terminal, desktop, Android, Telegram): `conectores`,
  `lista mcp`, `lista cli`, `qué conectores tienes`.
- Terminal: `chase connectors`, `chase connectors mcp`,
  `chase connectors cli`.
- Desktop: botón **Conectores** con tarjetas y estado real de
  cada entrada; botones **Probar**, **Usar en el chat**,
  **Incluir/activar**, **Apagar/activar** y **Borrar** (solo los
  tuyos), buscador con texto libre (`correo`, `nube`, `git`…) y
  formulario **＋ Incluir conector / MCP**. Endpoints locales
  `/api/connectors` (+ `/save`, `/delete`, `/test`), solo
  127.0.0.1 con token de sesión.
- Android: botón **Conectores/MCP** y campos en Configurar para
  GemBridge MCP y conectores JSON (guardados cifrados).

La lista dice, por equipo, qué está activo, configurado,
instalado, sin configurar, en plantilla apagada o no aplica aquí.

## Qué trae

- **Conectores**: manos locales/archivos, memoria cerebro, web,
  documentos/agenda/notas/correo local, Telegram, WhatsApp,
  GitHub API, Zenodo, X y Facebook por API oficial, RSS, y voz/OCR
  en Android.
- **MCP**: GemBridge HTTP, MCP HTTP genérico, MCP stdio genérico
  y plantillas apagadas Filesystem, GitHub, Memory, Fetch y
  SQLite. Chase nunca instala ni arranca una plantilla que el
  dueño no activó en su configuración.
- **CLI local detectado**: git, gh, go, python3, node, npm,
  ffmpeg, pandoc, LibreOffice, sqlite3, jq, docker, adb,
  Termux:API, winget y brew, según la plataforma.

## Configurar MCP propios

En `chase.env` (600) o en Android Configurar:

```text
CHASE_CONNECTORS_JSON=[{"id":"mi-mcp","name":"Mi MCP","kind":"mcp","transport":"mcp-http","url":"https://ejemplo.com/mcp","token_env":"MI_MCP_TOKEN"}]
CHASE_CONNECTORS_FILE=/ruta/connectors.json
```

El archivo acepta una lista JSON o `{"connectors":[...]}`. Un
MCP stdio usa `command` + `args` (sin shell) y `env_from` con los
nombres de variables a heredar; los secretos viven en el entorno,
nunca en la lista. `tools` fija una allowlist exacta; sin ella,
solo herramientas de solo lectura se invocan sin confirmación.

## Usar

- `mcp gembridge` lista herramientas; `mcp <id> <herramienta>
  {"limit":5}` llama una. Si la herramienta actúa (escribe,
  envía, borra…), Chase pide tu sí primero.
- `cli git status` ejecuta un CLI catalogado con tu confirmación:
  un programa por vez, sin shell ni tuberías, tiempo límite y
  salida recortada. Shells y programas destructivos están
  prohibidos.
- En terminal explícita también: `chase mcp <id> [herramienta
  {json}]` y `chase cli <id> <args...>`.

## Por plataforma

| Plataforma | Conectores | MCP HTTP | MCP stdio | CLI |
|---|---|---|---|---|
| Desktop Windows/macOS/Linux | sí | sí | sí | sí, el instalado |
| Linux/servidor | sí | sí | sí | sí, el instalado |
| Termux | sí | sí | sí, dentro de Termux | sí, con `pkg` |
| Android APK | sí | sí | no (sandbox) | no del sistema; voz/OCR y manos de la app sí |

En Android, `127.0.0.1` es el teléfono: un MCP en tu computador
se conecta por su URL alcanzable (por ejemplo GemBridge), no por
localhost del PC.

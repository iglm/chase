# Cosecha de ideas: Hermes, OpenClaw, OpenCode, Claude y livianos

[Español](cosecha.md) · [English](cosecha.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Revisión 2026-12-15 (estrellas/licencia por API de GitHub ese día).
Chase cosecha **ideas**, no código: todo se reimplementa pequeño en Go,
biblioteca estándar, y solo entra si ahorra tokens o da capacidad sin
quemar. Lo que quema tokens por diseño queda fuera, aunque sea famoso.

| Proyecto | Licencia | Qué es | Idea cosechada para Chase | Qué NO tomamos y por qué |
|---|---|---|---|---|
| Hermes Agent (`NousResearch/hermes-agent`, ~272k★) | MIT (con aviso OAuth Google en forks) | Agente personal Python, canales, skills, memoria | Instalador guiado, pairing aprobado por el dueño, skills, heartbeat | Cargar historial + 87 skills + herramientas en cada turno: es el quema-tokens que Chase evita |
| OpenClaw (`openclaw/openclaw`, ~396k★) | MIT | Gateway TypeScript multicanal, memoria Markdown, cron, heartbeat | Memoria en archivos planos, cron propio, heartbeat determinista, allowlist por canal | Gateway pesado Node y shell/browser como ruta por defecto |
| OpenCode (`anomalyco/opencode`, MIT) | MIT | Agente de código, permisos allow/ask/deny, subagentes, compactación, MCP | **Permisos allow/ask/deny en un solo punto** (`CHASE_PERMISSIONS`), agentes por niveles de costo, MCP opcional (GemBridge) | TUI/monorepo enorme; compactación con modelo (Chase no arrastra historial) |
| Claude Code (`anthropics/claude-code`, ~159k★) | Sin licencia abierta en el repo (propietario) | Agente de código de Anthropic | Solo ideas públicas: SKILL.md con divulgación progresiva, memoria índice, subagentes que devuelven resumen, hooks deterministas | Ningún código ni texto: sin licencia abierta no se copia nada |
| jcode (`1jehuang/jcode`, ~23k★) | MIT | Harness Rust liviano | Proceso liviano, memoria semántica opcional, sesiones baratas | Rust: Go ya es el lenguaje de la casa y compila a un binario |
| PicoClaw (`sipeed/picoclaw`, ~30k★) / ZeroClaw (`zeroclaw-labs/zeroclaw`, Apache-2.0) | MIT / Apache-2.0 | Agentes personales mínimos Go/Rust | Binario único, hardware barato, canales con allowlist | Reemplazar el cerebro propio por el suyo |
| Agent Reach (`Panniantong/Agent-Reach`, ~120k★) | MIT | Capa Python que enruta herramientas web/sociales | La idea «ojos para internet» con canales y fallbacks | Cookies de sesión y cuentas logueadas: riesgo de baneo; Chase usa APIs oficiales |
| browser-use (~124k★) | MIT | Navegador real manejado por modelo | Mano opcional vía servidor/GemBridge para formularios | Navegar leyendo con el modelo: carísimo en tokens |
| SearXNG / Firecrawl | AGPL-3.0 | Buscador/extractor autoalojado | Servicio propio opcional por HTTP | Embeberlos: licencia AGPL y peso |

## Implementado en esta cosecha

1. **Skills con divulgación progresiva**: `cerebro/skills/<nombre>/SKILL.md`
   con `name/description/trigger`; índice de una línea, cuerpo solo si
   el tema coincide, recortado al presupuesto. Orden `skills`.
2. **Permisos allow/ask/deny**: `CHASE_PERMISSIONS=web:allow,x:ask,...`;
   `ask` exige repetir con `confirma: <orden>`, `deny` es absoluto.
3. **Heartbeat determinista**: orden `heartbeat`/`latido` y acción cron
   `heartbeat`: checklist `HEARTBEAT.md` + presupuesto + crons, 0 tokens.
4. **Doctor**: orden `doctor`, salud completa sin gastar.
5. De cosechas anteriores ya vivas: instalador guiado, pairing,
   memoria cerebro BM25, GemBridge opcional con lease para Gemini,
   web/fetch nativo, X/Facebook oficiales y cron seguro sin shell.

## Pendiente con criterio

- Compactación de sesión: solo si Chase algún día arrastra historial;
  hoy no lo hace, y esa es su mayor ventaja.
- Navegador real: solo como mano opcional en servidor, nunca por defecto.
- Más canales (Discord/Slack/Signal): uno por vez, con allowlist y
  pairing, cuando el dueño lo pida.

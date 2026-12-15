# GemBridge opcional: manos en el servidor, sin dependencia

[Español](gembridge.md) · [English](gembridge.en.md)

Chase puede usar un servidor **GemBridge** (MCP) en la máquina del
dueño como manos poderosas: consultar la cola, el estado y otras
herramientas de solo lectura sin cargar catálogos ni historial en el
prompt. Es **opcional por diseño**: sin configuración, caído o lento,
Chase sigue respondiendo en local (router determinista + memoria
cerebro + modelo con presupuesto). Nunca depende totalmente del
servidor.

## Activar (solo entorno, nunca archivos)

```bash
export CHASE_GEMBRIDGE_URL=https://gembridge.example.com/mcp
export CHASE_GEMBRIDGE_TOKEN=<token>   # opcional, según tu GemBridge
# opcionales:
export CHASE_GEMBRIDGE_TIMEOUT_MS=5000
export CHASE_GEMBRIDGE_TOOLS=workflow_queue_list,workflow_status
```

Sin `CHASE_GEMBRIDGE_URL`, la integración está apagada.

## Uso (explícito, 0 tokens de modelo)

```text
gembridge: estado
gembridge: workflow_queue_list
gembridge: workflow_queue_list {"limit":5}
```

Las preguntas normales **nunca** tocan el servidor: el puente solo
se usa cuando el mensaje empieza por `gembridge:`.

## Encargos grandes para Gemini

Además de consultar, Chase deja tareas grandes en el espacio
conjunto (`CHASE_SHARED_DIR`): Gemini las reclama con lease
atómico, las ejecuta y entrega con evidencia; Chase verifica.
Protocolo completo en [encargos.md](encargos.md).

## Seguridad y fallback

- **Solo lectura por defecto:** se invocan herramientas con verbos de
  lectura (`list`, `get`, `read`, `search`, `status`, `brief`…) y se
  rechaza cualquier nombre con verbos de escritura/ejecución
  (`delete`, `write`, `exec`, `send`, `claim`…). Una lista explícita
  en `CHASE_GEMBRIDGE_TOOLS` reemplaza la heurística y es decisión
  del dueño.
- **Timeout corto** (5 s por defecto) y **circuit breaker**: tras un
  fallo, Chase no vuelve a marcar al servidor durante 30 s.
- **Fallback local siempre:** si GemBridge no está configurado, no
  responde o la herramienta falla, Chase contesta desde su memoria
  cerebro local y lo dice en la respuesta (`gembridge-fallback`).
- **Salida truncada** a 6000 bytes: una respuesta gigante del
  servidor no puede inflar el contexto ni el mensaje del canal.
- **Token solo por entorno**, jamás en repo, archivos ni chat.
- Cliente MCP streamable-HTTP (JSON-RPC 2.0, respuestas JSON o SSE),
  solo biblioteca estándar de Go, sin dependencias nuevas.

## Producción en el servidor del dueño (2026-12-15)

Cuando Chase corre en el mismo servidor que GemBridge, la ruta
recomendada es local, sin salir a internet ni reemparejar nada:
`CHASE_GEMBRIDGE_URL=http://127.0.0.1:8788/mcp`, token bearer solo
en el entorno del servicio (600) y lista explícita de solo lectura
en `CHASE_GEMBRIDGE_TOOLS` (cola/estado/salud; nada de
`exec`/`write`/`delete`). `gembridge: estado` lista solo las
herramientas invocables, no todo el catálogo del servidor. La
búsqueda web en ese servidor usa su SearXNG propio publicado solo
en localhost (`CHASE_SEARXNG_URL=http://127.0.0.1:18080`, formato
JSON activo); ver [internet-social-cron.md](internet-social-cron.md).
Sin servidor, Chase sigue completo en local: esto es un extra,
nunca un requisito.

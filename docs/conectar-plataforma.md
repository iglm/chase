# Conectar Chase a tu plataforma (API o CLI)


> **Lo fácil:** dile **`/api`** a Chase (Telegram o terminal, solo el dueño) y él genera el token, arranca la API y te responde el bloque listo para pegar en el formulario. Dile **`/cli`** y te da el comando listo. Lo de abajo es el camino manual.
[Español](conectar-plataforma.md) · [English](conectar-plataforma.en.md)

Chase se conecta a plataformas multi-agente por las dos vías que esas
plataformas suelen ofrecer: **API compatible con OpenAI** y **CLI
local**. Esta guía describe el formulario típico de esas plataformas
—una pantalla «External API / Local CLI Agents» con pestañas
«OpenAI API» y «Local CLI». En API los campos son *Display name*,
*Base URL*, *API key*, *Model name* y *Supports Vision*, con
botones *Fetch Models*, *Save agent* y *Done*. En CLI los campos
van separados: *Display name*, *Command*, *Arguments* y
*Working directory*, con botón *Save agent*. Abajo va qué escribir
en cada campo, paso a paso.

## Vía 1: OpenAI API (recomendada si Chase corre en un servidor)

### 1. Enciende la API de Chase con un token

En la máquina donde corre Chase (tu servidor, tu PC, una Raspberry):

```bash
export CHASE_AGENT_API_TOKEN="$(openssl rand -hex 24)"
export CHASE_API_ADDR="0.0.0.0:18787"
chase api
```

- El token lo generas tú con `openssl rand -hex 24` (o cualquier
  generador de secretos). Guárdalo en tu gestor de contraseñas:
  es la llave que la plataforma usará para hablar con Chase.
- `CHASE_API_ADDR` es la dirección y puerto donde escucha. El
  ejemplo usa el puerto `18787`; puedes usar otro libre.
- Sin token, `chase api` solo responde en loopback (la misma
  máquina) y se niega a escuchar fuera de ella. Con token, exige
  `Authorization: Bearer <token>` en cada llamada.

Para dejarlo corriendo como servicio en Linux con systemd:

```ini
# /etc/systemd/system/chase-api.service
[Unit]
Description=Chase API OpenAI-compatible
After=network.target

[Service]
EnvironmentFile=/etc/chase/chase.env
ExecStart=/opt/chase/chase api
Restart=always

[Install]
WantedBy=multi-user.target
```

con `CHASE_AGENT_API_TOKEN=...` y `CHASE_API_ADDR=...` dentro de
`/etc/chase/chase.env` (permisos `600`), y luego
`systemctl enable --now chase-api`.

### 2. Rellena el formulario de la plataforma

En la plataforma, abre **API / CLI agents**, deja la pestaña
**OpenAI API** activa y escribe:

| Campo del formulario | Qué escribir |
|---|---|
| Display name | `Chase` |
| Base URL | `http://IP-DE-TU-SERVIDOR:18787/v1` |
| API key | el token `CHASE_AGENT_API_TOKEN` que generaste |
| Model name | `chase` (único modelo; Chase escala solo según dificultad) |
| Supports Vision | sin marcar (Chase no declara visión por esta vía) |

La **Base URL** es la dirección de tu servidor tal como la ve el
dispositivo donde corre la plataforma. Ejemplos:

- Misma máquina: `http://127.0.0.1:18787/v1`
- **En el móvil, usa la URL pública HTTPS**:
  `https://chase.tudominio.com/v1`. Una IP privada (Tailscale
  `100.x.x.x` o LAN `192.168.x.x`) **no llega** desde datos
  móviles si el teléfono no está dentro de esa red privada: la
  plataforma da «error sending request». Si defines
  `CHASE_PUBLIC_API_URL=https://chase.tudominio.com/v1` en tu
  `chase.env`, el comando `/api` te da esa dirección desde el
  principio, antes que cualquier IP privada.
- Red privada Tailscale: `http://100.x.x.x:18787/v1` (solo si
  el dispositivo donde corre la plataforma está dentro de tu
  Tailscale).
- Red local de casa: `http://192.168.1.50:18787/v1`
- Con dominio y HTTPS (proxy inverso): `https://chase.tudominio.com/v1`

Fíjate en que la Base URL termina en `/v1`: la plataforma añade
`/chat/completions` y `/models` detrás, como con OpenAI.

### 3. Fetch Models y Save

1. Pulsa **Fetch Models**: la plataforma llama a
   `GET /v1/models` con tu token y debe listar solo
   `chase`. Si aparece, la conexión y el token están bien.
2. Elige `chase`, el único modelo: la escalación al nivel
   fuerte es automática según la dificultad de cada tarea.
3. Pulsa **Save agent** y luego **Done**. Chase aparece como un
   agente más y puedes meterlo en chats de grupo con los demás.

### Qué pasa por dentro

La plataforma manda `POST /v1/chat/completions` en formato OpenAI
(`model`, `messages`, opcional `"stream": true` para streaming
SSE) y Chase responde en ese mismo formato, con `usage` real de
su contabilidad. La sesión se mantiene por el campo `user` del
body o el header `X-Chase-Session`, así el hilo con Chase conserva
contexto entre turnos.

Prueba manual equivalente, sin plataforma:

```bash
curl http://IP-DE-TU-SERVIDOR:18787/v1/chat/completions \
  -H "Authorization: Bearer $CHASE_AGENT_API_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"model":"chase","user":"mi-plataforma","messages":[{"role":"user","content":"hola, ¿qué sabes hacer?"}]}'
```

## Vía 2: Local CLI (si la plataforma corre en la misma máquina)

Si la plataforma puede lanzar comandos locales (pestaña
**Local CLI** del formulario), el comando agente de Chase es:

```bash
chase agent
```

Es un proceso vivo que habla **JSON Lines**: una línea JSON entra,
una línea JSON sale, y recuerda el hilo entre turnos.

```text
→ {"message":"hola","session":"mi-plataforma"}
← {"reply":"...","route":"cheap","input":10,"output":5,"session":"cli:mi-plataforma"}
→ {"message":"¿y qué más sabes hacer?","session":"mi-plataforma"}
← {"reply":"...","route":"cheap","input":20,"output":40,"session":"cli:mi-plataforma"}
```

En el formulario, pestaña **Local CLI**, copia cada campo por
separado:

| Campo del formulario | Qué escribir |
|---|---|
| Display name | `Chase` |
| Command | `chase` |
| Arguments | `agent` |
| Working directory | vacío |

Ojo: no escribas `chase agent` junto en *Command*; el comando y
el argumento van en campos separados. Si la plataforma no
encuentra `chase` en el `PATH`, en *Command* pon la ruta completa
al binario, por ejemplo `/opt/chase/chase`, y deja *Arguments*
igual en `agent`. Luego pulsa **Save agent**.

Y para integraciones simples de una sola pregunta, el one-shot de
siempre:

```bash
chase "tu mensaje"
```

## Seguridad (léelo antes de exponer nada)

- **El token nunca va a GitHub** ni a ningún repo, captura o chat
  público. Vive en el archivo de entorno de tu servidor
  (permisos `600`) y en el campo API key de tu plataforma.
- **Nunca expongas la API sin token.** Sin token Chase solo
  escucha en loopback, a propósito.
- **Red privada primero**: Tailscale u otra VPN, o tu red local.
  Es la forma recomendada de conectar el teléfono con el servidor.
- Si necesitas acceso desde internet, pon un **proxy inverso con
  HTTPS** (Caddy, nginx) delante y usa la URL `https://.../v1`;
  nunca publiques el puerto en claro con el token viajando sin
  cifrar.
- Quien tenga el token puede hablar con tu Chase y gastar tus
  tokens de modelo: trátalo como una contraseña y rótalo
  generando uno nuevo si se filtra.

## Si algo falla

- *Fetch Models* no lista nada: revisa que `chase api` esté
  corriendo, que la Base URL termine en `/v1`, que el puerto sea
  el de `CHASE_API_ADDR` y que el dispositivo alcance esa IP
  (misma red o Tailscale conectado en ambos lados).
- Error 401: el API key del formulario no coincide con
  `CHASE_AGENT_API_TOKEN` del servidor.
- Responde en la misma máquina pero no desde el teléfono: casi
  seguro la Base URL lleva `127.0.0.1`; usa la IP Tailscale o la
  IP de red local del servidor.

Volver al [README](../README.md).

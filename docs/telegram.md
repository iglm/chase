# Canal Telegram de Chase

[Español](telegram.md) · [English](telegram.en.md)

Chase atiende por Telegram con long polling (solo biblioteca estándar
de Go), chats privados únicamente y una lista blanca de IDs que falla
cerrado: si tu ID no está en la lista, Chase no gasta ni un token
contigo.

## Lo indispensable: un bot propio

Un token de bot solo puede ser consultado por un proceso. Si Chase
usara el token de Hermes o de cualquier otro bot en marcha, Telegram
respondería `409 Conflict` a los dos y ambos fallarían. Por eso Chase
necesita su propio bot:

1. En Telegram, habla con **@BotFather** y envía `/newbot`.
2. Nombre visible: `Chase`. Usuario: el que esté libre, por ejemplo
   `chase_lucasmateo_bot` (debe terminar en `bot`).
3. BotFather te entrega un token. No lo pegues en el chat ni en
   archivos del repo: va solo en el entorno del servidor
   (`/etc/chase/chase.env`, permisos 600).
4. Enrola al dueño una sola vez, por cualquiera de estas vías:
   `CHASE_TELEGRAM_OWNER_IDS=<tu ID>` en el entorno, o en el
   servidor `chase -telegram-owner <tu ID> -ledger /var/lib/chase/ledger.jsonl`.
   Tu ID te lo dice Chase al enviarle `/start`.

## Variables de entorno

```bash
CHASE_TELEGRAM_BOT_TOKEN=<token de BotFather, solo en el servidor>
CHASE_TELEGRAM_OWNER_IDS=<ID del dueño, o varios separados por coma>
CHASE_TELEGRAM_ALLOWED_IDS=<semilla opcional de IDs aprobados>
SEVENAPI_API_KEY=<clave 7API, solo en el servidor>
```

Sin token, el canal se niega a arrancar. Sin dueño ni aprobados,
nadie entra (solo el flujo de pairing). Sin clave 7API, Chase
responde solo lo determinista y la memoria (0 tokens).

## Dar acceso: pairing aprobado por el dueño (como Hermes)

Nadie depende de Muse ni de editar el entorno para entrar:

1. La persona le escribe `/start` al bot. Chase le responde su ID y
   un **código de acceso** de 8 caracteres que vence en 30 minutos,
   y le avisa al dueño por Telegram.
2. El dueño aprueba desde su propio Telegram: `/approve <código>`
   (también vale `/approve <ID>` si conoce el ID). La persona queda
   aprobada al instante, sin reiniciar nada, y Chase le avisa.
3. Comandos del dueño: `/pending` (solicitudes), `/deny <código o
   ID>`, `/revoke <ID>`, `/users` (dueños y aprobados).
4. Lo mismo desde el servidor, sin chat: `chase -telegram-approve
   <código o ID>`, `-telegram-deny`, `-telegram-revoke <ID>`,
   `-telegram-owner <ID>`, `-telegram-users` (con el mismo
   `-ledger` del servicio para ubicar el archivo de acceso).

El estado vive en `telegram-access.json` junto al ledger (permisos
600, códigos guardados solo como hash). Los IDs del entorno siempre
cuentan y no se revocan desde el chat. Un extraño que repita
`/start` no genera códigos ni avisos nuevos mientras su solicitud
siga vigente, y hay tope de 20 solicitudes pendientes.

## Despliegue en paralelo

Chase corre como servicio propio (`deploy/chase-telegram.service`),
en `/opt/chase`, con su ledger en `/var/lib/chase`. No toca a Hermes
ni a ningún otro bot: conviven y se comparan gasto y calidad antes
de mover el canal principal.

```bash
go build -o chase ./cmd/chase
./chase -telegram -cerebro /opt/chase/cerebro -ledger /var/lib/chase/ledger.jsonl
```

## Seguridad

- Solo chats privados; grupos ignorados.
- La allowlist se revisa antes de cualquier llamada al modelo.
- `/start` de un desconocido solo abre el pairing (su ID + código
  efímero). Todo lo demás de extraños se ignora en silencio, y el
  pairing nunca llega al modelo: 0 tokens.
- Presupuesto duro y ledger siguen aplicando igual que en la CLI.

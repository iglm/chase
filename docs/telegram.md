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
4. Escríbele `/start` a tu bot nuevo. Como todavía no estás en la
   lista, Chase te responde solo con tu ID numérico de Telegram.
5. Agrega ese ID a `CHASE_TELEGRAM_ALLOWED_IDS` en el entorno y
   reinicia el servicio. Desde ahí ya te atiende.

## Variables de entorno

```bash
CHASE_TELEGRAM_BOT_TOKEN=<token de BotFather, solo en el servidor>
CHASE_TELEGRAM_ALLOWED_IDS=<tu ID numérico, o varios separados por coma>
SEVENAPI_API_KEY=<clave 7API, solo en el servidor>
```

Sin token, el canal se niega a arrancar. Sin IDs en la lista, nadie
entra. Sin clave 7API, Chase responde solo lo determinista y la
memoria (0 tokens).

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
- `/start` de un desconocido solo revela su propio ID, para que el
  dueño lo enrole. Todo lo demás de extraños se ignora en silencio.
- Presupuesto duro y ledger siguen aplicando igual que en la CLI.

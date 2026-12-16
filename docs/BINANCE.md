# Binance en Chase (Spot, solo lectura por defecto)

Chase trae un cliente Binance nativo en Go (biblioteca estándar,
sin SDKs externos, sin shell, 0 tokens de modelo):
`internal/binance`. Sirve para consultar precios, saldos y órdenes
y para validar órdenes de prueba. **No es un bot de trading** y en
el chat nunca pone órdenes reales ni retira fondos.

## Herramientas (chat, 0 tokens)

| Herramienta | Ejemplo | Qué hace |
|---|---|---|
| `binance_ping` | «estado de binance» | Conectividad, latencia y desfase de reloj |
| `binance_price` | «precio binance BTCUSDT ETHUSDT» | Precio y variación 24h (público, sin clave) |
| `binance_balance` | «saldo binance» | Saldos Spot ≠ 0 con estimado en USDT |
| `binance_orders` | «órdenes binance BTCUSDT» | Órdenes abiertas e historial reciente |
| `binance_order_test` | `binance_order_test BTCUSDT BUY MARKET 0.001` | Valida una orden en `/api/v3/order/test`; no ejecuta nada |

## Guardarraíles en código (no en prompts)

- **Testnet por defecto**: `BINANCE_ENV=testnet`
  (`https://testnet.binance.vision`). Mainnet solo si pones
  `BINANCE_ENV=mainnet` (`https://api.binance.com`).
- **Solo lectura por defecto**: `BINANCE_READ_ONLY=true` bloquea
  todo POST/DELETE de trading. La única excepción es
  `/api/v3/order/test`, que valida sin ejecutar.
- **Retiros siempre bloqueados**: cualquier endpoint de retiro
  (`/sapi/v1/capital/withdraw/*`) se rechaza en el cliente aunque
  tu clave tuviera ese permiso. Los retiros se hacen a mano.
- **Trading real** (fuera del chat) exige todo a la vez:
  `BINANCE_READ_ONLY=false`, `BINANCE_DRY_RUN=false` (dry-run es
  el defecto), `BINANCE_MAX_ORDER_USDT`, `BINANCE_DAILY_LIMIT_USDT`
  y `BINANCE_ALLOWED_SYMBOLS`. Si falta algo, no sale la orden.
- **Secretos redactados**: la clave, el secreto y la firma nunca
  aparecen en errores, registros ni respuestas; si Binance refleja
  algo sensible en un error, Chase lo reemplaza por `[redactado]`.
- **Rate limits**: ante 429/418 Chase espera con backoff seguro
  (respeta `Retry-After`, con tope) solo en consultas y en la
  orden de prueba; una orden real nunca se reintenta a ciegas.
- **Reloj sincronizado**: el desfase contra la hora del servidor
  se mide y se aplica a `timestamp`/`recvWindow` al firmar
  (HMAC-SHA256).

## Crear la clave segura en Binance

1. En Binance: Perfil → API Management → Create API.
2. Permisos: **solo lectura** (Enable Reading). Si algún día
   habilitas Spot, que sea sin retiros: **nunca** actives
   «Enable Withdrawals» para la clave de Chase.
3. Restricción de IP: limita la clave a la IP de tu equipo o
   servidor siempre que puedas.
4. Guarda clave y secreto solo en tu entorno o en un archivo
   local **fuera del repo** con permisos `0600`. Nunca los pegues
   en el chat, en GitHub ni en un `.env` del repositorio.

## Configuración (Ubuntu)

Opción A, variables de entorno de tu sesión/servicio:

```sh
export BINANCE_ENV=testnet
export BINANCE_READ_ONLY=true
export BINANCE_API_KEY="tu-clave"
export BINANCE_API_SECRET="tu-secreto"
```

Opción B, archivo local `0600` fuera del repo:

```sh
install -m 600 /dev/null ~/.config/chase/binance.env
# edita el archivo con BINANCE_API_KEY=... y BINANCE_API_SECRET=...
export BINANCE_ENV_FILE="$HOME/.config/chase/binance.env"
```

Chase rechaza el archivo si tiene permisos más abiertos que
`0600`. Las variables del entorno ganan sobre el archivo.

Variables completas:

| Variable | Defecto | Uso |
|---|---|---|
| `BINANCE_ENV` | `testnet` | `testnet` o `mainnet` |
| `BINANCE_API_KEY` / `BINANCE_API_SECRET` | — | Credenciales (nunca en el repo) |
| `BINANCE_ENV_FILE` | — | Archivo local `0600` con las variables |
| `BINANCE_READ_ONLY` | `true` | Bloquea escritura de trading |
| `BINANCE_DRY_RUN` | `true` | Bloquea órdenes reales |
| `BINANCE_MAX_ORDER_USDT` | — | Tope por orden (trading real) |
| `BINANCE_DAILY_LIMIT_USDT` | — | Tope diario (trading real) |
| `BINANCE_ALLOWED_SYMBOLS` | — | Lista blanca, ej. `BTCUSDT,ETHUSDT` |
| `BINANCE_RECV_WINDOW_MS` | `5000` | Ventana de validez de la firma |
| `BINANCE_BASE_URL` | según entorno | Solo hosts HTTPS de Binance |

## Pruebas

`go test ./internal/binance/` cubre la firma HMAC contra el
vector oficial de Binance, precios/saldos/órdenes con servidor
simulado, backoff ante 429, redacción de secretos, retiros
bloqueados, solo-lectura, dry-run, topes y permisos del archivo.

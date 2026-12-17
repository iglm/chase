# Trading y análisis técnico en Chase

[Español](TRADING.md) · [English](TRADING.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

> **Aviso legal:** Chase es software técnico y experimental de
> código abierto. No es asesoría financiera, no promete
> rentabilidad y operar mercados conlleva riesgo de pérdida.
> El modo por defecto es seguro: testnet, solo lectura y papel.

## Estado veraz por pieza

| Pieza | Estado |
|---|---|
| Cliente Binance Spot nativo (`internal/binance`) | **Implementado y probado en el árbol local, entra en la próxima estable**: firma HMAC-SHA256 en Go stdlib, testnet por defecto, solo lectura por defecto, retiros bloqueados en código |
| Herramientas Binance en chat (ping, precio, saldo, órdenes, orden de prueba) | **Implementadas** a 0 tokens, entran con la misma estable |
| Motor universal (`BrokerAdapter`, Binance + genérico REST) | **Implementado y probado en el árbol local, entra en la próxima estable** (`internal/trading/broker`) |
| Órdenes OCO Binance Spot (`POST /api/v3/order/oco`) | **Implementadas y probadas con mock (`httptest`), sin probar en mainnet real**: pareja protectora límite+stop firmada HMAC, solo por la ruta live con todos los guardarraíles; chat, papel y solo lectura nunca colocan una OCO real |
| Análisis técnico local (indicadores, estructura, escáner) | **Implementado y probado**, 0 tokens en Go puro (`internal/trading/ta`) |
| Estrategias JSON propias, backtesting y paper trading | **Implementados y probados** (`strategies/*.json`, ejemplo incluido); papel es el modo por defecto |
| Puente MetaTrader 4/5 (`bridges/mt4`, `bridges/mt5`) | **Implementado y probado** en Go; EA sin compilar en MetaEditor aún; puente solo en `127.0.0.1` con token local |
| Capa de decisión IA (copiloto/auto) y snapshot técnico | **Implementada y probada** (snapshot ~119 tokens en prueba, JSON estricto, veto); copiloto por defecto, automático apagado |

Esta tabla se actualiza cuando cada pieza compile, pase
`go test ./...` y entre en una versión estable. Nada se
documenta como disponible antes de tiempo.

## Filosofía: 0 tokens para calcular, mínimos para decidir

- Cálculo, indicadores, riesgo, backtesting y paper trading:
  Go determinista local, **0 tokens**.
- Decisión con modelo (cuando exista la capa IA): snapshot
  técnico comprimido de ~150–300 tokens, compatible con
  modelos locales pequeños offline y con modelos de frontera;
  salida JSON estricta (`BUY`/`SELL`/`HOLD`, entrada, SL, TP,
  confianza, justificación breve).
- Herramientas locales primero, siempre.

## Guardarraíles duros en código (no en prompts)

- `BINANCE_ENV=testnet` y `BINANCE_READ_ONLY=true` por defecto;
  `BINANCE_DRY_RUN=true` para orden de prueba sin ejecutar.
- Endpoints de retiro bloqueados en el cliente aunque la clave
  tenga permisos: Chase nunca retira fondos.
- Secretos solo por entorno o archivo externo con permisos
  `0600`; redacción automática en logs, errores y contexto
  enviado a modelos. Nada de credenciales en el repo.
- Trading real, si se habilita en el futuro, exigirá límites
  (`BINANCE_MAX_ORDER_USDT`, `BINANCE_DAILY_LIMIT_USDT`), lista
  blanca de símbolos y motor de riesgo con veto en Go: sin
  stop-loss no hay orden, y el veto nunca se delega al modelo.

## Órdenes OCO en Binance Spot (SL/TP)

El cliente nativo coloca parejas OCO
(one-cancels-the-other) con `POST /api/v3/order/oco` firmado
HMAC-SHA256, y el adaptador Binance las expone así: una
`OrderRequest` `LIMIT` con `StopLoss` **y** `TakeProfit`
coloca la pareja protectora independiente —pata límite en el
take-profit, pata stop-limit disparada en el stop-loss
(GTC)—, sin colocar orden de entrada, porque Binance Spot no
adjunta protección a una entrada. Combinaciones inválidas se
rechazan en local con error claro y sin red: solo SL o solo
TP, `MARKET` con protección, `Price` distinto del
take-profit, SELL con take-profit ≤ stop-loss o BUY con
take-profit ≥ stop-loss. La respuesta se mapea completa
(`orderListId`, `orders`, `orderReports`); el adaptador
devuelve el `orderListId` como ID con tipo `OCO`.

Guardarraíles idénticos a la orden simple: solo lectura o
dry-run rechazan antes de cualquier llamada de red, y la ruta
live exige topes por orden y diario en USDT más lista blanca
de símbolos; retiros siguen bloqueados siempre. Binance no
ofrece endpoint de prueba para OCO (`/api/v3/order/test` es
solo para órdenes simples), así que `OrderTest` con SL/TP
valida la combinación en local y lo dice, sin enviar nada.
Estado honesto: probado con mocks `httptest` (firma,
parámetros, rechazos sin red); **no probado en mainnet
real** ni expuesto en chat.

## Configuración segura de Binance

1. Crea la clave en Binance **sin retiros**, solo lectura/Spot,
   con restricción de IP.
2. Pon `BINANCE_API_KEY` y `BINANCE_API_SECRET` solo en tu
   entorno o archivo `0600` fuera del repo (ver
   [.env.example](../.env.example)).
3. Prueba en chat: «precio binance BTCUSDT», «saldo binance»,
   orden de prueba. La guía paso a paso detallada entra con la pieza en la próxima estable.

## Cómo conectar otra plataforma

La interfaz `BrokerAdapter` (`Ping`, velas, ticker, saldos,
órdenes abiertas, colocar/cancelar orden, orden de prueba)
conecta cualquier exchange o bróker con API REST —Bybit,
Kraken, Coinbase, Alpaca, OANDA, etc.— mediante el adaptador
genérico (`GET /ping`, `GET /candles?symbol&tf&limit`,
`GET /ticker?symbol`, `GET /balances`, `GET /orders/open`,
`POST /orders`, `DELETE /orders/{id}`, `POST /orders/test`),
sin reescribir el motor. MT4/MT5 van detrás de la misma
interfaz con el puente local autenticado (`MT_BRIDGE_TOKEN`,
solo `127.0.0.1:8765`; en MetaTrader habilita WebRequest para
esa URL). En el chat, a 0 tokens: «estado trading»,
«analiza BTCUSDT 1h», «snapshot trading BTCUSDT 1h» y
«backtest ejemplo». Indicadores: SMA/EMA/WMA, RSI, MACD,
Bollinger, ATR, VWAP, estocástico, ADX, volumen relativo,
soportes/resistencias por pivotes, tendencia, divergencias y
patrones de vela, 1m–1w. Estrategia propia: copia
`strategies/ema-rsi-ejemplo.json` y ajusta reglas, SL/TP y
riesgo; el stop-loss es obligatorio.


## Analítica paper (M-316): correlación, franjas, línea base y costos

Todo local y a 0 tokens, solo análisis/paper/registro. **Cero
dinero real y cero promesas de ganancia:** operar mercados puede
producir pérdidas, incluso superiores al capital en productos
apalancados. Ninguna salida es recomendación personalizada de
inversión.

- **Indicadores nuevos** en `internal/trading/ta`: OBV, CCI,
  Williams %R, ROC, MFI, Donchian, Keltner, puntos pivote
  clásicos y Supertrend, con las mismas convenciones NaN de
  calentamiento que el resto del paquete.
- **Correlación rodante** Pearson y Spearman entre activos
  (sobre retornos, no precios). En el chat: «correlación:
  1 2 3 4 5 | 2 4 6 8 10». Correlación no es causalidad; dos
  posiciones muy correlacionadas pueden ser la misma apuesta.
- **Calendario económico con franjas** operar / precaución /
  no operar: impacto alto bloquea ±30 min, precaución 2 h
  alrededor de alto y ±30 min en impacto medio. Los eventos los
  **carga el usuario** (CSV `fecha_hora,nombre,moneda,impacto,
  activos`, activos separados por `|`); Chase no scrapea fuentes
  ni inventa eventos. Sin calendario cargado, la franja es
  precaución declarada, no vía libre fingida. En el chat:
  «franja de trading XAUUSD» y pega tus eventos debajo.
- **Línea base AR(p) honesta:** autorregresivo sobre
  log-retornos por mínimos cuadrados, orden 0–5 elegido por BIC,
  intervalo 80/95 % aproximado y error walk-forward sin fuga de
  futuro. **No es ARIMA completo** (sin parte MA ni
  diferenciación automática) y se declara en cada salida. En el
  chat: «línea base ar:» seguido de 21+ precios.
- **Registro paper y backtest con costos declarados:** spread,
  comisión y deslizamiento restan en cada lado, como se
  pagarían en real; el motor de riesgo existente veta igual
  (stop-loss obligatorio, límites y kill switch por pérdida
  diaria). Sin costos declarados aplican los conservadores por
  defecto (spread 0,10 %, comisión 0,05 %/lado, deslizamiento
  0,05 %/lado, ≈0,30 % ida y vuelta; no son la tarifa de ningún
  bróker) y cada salida los declara; la estrategia puede
  declarar los suyos en `costs` de su JSON. La equity es
  **compuesta** por operación (Π(1+r)−1, no suma de %) y el
  **Sharpe es por operación** (media/desviación muestral de
  retornos netos tras costos, tasa libre de riesgo 0, sin
  anualizar porque la frecuencia no se conoce; con menos de 2
  operaciones o sin dispersión se declara sin dato).

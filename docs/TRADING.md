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
| Motor universal (`BrokerAdapter`, adaptador genérico REST) | **En progreso** en `internal/trading`: no anunciar como disponible hasta que cierre con pruebas y entre en versión estable por `/update` |
| Análisis técnico local (indicadores, estructura, escáner) | **En progreso**, diseño 0 tokens en Go puro |
| Estrategias JSON propias, backtesting y paper trading | **En progreso**; el papel será el modo por defecto antes de dinero real |
| Puente MetaTrader 4/5 (`bridges/mt4`, `bridges/mt5`) | **En progreso**; puente local solo en `127.0.0.1` con token local |
| Capa de decisión IA (copiloto/auto) y snapshot técnico | **En progreso**; copiloto por defecto, automático apagado por defecto |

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

## Configuración segura de Binance

1. Crea la clave en Binance **sin retiros**, solo lectura/Spot,
   con restricción de IP.
2. Pon `BINANCE_API_KEY` y `BINANCE_API_SECRET` solo en tu
   entorno o archivo `0600` fuera del repo (ver
   [.env.example](../.env.example)).
3. Prueba en chat: «precio binance BTCUSDT», «saldo binance»,
   orden de prueba. La guía paso a paso detallada entra con la pieza en la próxima estable.

## Cómo conectar otra plataforma (diseño en progreso)

La interfaz `BrokerAdapter` (`Ping`, velas, ticker, saldos,
órdenes abiertas, colocar/cancelar orden, orden de prueba)
permitirá conectar cualquier exchange o bróker con API REST
—Bybit, Kraken, Coinbase, Alpaca, OANDA, etc.— sin reescribir
el motor, y MT4/MT5 detrás de la misma interfaz mediante un
puente local autenticado. Hasta que cierre con pruebas, esto
es diseño en progreso, no una función disponible.

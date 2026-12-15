# Medición real de ahorro: 14 días con ledger

[Español](medicion-ahorro.md) · [English](medicion-ahorro.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Chase promete gastar pocos tokens; esta pieza **lo mide** en vez de
afirmarlo. Cada turno respondido y cada llamada al modelo quedan en
el ledger local (JSONL, permisos 600, **nunca el texto de tus
mensajes**) y el informe de 14 días separa tres capas que no se
mezclan jamás:

| Capa | Qué es | ¿Medido o estimado? |
|---|---|---|
| Gasto | Tokens de entrada/salida de cada llamada al modelo, incluidos intentos fallidos o truncados que igual se facturaron | Medido: uso reportado por el proveedor; si la API no reporta uso, estimación local marcada como `estimated` en la línea |
| Denominador | Turnos respondidos, divididos en turnos a 0 tokens (determinista, herramientas, memoria, notas, cron…) y turnos con modelo | Medido: una línea `kind:"turn"` por turno, sin tokens en la línea para no duplicar gasto |
| Ahorro evitado | Turnos a 0 tokens × línea base por turno | **Estimado, siempre etiquetado**: por defecto la línea base es el promedio observado por turno con modelo en la misma ventana (mismo usuario, mismos días); si el dueño mide otro agente, puede fijar su línea base y se etiqueta como dada por el dueño |

## Cómo pedirlo

- En lenguaje natural, en cualquier canal: «informe de ahorro de
  14 días», «cuánto ahorré en 14 días» o `14-day savings report`.
  Cuesta 0 tokens: se calcula del ledger local.
- En el APK: botón **Ahorro 14 días**.
- En CLI: `chase -usage-days 14` (texto) o
  `chase -usage-days 14 -usage-json` (JSON para graficar o archivar);
  `-usage-lang en` para inglés. Sirve cualquier ventana
  (`-usage-days 7`, `-usage-days 30`); 14 es la estándar.

## Qué dice el informe (y qué no)

- **Cobertura primero.** Si solo hay datos de 3 días, el informe dice
  «Ventana parcial: datos de turnos en 3 de 14 días» y la fecha del
  primer dato. Una medición de 3 días nunca se disfraza de 14.
  Completa = datos de turnos en los 14 días.
- **Fracción a 0 tokens** sobre turnos reales, gasto medido con su
  división proveedor/estimación, tabla por día (solo días con datos)
  y líneas corruptas saltadas (nunca contadas). Los totales en
  español se escriben con miles agrupados (1.234.567 tokens).
- **Turnos delegados aparte.** Lo pasado a otro agente
  (delegate/GemBridge) gasta tokens de ese agente, que Chase no
  puede medir: se cuenta en su propia línea y nunca entra como
  turno a 0 tokens ni como ahorro evitado.
- **Ahorro estimado con su fórmula a la vista**: turnos a 0 × línea
  base, y qué línea base se usó. Sin turnos con modelo en la ventana
  y sin línea base del dueño, dice «todavía no estimable» en vez de
  inventar un cero.
- **Dinero solo con precios del dueño.** Sin precios configurados
  habla en tokens. Con `CHASE_PRICE_IN_PER_MTOK` y
  `CHASE_PRICE_OUT_PER_MTOK` (USD por millón de tokens, los de tu
  proveedor/modelo real) reporta costo medido y costo evitado
  estimado. Chase no trae precios de fábrica porque el proveedor lo
  eliges tú y los precios cambian.
- **Línea base del dueño (opcional):**
  `CHASE_BASELINE_TOKENS_PER_TURN=20000` si mediste que otro agente
  gasta eso por turno en tu uso real. El informe lo etiqueta
  «línea base dada por el dueño»; sin eso usa el promedio observado
  de Chase, que es conservador frente a agentes de contexto gigante.

## Días en tu zona horaria

Las líneas se guardan en UTC, pero los días se cuentan en tu zona
(`CHASE_TZ`, por defecto America/Bogota): el presupuesto diario y el
informe cortan a tu medianoche, no a las 19:00 de Bogotá (medianoche
UTC). Un turno de las 21:00 en Bogotá pertenece a ese día, aunque en
UTC ya sea mañana.

## Compatibilidad y límites honestos

- Ledgers viejos (antes de registrar turnos) siguen válidos: su gasto
  cuenta como uso del proveedor, pero el informe declara cuántas
  llamadas son «de antes de registrar turnos» y no deriva de ellas
  ninguna fracción a 0 tokens.
- Una línea de turno con tokens, un `kind` desconocido o conteos
  negativos se tratan como corruptos: se saltan y se cuentan aparte,
  nunca inflan ni desinflan totales.
- El uso en caché de prompt (`cached_tokens`) no se separa todavía:
  si tu proveedor cobra la caché más barata, el costo reportado es
  una cota superior, no una factura.
- Los intentos que fallan antes de que el proveedor reporte uso
  (red caída, 401) no dejan tokens que contar; los truncados sí
  dejan uso y quedan registrados.
- La transcripción de notas de voz por API (STT) se cobra por minuto
  de audio, no por tokens, y no entra en este informe; la voz nativa
  del APK no cuesta tokens (ver [voz-ocr-android.md](voz-ocr-android.md)).
- El ahorro evitado es un contrafactual estimado, no dinero que
  «volvió» a tu cuenta: lo medido es el gasto y la fracción a
  0 tokens; lo demás se declara estimación con su fórmula.

## Verificación

`go test ./internal/budget/ ./internal/model/ ./internal/agent/`
cubre ventana completa de 14 días, ventana parcial, ledger legacy,
línea base del dueño, precios, corte por zona horaria, líneas
corruptas, uso estimado cuando el proveedor calla, uso de intentos
fallidos y que cada turno se registra exactamente una vez.

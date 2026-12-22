# Efectos inciertos: ningún SMS, mensaje u orden se repite a ciegas

[Español](efectos-inciertos.md) · [English](efectos-inciertos.en.md)

Cuando Chase actúa fuera de sí mismo —manda un SMS, hace una
llamada, envía un mensaje de Telegram o WhatsApp, pone una orden—,
la red puede caer justo después de que el efecto ocurrió y antes de
que llegue la confirmación. En ese instante nadie sabe si el efecto
pasó o no. Reintentar a ciegas duplica: dos SMS, dos mensajes, dos
órdenes. Desde la 0.44 cada efecto externo se asienta antes de
despacharse en un registro durable (`internal/efectos`, WAL
append-only junto al cerebro) y su desenlace incierto nunca se
resuelve reintentando: se sondea o se cuarentena a la vista del
dueño.

## Estados

`prepared → dispatched → confirmed | absent | unknown →
quarantine`, más el terminal `compensated` cuando una compensación
explícita enlazada se confirma.

- **prepared**: la clave de idempotencia estable ya está persistida,
  el efecto aún no sale.
- **dispatched**: asiento con fsync antes de que el efecto salga.
  Si el proceso muere aquí, al abrir el registro pasa a `unknown`
  (con sonda) o `quarantine` (sin sonda). Nunca vuelve a
  `prepared`.
- **confirmed**: el destino aceptó, o la sonda de solo lectura lo
  encontró.
- **absent**: solo con negativo autoritativo de la sonda tras la
  ventana de consistencia, o rechazo definitivo del destino (un
  4xx de validación prueba que no ocurrió). Timeout, red caída o
  5xx **no** es ausencia: es incierto.
- **unknown / quarantine**: desenlace incierto. Bloquea a los pasos
  que dependen de él; las ramas independientes avanzan. Nunca se
  poda.

## Reglas

- Lo irreversible sin sonda no corre en automático: exige la
  confirmación exacta del dueño ya obtenida (frase exacta de
  SMS/llamada, aprobación consumida, allowlist explícita, trading
  habilitado) y, si el desenlace es incierto, espera en cuarentena.
- La sonda es de solo lectura y corre fuera de la llave; su
  veredicto solo se asienta si el efecto sigue incierto.
- Secretos redactados antes de tocar disco; directorio 0700, WAL
  0600; corrupción intermedia hace fallar cerrado (solo se ignora
  la cola rasgada final, nunca confirmada).
- La poda solo elimina terminales viejos (`confirmed`, `absent`,
  `compensated`).

## Rutas cubiertas

SMS y llamada de Termux:API (sonda en enviados/registro: confirma
positivos, su negativo no prueba ausencia), NFC/USB con freno,
scriptlets de termuxbridge con clave estable, envíos y documentos
de Telegram y WhatsApp, MCP HTTP/stdio, CLI catalogado, Binance
(clave nativa `newClientOrderId`/`listClientOrderId` persistida
antes de despachar y sonda autoritativa con ventana de 30 s),
broker genérico y mtbridge, y cualquier herramienta futura que
declare la ficha de efecto externo en el registro. La cola offline
de campo ya era idempotente por contenido y no se duplica.

Fuera declarado: lecturas puras, inferencia del modelo, escrituras
locales atómicas y navegación sin recibo ni sonda.

## Superficie del dueño

```
chase efectos list
chase efectos cuarentena
chase efectos resolver <id> confirmado --confirmo "RESOLVER <id> CONFIRMADO"
chase efectos resolver <id> ausente    --confirmo "RESOLVER <id> AUSENTE"
chase efectos poda
```

La cuarentena lista la evidencia y a quién bloquea; resolver exige
la frase exacta literal. Al arrancar, Telegram y WhatsApp avisan si
hay algo en cuarentena. Sin sonda en el destino (Telegram,
WhatsApp, MCP, CLI, broker genérico), lo ambiguo espera esa frase:
no hay forma honesta de cerrarlo solo. Notas de la versión:
[version-0.44.md](version-0.44.md).

# Chase 0.22.9 — Auditoría completa y reparación

[Español](version-0.22.9.md) · [English](version-0.22.9.en.md)

Auditoría línea por línea en seis frentes (núcleo, seguridad, modelos/costo,
memoria, canales, releases) con reparación de lo crítico y alto reparable,
sin cambiar la filosofía: eficiencia de tokens, local primero, equipos
humildes, autonomía con frenos.

## Reparado

- Contexto de sesión desde la cola: los turnos recientes ya no se pierden.
- Prompt honesto por llamada: no promete herramientas que esa llamada no tiene.
- Paso de plan con modelo que sí se ejecuta acotado y con gasto contable.
- Desktop con token y chequeo de origen loopback; confirmación atada a la
  orden exacta con vencimiento; `chase.env` local con allowlist; MCP
  solo-lectura por verbos exactos; rutas y URL validadas antes de usarlas.
- Texto largo con costo estimado declarado, salida acotada por llamada y
  reserva de presupuesto; la orden del dueño de comerlo completo se respeta.
- `openrouter/auto` ordenado por precio; costo reportado por el proveedor
  registrado en el ledger; ledger corrupto frena en vez de asumir cero.
- Secretos fuera de todo fragmento que salga al modelo; cerebro refrescado
  por fecha de modificación; respaldo sin credenciales, con manifiesto y
  verificación antes de decir que está listo.
- WhatsApp con webhook cerrado sin secreto, token solo a hosts de Meta y
  respuestas troceadas; Telegram guarda el avance por mensaje; Android sin
  bloqueo entre salida y errores.
- Release que compila el tag pedido, corre las pruebas antes de publicar y
  no firma el APK con clave efímera.

## Pendiente declarado

El bucle completo de herramientas para el modelo (observar, actuar,
verificar, corregir dentro del turno) y el inbox/outbox durable común de
canales son rediseños con plan en el informe de auditoría, no parches.

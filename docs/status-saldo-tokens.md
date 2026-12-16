# Status detallado: saldo API y tokens por modelo

[English](status-saldo-tokens.en.md)

Al escribir `status` (o `/status` o `estado`), Chase muestra en
español, a 0 tokens de modelo:

- Proveedor en uso, modelo diario, modelo fuerte si está
  configurado, cadena de respaldo automática y último modelo que
  respondió.
- **Saldo API en vivo** del proveedor que esté manejando, cuando
  ese proveedor expone un endpoint de saldo con la clave normal:
  un proveedor existente compatible (`GET /v1/balance`, saldo de la cuenta y tarifa del modelo
  diario), OpenRouter (`GET /api/v1/auth/key`, gasto de esa clave
  y tope/restante si la clave tiene tope; el saldo total de la
  cuenta exige clave de gestión y así se declara), DeepSeek
  (`GET /user/balance`) y gateways con `/credits` estilo
  OpenRouter. La consulta es de solo lectura, con timeout corto
  y caché de 60 segundos; la clave nunca se muestra.
- Proveedores sin endpoint de saldo (OpenAI, Google Gemini,
  locales Ollama/LM Studio/9Router/OmniRoute/LiteLLM en tu
  equipo, etc.) lo dicen en claro; nunca se inventa un saldo.
  Si la consulta falla, el error se muestra y el gasto local
  medido sigue abajo.
- **Tokens gastados hoy, detallados**: total contra el
  presupuesto diario y cuánto queda, entrada, salida, llamadas
  al modelo, turnos a 0 tokens contra turnos con modelo, y el
  desglose **por modelo** (tokens de entrada + salida y número
  de llamadas de cada uno). Si la API no reportó uso y Chase
  estimó localmente, esa parte se declara aparte.
- Costo estimado de hoy cuando hay tarifa real: la que devuelve
  el proveedor en `/balance` para el modelo diario, o tus precios
  `CHASE_PRICE_IN_PER_MTOK` / `CHASE_PRICE_OUT_PER_MTOK`.
- Últimos 7 días y total registrado en el ledger, memoria,
  GemBridge, web, social y cron, como antes.

`CHASE_STATUS_BALANCE=off` apaga la consulta en vivo y deja el
status 100 % local. Chase sigue sin depender de servidor,
GemBridge ni Gemini: sin red, el status responde igual con el
detalle local y declara que no pudo consultar el saldo.

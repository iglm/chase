# Chase 0.18.3 — /model: modelos de tu API, cambio en vivo

Pedido de Lucas (2026-12-15): «si yo coloco /model me deja cambiar
de modelo; para ello él tiene que leer la API, los modelos
disponibles, y dejarme trabajar».

## Qué hace

- `/model` lee el catálogo vivo de la API configurada
  (`GET {base}/models` con tu clave, 0 tokens de modelo) y lo
  muestra numerado, con precio por 1M de tokens cuando la API lo
  publica (OpenRouter lo hace) y marca `← actual`. Nada de listas
  quemadas que se pudren: lo que ves es lo que tu clave puede usar.
- `/model <palabra>` filtra (ej.: `/model flash`, `/model deepseek`,
  `/model free`); si hay más de 50, muestra 50 y pide filtro.
- `/model <número>` o `/model <id-exacto>` cambia el modelo diario;
  `/model fuerte <número|id>` cambia el fuerte. También en lenguaje
  natural: «qué modelos hay», «cambia el modelo a X», «modelo actual».
- El cambio se aplica **en vivo, sin reiniciar**, y se guarda en
  `chase.env` (`CHASE_MODEL_CHEAP` / `CHASE_MODEL_STRONG`)
  preservando el resto del archivo y sus claves (0600). La última
  lista numerada se cachea junto al ledger (`model-list.json`), así
  el número vale también en el siguiente mensaje o en Telegram.
- Sin API configurada, responde guiando a `chase setup` en vez de
  fallar. Si la API no responde, declara el error y no cambia nada.

Vale igual para OpenRouter, 7API y cualquier proveedor compatible
con OpenAI configurado en el setup, en terminal, escritorio,
Telegram y WhatsApp, porque vive en el flujo de mensajes del agente.

## Evidencia

- Pruebas nuevas `TestModelCommandListFilterSwitchPersist` y
  `TestModelCommandNoAPI` (catálogo falso con auth y precios:
  listar, filtrar, cambiar por número e ID, fuerte, persistir sin
  tocar la clave, lenguaje natural) en verde en servidor, con
  `go vet` limpio en model/envfile/agent.
- Humo real de chat en terminal contra catálogo local: `/model`
  listó 2 modelos con precios, `/model 1` cambió y guardó en
  `chase.env`, `modelo actual` confirmó el nuevo diario. 0 tokens.

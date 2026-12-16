# Prompt larguísimo sin límites

Pedido de Lucas (2026-12-15): si le pasa a Chase un prompt larguísimo, debe comérselo completo y ejecutarlo; no deben haber límites.

## Cómo quedó

- **Sin límite de tamaño ni de trozos en Chase.** Antes: desktop cortaba a 64 KB, terminal a 1 MB por línea, máximo 10 trozos con modelo y el presupuesto diario (50.000 tokens) cortaba el prompt gigante a extractivo. Todo eso se quitó para el prompt largo explícito.
- **Se ejecuta, no solo se resume.** Si pegas una orden/misión larga, sus partes viajan como instrucción tuya (confiable) y cada parte se procesa conservando requisitos, datos y entregables. Si pegas «resume esto:» + documento, el documento sigue cercado como dato no confiable y la instrucción manda.
- **Map + reduce jerárquico.** El prompt se parte en los trozos que hagan falta para que cada llamada quepa en el contexto del proveedor; las notas se reagrupan por niveles hasta la síntesis final. Nunca se recortan notas para que quepan.
- **Sin tope artificial de salida** en esas llamadas (`max_tokens` no se envía): manda el techo propio del proveedor por llamada.
- **El presupuesto diario no corta tu prompt explícito** —pegarlo ya es tu orden de ejecutarlo—, pero cada llamada queda en el ledger y la respuesta reporta caracteres, trozos y gasto total. `status` muestra el saldo real.
- **Entradas:** desktop acepta el prompt completo (guarda física de memoria 128 MiB en loopback autenticado), terminal líneas larguísimas, `chase < prompt.txt` come el archivo entero como un solo prompt, y Android/Termux/Linux comparten el mismo motor Go.

## Límites reales que quedan (físicos, no de Chase)

- Contexto del proveedor por llamada: lo resuelve el troceado.
- Saldo y rate-limit de tu API: si el proveedor falla a mitad, Chase entrega las partes ya ejecutadas + pasada extractiva completa y lo declara; no inventa el resto.
- Memoria del equipo donde corre Chase.
- Canales externos (Telegram/WhatsApp) tienen sus propios topes de mensaje de la plataforma; para prompts gigantes usa desktop o terminal.

English: [prompt-largo-sin-limites.en.md](prompt-largo-sin-limites.en.md)

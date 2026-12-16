# Pensamientos visibles (reasoning)

Orden del dueño, 2026-12-16: «me gusta que me muestre el reasoning
para uno ver los pensamientos». Chase muestra sus pensamientos al
final de cada respuesta, en Telegram, desktop, terminal y WhatsApp,
en un bloque aparte que nunca se mezcla con la respuesta:

```text
Respuesta normal de Chase.

🧠 Pensamientos
• Así lo pensé: le pregunté al modelo de IA.
• Modelo: modelo@proveedor.
• Tokens del modelo: entrada 120, salida 45.
• Pensamiento del modelo:
<reasoning que el modelo devolvió, si lo devolvió>
```

## Qué se muestra

- **La ruta del turno** en lenguaje simple: herramienta local,
  memoria, web con fuentes, modelo de IA, mano externa opcional
  (GemBridge) o reglas locales sin modelo.
- **El modelo y los tokens** cuando el modelo participó.
- **El pensamiento del modelo** cuando el proveedor lo devuelve:
  campo `reasoning_content` (DeepSeek, llama.cpp local), campo
  `reasoning` (OpenRouter) o bloque `<think>…</think>` de modelos
  locales, que se levanta fuera de la respuesta para que esta quede
  limpia. Si el proveedor no devuelve reasoning, Chase no lo
  inventa: muestra solo la ruta.

## Límites honestos

- El pensamiento se recorta a 1500 caracteres para no inundar el
  chat, y cualquier secreto que el modelo repita (claves, tokens)
  se redacta antes de mostrarlo.
- El bloque no se guarda en el hilo de conversación: no contamina
  el contexto de los turnos siguientes.
- Esto reemplaza, solo para este bloque, la antigua ruta interna
  silenciosa: el cuerpo de la respuesta sigue limpio, sin
  narración de ruta; los pensamientos viven en su sección marcada.

## Apagarlo o encenderlo

En lenguaje natural, en cualquier canal:

- «oculta tu razonamiento» — deja de mostrarlo.
- «muestra tu razonamiento» — vuelve a mostrarlo.

La preferencia se guarda junto al ledger (`reasoning-pref.json`),
así todos los canales del equipo coinciden. También se puede fijar
por entorno con `CHASE_SHOW_REASONING=0` (oculto) o `=1` (visible);
la variable de entorno manda sobre la preferencia guardada.
Por defecto está **visible**.

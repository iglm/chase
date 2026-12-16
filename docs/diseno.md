# Diseño: Chase, agente liviano en tokens

[Español](diseno.md) · [English](diseno.en.md)

## Problema

Un agente personal pesado quema tokens porque cada turno arrastra
historial, catálogo de skills, descripciones de herramientas y
resultados viejos. El costo crece con la conversación, no con la
dificultad de la pregunta.

## Principio

El modelo es el último recurso, no el primer paso. Orden por turno:

1. **Router determinista** (0 tokens): hora, fecha, presupuesto,
   ayuda, búsqueda en memoria.
2. **Memoria cerebro**: archivos Markdown (índice <10 KB, temas,
   diarios, handoff, carta). Búsqueda BM25 devuelve fragmentos,
   nunca archivos enteros ni historial.
3. **Empacador**: prompt mínimo bajo presupuesto duro de entrada
   (defecto 2000 tokens) y salida máxima fijada (500).
4. **Modelo por niveles**: barato para el diario; fuerte solo con
   bandera explícita.
5. **Ledger**: cada llamada se registra; si el día agota su
   presupuesto (defecto 50000), el agente se niega y sigue en modo
   determinista. Falla cerrado, nunca gasto sorpresa.

## ¿Por qué Go?

Binario único sin dependencias, arranque en milisegundos, memoria
baja, concurrencia simple para canales, y ya es el lenguaje de los
companions de la casa. Rust daría lo mismo con más fricción de
desarrollo; Python arrastra intérprete y paquetes. Para un agente
que vive en un servidor pequeño y responde mensajes, Go es el punto
dulce. La ligereza de tokens, ojo, no viene del lenguaje: viene del
router, la memoria por fragmentos y el presupuesto. Go solo hace
que el proceso también sea liviano.

## Memoria: modelo cerebro

Igual que el repo público de cerebro: `MEMORY.md` índice corto,
detalle en `memory/topics/`, diarios `memory/AAAA-MM-DD.md`,
`handoff_latest.md` para relevo y `letter_to_future.md` para
continuidad. La memoria se sincroniza por Git entre instancias con
lock; el agente solo lee fragmentos. Escribir memoria es una
herramienta con aprobación, no un efecto automático del modelo.

## Skills y herramientas

Índice de una línea por skill (~15 tokens). El cuerpo de una skill
carga solo si su disparador coincide con el mensaje y cabe en el
presupuesto. Herramientas con lista blanca; escritura y ejecución
piden aprobación acotada. Nada de catálogo gigante por turno.

## Qué falta (v0.2+)

Canales WhatsApp/Telegram, herramientas con aprobación, compactación
extractiva de sesión, caché de prefijo cuando el proveedor la
soporte y benchmark de tokens por tipo de pregunta.

## Proveedor recomendado: OpenRouter

El cliente es compatible con OpenAI y sugiere OpenRouter
(`https://openrouter.ai/api/v1`) con el modelo diario
`openrouter/auto`; también sirven las APIs oficiales de cada
plataforma o un modelo local, y Chase no recomienda plataformas
grises. La clave se lee solo del entorno (`OPENROUTER_API_KEY`, con
`CHASE_API_KEY` como respaldo) y nunca se guarda en archivos,
repos ni chat. `CHASE_API_BASE`, `CHASE_MODEL_CHEAP` y
`CHASE_MODEL_STRONG` permiten cambiar proveedor o modelos sin
tocar código. Sin clave en el entorno, el agente no llama a ningún
modelo: responde en modo determinista + memoria. La prueba `-dry`
muestra el prompt y la estimación sin gastar saldo.

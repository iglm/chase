# Hilo de conversación corto (sin quemar tokens)

[Español](hilo.md) · [English](hilo.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Chase sigue el hilo de cada chat sin cargar historial completo,
que es lo que hace quemar tokens a los agentes pesados.

## Cómo funciona

- **Por chat**: Telegram usa `telegram:<chat>`, WhatsApp
  `whatsapp:<número>`. Un chat nunca ve el hilo de otro.
- **Últimos 6 turnos** verbatim, cada uno recortado a 500
  caracteres.
- **Compactación determinista**: los turnos viejos se pliegan en un
  resumen extractivo (una línea por intercambio, tope 1200
  caracteres) calculado con scripts, **0 tokens de modelo**. Nada
  de pagarle a un modelo por resumir.
- **Referencias**: último enlace y último tema guardados; «¿y
  eso?», «resúmelo», «ese enlace», «¿cuánto era?» se resuelven
  contra el hilo y expanden la búsqueda en memoria.
- **Prompt acotado**: el bloque de hilo tiene tope de 2400
  caracteres (~600 tokens peor caso, normalmente mucho menos) y
  cuenta contra el mismo presupuesto de entrada; los fragmentos de
  memoria ceden antes que el hilo.
- **Persistencia**: `sessions.json` (0600) junto al ledger, máximo
  50 sesiones, caducidad 48 h. La conversación no entra al cerebro:
  hilo no es memoria permanente.

## Comandos (0 tokens)

- `¿de qué hablamos?` o `/hilo` — resumen del hilo actual.
- `nuevo hilo` o `/nuevo` — olvida el hilo y empieza de cero.

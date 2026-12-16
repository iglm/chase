# Modelos pequeñísimos offline y frontera sin miedo

[English](modelos-pequenos-offline-frontera.en.md)

Como Chase gasta poquísimos tokens, se abren dos ventajas a la
vez (Lucas, 2026-12-15):

1. **Un modelo local pequeñísimo puede llevar a Chase offline**,
   aunque no tenga habilidades agénticas (sin tool-calling,
   contexto corto, obediencia débil).
2. **Un modelo de frontera se puede usar sin miedo**, porque se
   le llama rara vez, con contexto mínimo y techo duro de salida:
   la calidad de frontera se paga por escasez de tokens.

## La idea: Chase es el agente, el modelo solo redacta

Un agente pesado le pide al modelo que planifique, llame
herramientas, recuerde y verifique; por eso necesita un modelo
grande y quema tokens. Chase invierte la carga:

- **Herramientas locales primero, siempre (0 tokens):**
  calculadora, conversiones, agro-matemática, fechas, notas,
  agenda, manos locales, grafo de interconexiones y memoria
  BM25 + semántica local (turbovec-companion) resuelven lo
  frecuente sin modelo y sin internet.
- **Planificación y verificación son código Go determinista**
  (plan DAG, puerta de citas, confirmación en lo consecuente),
  no talentos que se le exijan al modelo.
- **Al modelo solo le llega una micro-tarea:** la pregunta con la
  evidencia ya reunida y recortada bajo presupuesto. Nunca el
  catálogo de herramientas, nunca el historial completo.

## Perfil `tiny`: cómo Chase gestiona un modelo sin habilidades agénticas

Implementado en `internal/model/managed.go`
(`ManagedAskMessages`, usado por chat, web, PDF y texto largo):

- **Detección automática:** runtime local (Ollama, LM Studio,
  llama.cpp, LocalAI, vLLM, Jan, GPT4All) o nombre de modelo
  pequeño en loopback (`0.5b`, `1b`, `3b`, `mini`, `nano`…) →
  perfil `tiny`. Forzable con `CHASE_MODEL_PROFILE=tiny`.
- **Contrato micro-tarea:** el sistema le dice en corto que
  Chase es el agente y él solo redacta la respuesta final breve:
  sin razonamiento visible, sin JSON, sin llamadas a
  herramientas, sin inventar que buscó/leyó/ejecutó algo.
- **Contexto encogido:** sistema y evidencia se recortan
  (cabeza+cola, la pregunta al final se conserva) para caber en
  contextos de 2k–8k de modelos 0.5B–4B.
- **Techo de salida 400 tokens** por llamada en perfil tiny.
- **Limpieza y validación local:** se retiran bloques
  `<think>…</think>` y fugas de tool-call/JSON que un modelo no
  agéntico suele emitir; la sustancia no se toca.
- **Una reparación corta:** si la respuesta no cumple el
  contrato, Chase re-pregunta una sola vez, más corto, en vez de
  entregar la fuga o rendirse. Los tokens de todos los intentos
  quedan en el ledger y en `status`.

Prueba real en la suite (`internal/model/managed_test.go`): un
modelo falso no agéntico que primero fuga razonamiento + un
tool-call inventado termina entregando la respuesta limpia tras
la reparación, con contexto recortado y techo respetado. Es una
prueba de harness, no una afirmación sobre un modelo concreto:
la calidad final depende del modelo que cargues.

## Offline de verdad: receta

```ini
# chase.env — sin clave, sin internet, sin servidor de Chase
CHASE_PROVIDER=ollama
CHASE_MODEL_CHEAP=qwen2.5:0.5b
# CHASE_MODEL_PROFILE=tiny   # opcional: se detecta solo
```

Con Ollama (o llama.cpp/LM Studio/Jan/GPT4All) corriendo en tu
equipo y el modelo descargado una vez, `chase` responde en
terminal y desktop sin red: lo determinista a 0 tokens y lo
abierto con tu modelo chiquito gestionado por Chase. En Android,
`127.0.0.1` es el teléfono: ahí el modelo local debe correr en
el teléfono (Termux + llama.cpp, por ejemplo) o en tu PC por tu
red/Tailscale.

## Perfil `frontier`: calidad máxima, gasto mínimo

El tier fuerte (`/model fuerte`, pedir el modelo fuerte) entra
en perfil `frontier`: mismo contexto escaso ya reunido por
herramientas locales, contrato de evidencia citada y techo duro
de salida. Como la labor típica de Chase mide cientos de tokens
y no decenas de miles (ver
[chase-vs-hermes.md](chase-vs-hermes.md)), incluso precios de
frontera salen a centavos por labor. Forzable con
`CHASE_MODEL_PROFILE=frontier`; `normal` apaga la gestión.

## Límites honestos

- Un modelo 0.5B redacta peor y sabe menos: Chase le quita el
  trabajo agéntico, no le inventa conocimiento. Sin evidencia
  local ni web, debe decir que no alcanza.
- La reparación es una sola: si el modelo insiste en fugar
  formato, se entrega lo limpio que haya o el error declarado.
- El texto largo se trocea igual; en perfil tiny cada trozo
  respeta el techo de 400 tokens de salida.

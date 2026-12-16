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

## Prueba real con un modelo 1.5B (2026-12-15)

No es una simulación: se corrió en el servidor de casa (4 vCPU,
15 GB de RAM, sin GPU, carga alta de otros servicios) con Chase
0.19.6 compilado de la fuente y **sin tool-calling nativo** — el
modelo nunca recibió catálogo de herramientas; Chase hizo el
trabajo agéntico y el modelo solo redactó.

- **Runtime y modelo descargados para la prueba** (en el servidor
  no quedaba ningún runtime ni modelo local): llama.cpp
  `b13358` (binario oficial ubuntu-x64, 24 MB) +
  **Qwen2.5-1.5B-Instruct GGUF Q4_K_M** (1,1 GB, Apache-2.0),
  servido por `llama-server` en `127.0.0.1:8080` con contexto
  4096. Configuración: `CHASE_PROVIDER=llamacpp`,
  `CHASE_MODEL_CHEAP=qwen2.5-1.5b-instruct`, web apagada
  (`CHASE_WEB_DEFAULT_SEARCH=off`); el perfil `tiny` se detectó
  solo, por runtime local.
- **Tarea multi-paso** (plan de fertilización): (1) cadena agro
  local dosis→fuente→bultos→costo para 3,5 ha a 92 kg N/ha con
  urea al 46 %: 200,00 kg/ha, 700,00 kg totales, 14 bultos,
  2 590 000 COP — **0 tokens, 0,05 s**; (2) conversión local
  14 bultos × 50 kg = 700 kg — **0 tokens**; (3) el modelo
  redactó el mensaje al caficultor con los datos ya calculados
  («Compra catorce bultos de urea por un total de dos millones
  quinientos noventa mil pesos…») — **584 tokens de entrada +
  53 de salida, 22 s**; (4) el modelo resumió el plan en 3
  viñetas exactas sin inventar datos — **587 + 81 tokens,
  58 s**. Tokens reales reportados por llama.cpp y guardados en
  el ledger de Chase (`source: provider`): en total **1 171 de
  entrada + 134 de salida** para las dos redacciones; el resto
  de la tarea costó 0.
- **Hardware mínimo observado:** el proceso `llama-server` usó
  ~1,9 GB de RAM (RSS) con contexto 4096 y el modelo ocupa
  1,1 GB en disco; con 2 GB libres de RAM y cualquier CPU
  x86_64 moderna corre, más lento entre menos núcleos. Ojo con
  la velocidad: en ese servidor saturado (carga ~6 en 4
  núcleos) generó a 1,8–3,9 tokens/s; en un equipo libre un
  1.5B Q4 suele ir varias veces más rápido, pero esta prueba no
  lo midió y no lo afirma.
- **Límite honesto encontrado en la misma prueba:** el
  tool-first puede secuestrar una redacción si el texto contiene
  un gatillo de herramienta — «partir la aplicación» contiene la
  subcadena «tir» y la herramienta financiera TIR/VPN respondió
  en vez del modelo (0 tokens, respuesta equivocada). Al
  reformular sin esa palabra, el modelo redactó bien. Queda
  registrado como defecto a corregir en el router, no escondido.
- **Calidad:** el 1.5B conservó todas las cifras que Chase le
  dio y no inventó datos, pero redacta corto y simple (2
  viñetas cuando se pidieron hasta 5 frases, omitió el tamaño
  del lote). Para redactar con datos ya calculados alcanza; el
  conocimiento y el cálculo los pone Chase.

Guía offline con esta misma receta (llama.cpp en vez de Ollama):

```ini
# chase.env — sin clave, sin internet
CHASE_PROVIDER=llamacpp
CHASE_MODEL_CHEAP=qwen2.5-1.5b-instruct
```

```bash
llama-server -m qwen2.5-1.5b-instruct-q4_k_m.gguf \
  --host 127.0.0.1 --port 8080 -c 4096
chase "cuántos kilos son 14 bultos de 50 kilos"   # local, 0 tokens
chase "redacta un mensaje corto para…"            # redacta el 1.5B
```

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

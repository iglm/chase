# Modo offline y modelos: pequeños sin miedo, frontera sin miedo

[Español](OFFLINE_AND_MODELS.md) · [English](OFFLINE_AND_MODELS.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Guía modular. Detalle y receta completa:
[modelos-pequenos-offline-frontera.md](modelos-pequenos-offline-frontera.md) ·
auxiliares por categoría:
[modelos-auxiliares.md](modelos-auxiliares.md) ·
proveedores: [proveedores.md](proveedores.md).

## La idea: Chase es el agente, el modelo solo redacta

Como Chase gasta poquísimos tokens, se abren dos ventajas:

1. **Modelos locales pequeñísimos, offline real.** Un modelo sin
   habilidades agénticas ni *tool-calling* nativo puede llevar
   a Chase porque la lógica agéntica —enrutamiento, ejecución
   de herramientas, memoria, planificación, verificación y
   recuperación de errores— es código Go determinista, no un
   talento exigido al modelo.
2. **Modelos de frontera sin miedo.** Se les llama raro, con la
   evidencia ya reunida por herramientas locales y contexto
   mínimo; la calidad se paga por escasez de tokens.

## Perfil `tiny`: cómo se gestiona un modelo no agéntico

Implementado en `internal/model/managed.go` y cableado en chat,
web, PDF y texto largo:

- Herramientas locales primero, siempre, a 0 tokens.
- Contrato de micro-tarea: «Chase es el agente, tú solo redactas
  la respuesta final breve: sin razonamiento visible, sin JSON,
  sin tool-calls, sin inventar que buscaste o ejecutaste».
- **Ventana pequeña gestionada, no sufrida** (`internal/model/context.go`):
  declara la ventana real con `CHASE_MODEL_CONTEXT_TOKENS`
  (ej. `2048`); sin declarar, el perfil `tiny` asume 2048 en
  vez de desbordar en silencio. Chase reserva primero la
  respuesta (máx. 1/4 de la ventana), conserva la pregunta
  textual, pagina la evidencia por relevancia a 0 tokens
  —deduplicada, en orden original— y declara dentro del
  prompt cuántas líneas quedaron fuera; la evidencia completa
  sigue en la memoria/grafo local y se re-pagina en la
  siguiente micro-tarea. Si el proveedor rechaza por longitud
  de contexto, Chase reduce el presupuesto a la mitad y
  reintenta (2 veces) en vez de fallar el turno. El troceo de
  textos largos adapta su tamaño a la misma ventana. La
  ventana limita **una llamada**, nunca la memoria ni el
  trabajo total de Chase: estado, herramientas, planificación
  y verificación viven en Go, no en el contexto del modelo.
- Limpieza local de bloques de razonamiento y fugas de
  tool-call, validación y **una** reparación corta si el modelo
  fuga formato. Todos los intentos quedan en el ledger.
- Detección automática con runtime local (Ollama, LM Studio,
  llama.cpp, LocalAI, vLLM, Jan, GPT4All) o modelo pequeño en
  loopback; forzable con `CHASE_MODEL_PROFILE=tiny`.

## Receta offline (sin clave, sin internet, sin servidor)

```bash
# chase.env
CHASE_PROVIDER=ollama
CHASE_MODEL_CHEAP=qwen2.5:0.5b
# CHASE_MODEL_PROFILE=tiny   # opcional: se detecta solo
```

En Android, `127.0.0.1` es el teléfono, no el PC: el runtime
local debe correr en el mismo equipo donde corre Chase.

**Requisitos mínimos honestos:** el binario de Chase es liviano
y lo determinista no necesita modelo; el requisito real lo pone
el modelo local que elijas (un 0.5B–3B cuantizado corre en
equipos modestos). Chase le quita al modelo el trabajo
agéntico, no le inventa conocimiento: un modelo pequeño redacta
peor y sabe menos, y así se declara.

**Prueba real:** además del harness con modelo falso no agéntico
(`TestManagedTinyRepairsNonAgenticLeakage`), el 2026-12-15 se
descargaron y probaron 6 modelos reales de 360M a 3B con
contexto de 2048 en el servidor de casa: tabla completa con
RAM, disco, tokens y recomendación por equipo en
[modelos-pequenos-offline-frontera.md](modelos-pequenos-offline-frontera.md).
Resumen: 2 GB → Qwen2.5-0.5B (4/5), 4 GB → Qwen2.5-1.5B (4/5),
8 GB → Qwen2.5-3B (5/5).
## Modelos pequeños probados de verdad (2026-12-15): cuál usar según tu RAM

No adivines: estos 6 modelos se descargaron y se probaron en el
servidor de casa (4 vCPU, 15 GB de RAM, sin GPU, con carga
paralela de otros servicios) con llama.cpp `b13358`,
`llama-server -c 2048` y Chase con
`CHASE_MODEL_CONTEXT_TOKENS=2048` —contexto pequeño de verdad,
sin *tool-calling* nativo—. Misma batería de 5 tareas en español
para todos: (1) cálculo determinista a 0 tokens, (2) redactar un
mensaje con cifras ya calculadas sin inventar, (3) resumen en 3
viñetas, (4) evidencia exacta (monto y fecha), (5) pregunta
sobre 121 notas con el dato escondido en la línea 74.

| Modelo (GGUF) | Disco | RAM pico del modelo* | RAM total recomendada | Resultado | Veredicto |
|---|---|---|---|---|---|
| SmolLM2-360M-Instruct Q8_0 | 386 MB | 570 MB | 2 GB | 3/5 | El más liviano; español flojo y se trunca redactando |
| **Qwen2.5-0.5B-Instruct Q4_K_M** | 491 MB | 646 MB | **2 GB** | **4/5** | **El mínimo recomendado**: rápido (15,8 s la batería) |
| Llama 3.2 1B Instruct Q4_K_M | 808 MB | 1.508 MB | 4 GB | 1/5 | No recomendado en español: alteró una cifra (2.590.000 → 259.000) |
| SmolLM2-1.7B-Instruct Q4_K_M | 1.056 MB | 2.824 MB | 6 GB | 3/5 | Mucha RAM para lo que entrega |
| **Qwen2.5-1.5B-Instruct Q4_K_M** | 1.117 MB | 1.888 MB | **4 GB** | **4/5** | **El equilibrio recomendado** |
| **Qwen2.5-3B-Instruct Q4_K_M** | 2.105 MB | 3.596 MB | **8 GB** | **5/5** | **La mejor calidad** si tu equipo da |

\* RAM pico (RSS) del proceso `llama-server` con contexto 2048,
medida en la prueba. Chase en sí suma ~36 MB
([requerimientos-ram-cpu.md](requerimientos-ram-cpu.md)); el
resto de la RAM recomendada es sistema operativo y holgura.
Licencias: Qwen2.5 y SmolLM2, Apache-2.0; Llama 3.2, licencia
comunitaria de Meta. Los tiempos son con el servidor cargado en
paralelo: en un equipo libre serán menores, pero no se afirma
una velocidad no medida.

**Tokens reales de la batería** (ledger de Chase, reportados por
llama.cpp): la tarea determinista costó **0 tokens en los 6
modelos**; redactar/resumir/evidencia costó ~870–1.170 tokens de
entrada por llamada (el sistema de Chase ya recortado para
contexto 2048) y 7–400 de salida según el modelo. Total de las
5 tareas: Qwen2.5-0.5B 3.756+163, Qwen2.5-1.5B 3.756+198,
Qwen2.5-3B 3.748+152 tokens.

**El defecto que la prueba cazó y el refinamiento aplicado:** la
tarea 5 falló en los 6 modelos en la primera corrida
(1.827–4.239 tokens de entrada): Chase troceaba las 121 notas en
5 llamadas y el modelo pequeño se truncaba, perdiendo el dato
del medio. Ahora, ante una pregunta sobre notas largas, Chase
extrae primero las líneas relevantes **a 0 tokens** (solape de
términos con la pregunta) y hace **una sola micro-llamada** con
solo esas líneas; si el modelo falla, entrega las líneas exactas
sin inventar. Repetida la tarea: **5 de 6 modelos entregaron el
dato exacto** (el 360M por la vía extractiva exacta, tras
truncarse el modelo; Llama 3.2 1B siguió fallando), con
1.035–1.339 tokens de entrada. El contexto pequeño dejó de ser
la limitante: la memoria y la búsqueda viven en Chase (Go), el
modelo solo redacta la respuesta final.

Receta con el recomendado según tu RAM (ejemplo 4 GB):

```bash
llama-server -m qwen2.5-1.5b-instruct-q4_k_m.gguf \
  --host 127.0.0.1 --port 8080 -c 2048
# chase.env
CHASE_PROVIDER=llamacpp
CHASE_MODEL_CHEAP=qwen2.5-1.5b-instruct
CHASE_MODEL_CONTEXT_TOKENS=2048
```

Con 2 GB usa `qwen2.5-0.5b-instruct-q4_k_m.gguf`; con 8 GB,
`qwen2.5-3b-instruct-q4_k_m.gguf`. Descarga los GGUF oficiales
de Qwen en Hugging Face (`Qwen/Qwen2.5-0.5B-Instruct-GGUF`,
`Qwen/Qwen2.5-1.5B-Instruct-GGUF`, `Qwen/Qwen2.5-3B-Instruct-GGUF`).


## Perfil `frontier`

En el tier fuerte: misma evidencia escasa reunida por
herramientas locales, contrato de evidencia citada y techo
duro de tokens. Forzable con `CHASE_MODEL_PROFILE=frontier`;
`normal` apaga el perfil especial.

## Auxiliares por categoría

Visión, imagen, video, voz, transcripción, embeddings, rerank
y decisiones se configuran por categoría con `/model <clase>`,
leyendo el catálogo vivo de tu API con precios listados —sin
listas quemadas ni cron—. Herramientas locales primero: el
auxiliar solo entra cuando lo local no alcanza. Detalle:
[modelos-auxiliares.md](modelos-auxiliares.md).

## Proveedores recomendados

OpenRouter primero, APIs oficiales de cada plataforma o modelo
local. Chase no recomienda plataformas grises; una
configuración compatible ya existente sigue funcionando sin
aparecer como recomendación. `/model` lista los modelos que tu
API muestre en vivo y `/status` muestra saldo y tokens por
modelo.

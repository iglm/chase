# Modelo local según tu hardware — sin API, sin complicaciones

[Español](modelo-local-segun-hardware.md) · [English](local-model-by-hardware.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

No todo el mundo tiene una clave API, y nadie debería necesitar ser
ingeniero para usar Chase. Por eso existe un solo comando:

```bash
chase modelo-local
```

## Qué hace, en palabras simples

1. **Mira tu equipo**: cuánta RAM tiene y cuántos núcleos.
2. **Te recomienda el mejor modelo local probado para ese equipo**
   (no adivina: son los modelos medidos en español el 2026-12-15,
   ver [modelos-pequenos-offline-frontera.md](modelos-pequenos-offline-frontera.md)).
3. **Te pregunta una sola cosa**, con tres opciones:
   `1)` descargar el modelo recomendado (una sola vez; luego trabaja
   sin internet, sin clave y sin costo por uso), `2)` pegar tu clave
   API en el instalador guiado, o `3)` ahora no.
4. Si eliges descargar, verifica el tamaño exacto de la descarga,
   guarda el modelo junto a tu configuración (en la USB si es
   portable) y deja `chase.env` listo solo.

## Recomendación según RAM (probada, no prometida)

| RAM del equipo | Modelo | Descarga | Prueba en español |
|---|---|---|---|
| 2 GB | Qwen2.5 0.5B | 491 MB | 4/5, el mínimo para PCs viejos |
| 4 GB | Qwen2.5 1.5B | 1.117 MB | 4/5, el equilibrio recomendado |
| 8 GB o más | Qwen2.5 1.5B | 1.117 MB | 4/5, el mayor probado con uso comercial libre |
| menos de 2 GB | ninguno honesto | — | usa clave API (`chase setup`) o modo determinista |

Licencia verificada por modelo (2026-12-16): Qwen2.5 0.5B y 1.5B son
Apache-2.0 (uso comercial permitido), descarga oficial desde Hugging
Face. **Qwen2.5 3B NO se recomienda ni se descarga**: aunque sacó
5/5 en la prueba, sus pesos son Qwen Research License, solo
investigación/evaluación, sin uso comercial. Ver
[licencias-monetizacion.md](licencias-monetizacion.md).

## El motor local

El modelo lo corre `llama-server` (llama.cpp) en tu propio equipo.
Al terminar la descarga, Chase te imprime el comando exacto, por
ejemplo:

```bash
llama-server -m ~/.chase/modelos/qwen2.5-1.5b-instruct-q4_k_m.gguf \
  --host 127.0.0.1 --port 8080 -c 2048
chase
```

En ChaseOS (USB Alpine) el primer arranque ofrece esta misma
elección antes del chat: modelo local según el PC donde conectaste
la USB, o pegar tu API. La configuración queda en la USB.

## Hugging Face y los demás motores locales (sin sesgo llama)

Corrección de Lucas (2026-12-16): Chase no debe contar la historia
como si solo existiera descargar un GGUF para llama.cpp. Son tres
capas distintas:

1. **La biblioteca: Hugging Face.** Es el gran almacén público de
   modelos abiertos (GGUF, safetensors, ONNX). De ahí descarga Chase
   su modelo probado, y de ahí sacan modelos casi todos los motores.
   Hugging Face no es un motor; su ruta en la nube (Inference
   Providers, `router.huggingface.co/v1`, con tu token HF) es una
   opción API más en `chase setup`, no es local.
2. **Los motores que corren el modelo en tu equipo**, todos con
   servidor compatible con OpenAI y ya en el selector de Chase:
   llama.cpp (el más liviano, PCs viejos y ChaseOS), Ollama (el más
   fácil en PC normal), LM Studio y Jan (apps con ventana, buscan en
   Hugging Face), GPT4All (equipos modestos), LocalAI (servidor
   local completo) y vLLM (alta gama con GPU, carga el modelo
   directo de Hugging Face).
3. **Las pasarelas locales** FreeLLM y freelm: unen tiers gratis
   detrás de un endpoint local usando tus claves. No son offline y
   Chase no las vende como tal.

`chase modelo-local` ahora **detecta si un motor ya corre en tu
equipo** y te ofrece usarlo sin descargar nada. Solo si ninguno
corre propone descargar el modelo probado de Hugging Face según tu
RAM. Mapa completo en cualquier momento:

```bash
chase modelo-local --motores
```

## Opciones

- `chase modelo-local --solo-recomendar` — solo mira y recomienda,
  no descarga nada.
- `chase modelo-local --si` — descarga el recomendado sin preguntar.
- `CHASE_RAM_GB=4 chase modelo-local` — si la detección automática
  no aplica en tu sistema, dile tú la RAM.

Chase sí usa IA, extremadamente eficientemente: lo frecuente se
resuelve con herramientas locales y el modelo —local o API— solo
entra donde aporta lenguaje.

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
| 8 GB o más | Qwen2.5 3B | ~2.105 MB | 5/5, la mejor calidad |
| menos de 2 GB | ninguno honesto | — | usa clave API (`chase setup`) o modo determinista |

Licencia de los modelos Qwen2.5: Apache-2.0, descarga oficial desde
Hugging Face (`Qwen/Qwen2.5-*-Instruct-GGUF`).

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

## Opciones

- `chase modelo-local --solo-recomendar` — solo mira y recomienda,
  no descarga nada.
- `chase modelo-local --si` — descarga el recomendado sin preguntar.
- `CHASE_RAM_GB=4 chase modelo-local` — si la detección automática
  no aplica en tu sistema, dile tú la RAM.

Chase sí usa IA, extremadamente eficientemente: lo frecuente se
resuelve con herramientas locales y el modelo —local o API— solo
entra donde aporta lenguaje.

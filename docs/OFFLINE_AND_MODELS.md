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

**Prueba real y límites:** el harness está probado con un
modelo falso no agéntico que fuga razonamiento y tool-calls y
termina entregando la respuesta limpia tras la reparación
(`TestManagedTinyRepairsNonAgenticLeakage`), con contexto
recortado y techo respetado. La calidad con un modelo concreto
de 0.5B–3B en hardware del usuario queda como prueba de campo
declarada, no afirmada sin medir.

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

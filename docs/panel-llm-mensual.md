# Panel mensual de LLM — que hace cada modelo y para que sirve

Actualizado: 2026-12-16 · Fuente: `https://openrouter.ai/api/v1/models?output_modalities=all` · 774 modelos

Este panel se regenera solo cada mes (GitHub Actions, dia 1) para decidir con datos que modelo usa Chase en cada trabajo. Precios en US$ por 1M de tokens entrada/salida; cambian, Chase los lee en vivo antes de gastar. Estar en el catalogo no prueba calidad en espanol: eso se prueba modelo por modelo antes de adoptarlo.

## Como decidir

| Trabajo | Que buscar en este panel |
|---|---|
| Trabajo diario | router `openrouter/auto` o texto barato con herramientas |
| Codigo fuerte | routers de codigo (`auto-code`, `pareto-code`) o especialista coder |
| Sin plata (saldo 0) | variantes `:free` de cada clase, declarado, nunca defecto silencioso |
| Sin afan | variantes `:batch`, mitad de precio: resumir libros, indexar, traducir |
| Resumir/extraer/clasificar | especialistas de decisiones o summarize/extract baratos |
| Investigar con citas | modelos con busqueda web (Sonar y similares) |
| Memoria y busqueda | embeddings + rerank, ojala gratis o locales |
| Sin internet | pesos abiertos descargables al motor propio de Chase, segun RAM y licencia |

## Resumen del mes

- Gratis (`:free`): 27 · Batch (`:batch`): 101 · Pesos abiertos: 235
- Decisiones: 53
- Embeddings: 48
- Rerank: 14
- Transcripcion: 40
- Voz: 51
- Imagen: 78
- Video: 33
- Audio: 5
- Texto: 452

## Catalogo local (sin internet, motor propio de Chase)

Chase descarga el modelo y su propio motor verificado; no depende de Ollama ni de ningun programa externo. `chase modelo-local` mira la RAM y recomienda. Probados en espanol en Chase:

| Modelo local | Equipo | Descarga | RAM | Espanol probado | Licencia |
|---|---|---|---|---|---|
| Qwen2.5 0.5B Q4_K_M | 2 GB | 491 MB | 646 MB | 4/5 | Apache-2.0 |
| Qwen2.5 1.5B Q4_K_M | 4 GB+ | 1117 MB | 1888 MB | 4/5 | Apache-2.0 |
| SmolLM2 360M Q8_0 | 2 GB | 386 MB | 570 MB | 3/5 | verificar al adoptar |
| SmolLM2 1.7B | 4 GB+ | 1056 MB | 2824 MB | 3/5 | verificar al adoptar |
| Llama 3.2 1B | 4 GB+ | 808 MB | 1508 MB | 1/5, no recomendado en espanol | verificar al adoptar |

Auxiliares locales: con el modelo local y el motor propio corren tambien texto, decisiones y embeddings en el equipo; rerank es BM25 local mas reorden del auxiliar de decisiones. Vision no se finge con un modelo solo-texto. Menos de 2 GB de RAM: API o herramientas deterministas.

Candidatos descargables del catalogo vivo: 235 modelos de pesos abiertos (nota «pesos abiertos, descargable» en las tablas de abajo), por clase: Decisiones 17, Embeddings 19, Rerank 2, Transcripcion 9, Imagen 2, Texto 186. Antes de adoptar uno: verificar licencia comercial, tamano GGUF segun RAM y espanol real; el panel mensual marca los nuevos.

## Decisiones (53)

clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar

| Modelo | Que hace | Para que sirve en Chase | Contexto | US$/1M in/out | Notas |
|---|---|---|---|---|---|
| `antdigital/lingdt-decision-fast-1.0:free` | text -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 32k | 0/0 | gratis, pesos abiertos, descargable |
| `nvidia/nemotron-3.5-decision-8b:free` | text -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 131k | 0/0 | gratis, pesos abiertos, descargable |
| `parallel/decisions-fast` | text -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 32k | 0/0 | - |
| `perplexity/pplx-decider-flash-v1.3:free` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 262k | 0/0 | gratis |
| `perplexity/pplx-decider-v1.3:free` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 262k | 0/0 | gratis |
| `respan/span-01-lite` | text -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | - | 0/0 | - |
| `respan/span-01-lite:free` | text -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | - | 0/0 | gratis |
| `~perplexity/pplx-decider-flash-latest:free` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 262k | 0/0 | gratis, alias movil |
| `~perplexity/pplx-decider-latest:free` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 262k | 0/0 | gratis, alias movil |
| `baseten/joey-1` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 16k | 0.01/0 | pesos abiertos, descargable |
| `perplexity/pplx-decider-flash-v1.2` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 262k | 0.01/0 | pesos abiertos, descargable, vence 2026-12-28 |
| `respan/span-02` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 131k | 0.01/0 | - |
| `~perplexity/pplx-decider-flash-latest` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 262k | 0.01/0 | alias movil, vence 2026-12-28 |
| `liquid/d1.2` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 65k | 0.02/0 | - |
| `liquid/d1.3` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 65k | 0.02/0 | - |
| `perplexity/pplx-decider-v1.2` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 262k | 0.02/0 | pesos abiertos, descargable |
| `respan/span-01` | text -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | - | 0.02/0 | - |
| `~liquid/d1-latest` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 65k | 0.02/0 | alias movil |
| `~perplexity/pplx-decider-latest` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 262k | 0.02/0 | alias movil |
| `baseten/elephant-1` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 16k | 0.035/0 | pesos abiertos, descargable |
| `baseten/groundhog-1` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 131k | 0.035/0 | pesos abiertos, descargable |
| `cloudflare/clef-flash` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 24k | 0.038/0 | pesos abiertos, descargable |
| `scaledown/classify-1` | text+image+file -> decisions | clasificar textos y documentos | 1000k | 0.04/0 | - |
| `jaredpalmer/kev-4b` | text -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 8k | 0.042/0 | pesos abiertos, descargable |
| `liquid/d1-ultra` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 32k | 0.042/0 | - |
| `liquid/d1.3-ultra` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 65k | 0.042/0 | - |
| `microsoft/microsoft-decision-1` | text -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 32k | 0.042/0 | - |
| `microsoft/microsoft-decision-1.1` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 32k | 0.042/0 | - |
| `morph/prism` | text -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 16k | 0.042/0 | - |
| `morph/reflex` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 65k | 0.042/0 | - |
| `nvidia/nemotron-3.5-decision-8b` | text -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 131k | 0.042/0 | pesos abiertos, descargable |
| `togethercomputer/tev1-4b-experimental` | text -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 32k | 0.042/0 | pesos abiertos, descargable |
| `typesafe/jev-1.13` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 262k | 0.042/0 | - |
| `typesafe/jev-1.14` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 262k | 0.042/0 | - |
| `~liquid/d1-ultra-latest` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 65k | 0.042/0 | alias movil |
| `~typesafe/jev-latest` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 262k | 0.042/0 | alias movil |
| `upstage/solar-decide` | text -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 524k | 0.05/0 | - |
| `upstage/solar-decide-flash` | text -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 524k | 0.05/0 | - |
| `nace-ai/drex-max` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 262k | 0.06/0 | vence 2026-12-19 |
| `nace-ai/drex-max-finance` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 262k | 0.06/0 | vence 2026-12-19 |
| `nace-ai/drex-max-v2` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 262k | 0.06/0 | - |
| `heygen/heygen-decision-1-turbo` | text+image+video+audio -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 262k | 0.09/0 | - |
| `baseten/bison-1` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 135k | 0.1/0 | pesos abiertos, descargable |
| `baseten/mammoth-1` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 16k | 0.1/0 | pesos abiertos, descargable |
| `cloudflare/clairic` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 65k | 0.1/0 | pesos abiertos, descargable |
| `google/gemini-decision-1` | text+image+audio+video+file -> decisions (busqueda web) | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 262k | 0.1/0 | - |
| `google/gemini-decision-2` | text+image+audio+video+file -> decisions (busqueda web) | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 262k | 0.1/0 | - |
| `openai/gpt-6-luna-decisions` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 1050k | 0.1/0 | - |
| `~google/gemini-decision-latest` | text+image+audio+video+file -> decisions (busqueda web) | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 262k | 0.1/0 | alias movil |
| `heygen/heygen-decision-1` | text+image+video+audio -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 262k | 0.14/0 | - |
| `cloudflare/clef-omni` | text+image+audio+video -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 65k | 0.15/0 | pesos abiertos, descargable |
| `cloudflare/clef` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 65k | 0.192/0 | pesos abiertos, descargable |
| `cloudflare/clef-2` | text+image -> decisions | clasificar y decidir rutas sin redactar: enrutar, etiquetar, aprobar/rechazar | 65k | 0.24/0 | pesos abiertos, descargable |

## Embeddings (48)

memoria semantica: convertir textos en vectores para buscar por significado

| Modelo | Que hace | Para que sirve en Chase | Contexto | US$/1M in/out | Notas |
|---|---|---|---|---|---|
| `nvidia/nemotron-3.5-embed-1b:free` | text+image -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 32k | 0/0 | gratis |
| `nvidia/nemotron-3.5-embed-8b:free` | text+image -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 32k | 0/0 | gratis |
| `perplexity/pplx-embed-v1-0.6b` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 32k | 0.004/0 | pesos abiertos, descargable |
| `baai/bge-base-en-v1.5` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 512 | 0.005/0 | pesos abiertos, descargable |
| `intfloat/e5-base-v2` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 512 | 0.005/0 | pesos abiertos, descargable |
| `sentence-transformers/all-minilm-l12-v2` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 512 | 0.005/0 | pesos abiertos, descargable |
| `sentence-transformers/all-minilm-l6-v2` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 512 | 0.005/0 | pesos abiertos, descargable |
| `sentence-transformers/all-mpnet-base-v2` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 512 | 0.005/0 | pesos abiertos, descargable |
| `sentence-transformers/multi-qa-mpnet-base-dot-v1` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 512 | 0.005/0 | pesos abiertos, descargable |
| `sentence-transformers/paraphrase-minilm-l6-v2` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 512 | 0.005/0 | pesos abiertos, descargable |
| `thenlper/gte-base` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 512 | 0.005/0 | pesos abiertos, descargable |
| `baai/bge-large-en-v1.5` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 512 | 0.01/0 | pesos abiertos, descargable |
| `baai/bge-m3` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 8k | 0.01/0 | pesos abiertos, descargable |
| `intfloat/e5-large-v2` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 512 | 0.01/0 | pesos abiertos, descargable |
| `intfloat/multilingual-e5-large` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 512 | 0.01/0 | pesos abiertos, descargable |
| `openai/text-embedding-3-small:batch` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 8k | 0.01/0 | batch mitad de precio |
| `qwen/qwen3-embedding-8b` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 40k | 0.01/0 | pesos abiertos, descargable |
| `thenlper/gte-large` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 512 | 0.01/0 | pesos abiertos, descargable |
| `nvidia/nemotron-3.5-embed-1b` | text+image -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 32k | 0.015/0 | - |
| `amazon/titan-embed-text-v2` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 8k | 0.02/0 | - |
| `mongodb/voyage-4-lite` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 32k | 0.02/0 | - |
| `openai/text-embedding-3-small` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 8k | 0.02/0 | - |
| `perplexity/pplx-embed-v2-context-0.6b` | text+image -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 32k | 0.02/0 | pesos abiertos, descargable |
| `qwen/qwen3-embedding-4b` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 32k | 0.02/0 | pesos abiertos, descargable |
| `perplexity/pplx-embed-v1-4b` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 32k | 0.03/0 | pesos abiertos, descargable |
| `openai/text-embedding-ada-002:batch` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 8k | 0.05/0 | batch mitad de precio |
| `mongodb/voyage-4` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 32k | 0.06/0 | - |
| `openai/text-embedding-3-large:batch` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 8k | 0.065/0 | batch mitad de precio |
| `google/gemini-embedding-001:batch` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 20k | 0.075/0 | batch mitad de precio |
| `cohere/embed-5-fast` | text+image -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 128k | 0.08/0 | - |
| `amazon/titan-embed-text-v1` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 8k | 0.1/0 | - |
| `cohere/embed-english-v3.0` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 512 | 0.1/0 | - |
| `cohere/embed-multilingual-v3.0` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 512 | 0.1/0 | - |
| `google/gemini-embedding-2:batch` | text+image+file+audio+video -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 8k | 0.1/0 | batch mitad de precio |
| `mistralai/mistral-embed-2312` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 8k | 0.1/0 | - |
| `openai/text-embedding-ada-002` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 8k | 0.1/0 | - |
| `cohere/embed-5-pro` | text+image -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 128k | 0.12/0 | - |
| `cohere/embed-v4` | image+text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 128k | 0.12/0 | - |
| `mongodb/voyage-4-large` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 32k | 0.12/0 | - |
| `mongodb/voyage-code-4` | text -> embeddings | programar: generar y corregir codigo | 32k | 0.12/0 | - |
| `mongodb/voyage-multimodal-3.5` | text+image -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 32k | 0.12/0 | - |
| `perplexity/pplx-embed-v2-context-9b` | text+image -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 32k | 0.12/0 | pesos abiertos, descargable |
| `openai/text-embedding-3-large` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 8k | 0.13/0 | - |
| `google/gemini-embedding-001` | text -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 20k | 0.15/0 | - |
| `mistralai/codestral-embed-2505` | text -> embeddings | programar: generar y corregir codigo | 8k | 0.15/0 | - |
| `google/gemini-embedding-2` | text+image+file+audio+video -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 8k | 0.2/0 | - |
| `google/gemini-embedding-2-preview` | text+image+file+audio+video -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 8k | 0.2/0 | - |
| `amazon/titan-embed-image-v1` | text+image -> embeddings | memoria semantica: convertir textos en vectores para buscar por significado | 128 | 0.8/0 | - |

## Rerank (14)

reordenar candidatos de busqueda para quedarse con los mejores

| Modelo | Que hace | Para que sirve en Chase | Contexto | US$/1M in/out | Notas |
|---|---|---|---|---|---|
| `amazon/rerank-v1` | text -> rerank | reordenar candidatos de busqueda para quedarse con los mejores | 512 | 0/0 | - |
| `cohere/rerank-4-fast` | text -> rerank | reordenar candidatos de busqueda para quedarse con los mejores | 32k | 0/0 | - |
| `cohere/rerank-4-pro` | text -> rerank | reordenar candidatos de busqueda para quedarse con los mejores | 32k | 0/0 | - |
| `cohere/rerank-v3.5` | text -> rerank | reordenar candidatos de busqueda para quedarse con los mejores | 4k | 0/0 | - |
| `nvidia/nemotron-3.5-rerank-8b:free` | text+image -> rerank | reordenar candidatos de busqueda para quedarse con los mejores | 32k | 0/0 | gratis |
| `cohere/rerank-5-fast` | text -> rerank | reordenar candidatos de busqueda para quedarse con los mejores | 32k | 0.02/0 | - |
| `mongodb/rerank-2.5-lite` | text -> rerank | reordenar candidatos de busqueda para quedarse con los mejores | 32k | 0.02/0 | - |
| `mongodb/rerank-3-lite` | text -> rerank | reordenar candidatos de busqueda para quedarse con los mejores | 32k | 0.02/0 | - |
| `cohere/rerank-5-pro` | text -> rerank | reordenar candidatos de busqueda para quedarse con los mejores | 32k | 0.05/0 | - |
| `mongodb/rerank-2.5` | text -> rerank | reordenar candidatos de busqueda para quedarse con los mejores | 32k | 0.05/0 | - |
| `mongodb/rerank-3` | text -> rerank | reordenar candidatos de busqueda para quedarse con los mejores | 32k | 0.05/0 | - |
| `nvidia/nemotron-3.5-rerank-8b` | text+image -> rerank | reordenar candidatos de busqueda para quedarse con los mejores | 32k | 0.05/0 | - |
| `qwen/qwen3-reranker-0.6b` | text -> rerank | reordenar candidatos de busqueda para quedarse con los mejores | 32k | 0.2/0 | pesos abiertos, descargable |
| `qwen/qwen3-reranker-8b` | text -> rerank | reordenar candidatos de busqueda para quedarse con los mejores | 40k | 0.2/0 | pesos abiertos, descargable |

## Transcripcion (40)

pasar audio a texto: notas de voz, reuniones, videos

| Modelo | Que hace | Para que sirve en Chase | Contexto | US$/1M in/out | Notas |
|---|---|---|---|---|---|
| `fish-audio/transcribe-2-pro:free` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | - | 0/0 | gratis |
| `qwen/qwen-audio-3.1-asr-flash` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | - | 0.15/0.47 | - |
| `qwen/qwen-audio-3.1-asr-flash-filetrans` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | - | 0.15/0.47 | - |
| `openai/gpt-4o-mini-transcribe` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | 128k | 1.25/5 | - |
| `google/gemini-3.5-transcribe` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | 98k | 2/12 | - |
| `openai/gpt-4o-transcribe` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | 128k | 2.5/10 | - |
| `nvidia/nemotron-3.5-asr-streaming-multilingual-0.6b` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | - | 3.325/0 | pesos abiertos, descargable |
| `openai/whisper-large-v3-turbo` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | - | 3.33/0 | pesos abiertos, descargable |
| `qwen/qwen3-asr-0.6b` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | - | 3.33/0 | pesos abiertos, descargable |
| `openai/whisper-large-v3` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | - | 7.5/0 | pesos abiertos, descargable |
| `qwen/qwen3-asr-1.7b` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | - | 7.5/0 | pesos abiertos, descargable |
| `cohere/transcribe-2-nano` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | - | 8.33/0 | - |
| `nvidia/nemotron-3.5-transcribe` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | - | 16.66/0 | pesos abiertos, descargable |
| `mistralai/voxtral-mini-3b-2507` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | - | 16.67/0 | pesos abiertos, descargable |
| `moondream/parakeet-ultra` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | - | 16.67/0 | pesos abiertos, descargable |
| `nvidia/parakeet-tdt-0.6b-v3` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | - | 16.67/0 | - |
| `cohere/transcribe-2` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | - | 25/0 | - |
| `x-ai/grok-stt-2.0` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | - | 27.78/0 | - |
| `mistralai/voxtral-mini-transcribe-3-0:batch` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | 65k | 29.17/0 | batch mitad de precio |
| `mistralai/voxtral-small-transcribe-3-0:batch` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | 65k | 33.33/0 | batch mitad de precio |
| `meta/muse-voice-transcribe-1.0` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | - | 50/0 | - |
| `mistralai/voxtral-mini-transcribe` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | 16k | 50/0 | - |
| `mistralai/voxtral-small-24b-2507-stt` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | - | 50/0 | pesos abiertos, descargable |
| `mistralai/voxtral-mini-transcribe-3-0` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | 65k | 58.33/0 | - |
| `elevenlabs/scribe-v2` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | - | 61.11/0 | - |
| `elevenlabs/scribe-v2-medical` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | - | 61.11/0 | - |
| `mistralai/voxtral-small-transcribe-3-0` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | 65k | 66.67/0 | - |
| `deepgram/nova-3` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | - | 71.67/0 | - |
| `openai/gpt-transcribe` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | - | 75/0 | - |
| `assemblyai/universal-3-5-pro` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | - | 83.33/0 | - |
| `assemblyai/universal-3-6-pro` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | - | 83.33/0 | - |
| `fish-audio/transcribe-1` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | - | 100/0 | - |
| `fish-audio/transcribe-1-pro` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | - | 100/0 | - |
| `openai/whisper-1` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | - | 100/0 | - |
| `stepfun/stepaudio-3-asr-max` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | - | 166.7/0 | - |
| `google/chirp-3` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | - | 266.7/0 | - |
| `microsoft/mai-transcribe-2` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | - | 1e+05/0 | - |
| `microsoft/mai-transcribe-2.5` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | - | 1e+05/0 | - |
| `microsoft/azure-llm-speech` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | - | 3.6e+05/0 | - |
| `microsoft/mai-transcribe-1.5` | audio -> transcription | pasar audio a texto: notas de voz, reuniones, videos | - | 3.6e+05/0 | vence 2026-12-22 |

## Voz (51)

leer en voz alta: respuestas habladas, podcasts, accesibilidad

| Modelo | Que hace | Para que sirve en Chase | Contexto | US$/1M in/out | Notas |
|---|---|---|---|---|---|
| `bytedance-seed/seed-audio-1-0` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 0/2500 | - |
| `bytedance-seed/seed-audio-1-5` | text+image+audio+video -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 0/2500 | - |
| `fish-audio/s2.1-pro-free:free` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 0/0 | gratis |
| `fish-audio/s3-pro:free` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 0/0 | gratis |
| `heygen/heygen-voice-1-turbo:free` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 0/0 | gratis |
| `qwen/qwen-audio-3.1-tts-flash` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 0.23/1.87 | - |
| `google/gemini-2.5-flash-tts` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | 8k | 0.5/10 | - |
| `google/gemini-3.8-flash-lite-tts` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | 32k | 0.5/6 | - |
| `google/gemini-3.8-flash-tts` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | 32k | 0.5/9 | - |
| `qwen/qwen-audio-3.1-tts-next` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 0.93/1.87 | - |
| `hexgrad/kokoro-82m` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | 4k | 0.99/0 | - |
| `google/gemini-2.5-pro-tts` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | 8k | 1/20 | - |
| `google/gemini-3.1-flash-tts-preview` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | 32k | 1/20 | - |
| `heygen/heygen-voice-1-turbo` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 4/0 | - |
| `canopylabs/orpheus-3b-0.1-ft` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | 4k | 7/0 | - |
| `sesame/csm-1b` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | 4k | 7/0 | - |
| `fish-audio/drama-3` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 10/0 | - |
| `mistralai/voxtral-mini-tts-3-0` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | 4k | 13/0 | - |
| `stepfun/stepaudio-3-tts` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 14/0 | - |
| `assemblyai/assemblyai-tts-1` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 15/0 | - |
| `assemblyai/assemblyai-tts-1-1` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 15/0 | - |
| `fish-audio/s1` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 15/0 | vence 2026-12-31 |
| `fish-audio/s2-pro` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 15/0 | - |
| `fish-audio/s2.1-pro` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 15/0 | - |
| `fish-audio/s3-pro` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 15/0 | - |
| `heygen/heygen-voice-1` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 15/0 | - |
| `microsoft/mai-voice-2-flash` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 15/0 | vence 2026-12-31 |
| `microsoft/mai-voice-2.1-flash` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 15/0 | - |
| `qwen/qwen-audio-3.0-tts-flash` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 15/0 | - |
| `speechify/simba-3.5` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 15/0 | - |
| `x-ai/grok-voice-tts-1.0` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | 15k | 15/0 | - |
| `mistralai/voxtral-mini-tts-2603` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | 4k | 16/0 | - |
| `bytedance-seed/seed-tts-3-0` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 20/0 | - |
| `qwen/qwen-audio-3.0-tts-plus` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 20/0 | - |
| `qwen/qwen3-tts-1.7b` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | 4k | 20/0 | - |
| `microsoft/mai-voice-2` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 22/0 | vence 2026-12-31 |
| `microsoft/mai-voice-2.1` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 22/0 | - |
| `deepgram/aura-2` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 30/0 | - |
| `qwen/qwen-audio-3.1-tts-plus` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 30/0 | - |
| `elevenlabs/eleven-flash-v2` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 40/0 | - |
| `elevenlabs/eleven-flash-v2.5` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 40/0 | - |
| `elevenlabs/eleven-turbo-v2` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 40/0 | - |
| `elevenlabs/eleven-turbo-v2.5` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 40/0 | - |
| `elevenlabs/eleven-v3-conversational` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 40/0 | - |
| `elevenlabs/eleven-v4-turbo` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 40/0 | - |
| `deepgram/flux-tts` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 45/0 | - |
| `minimax/speech-2.8-turbo` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 60/0 | - |
| `elevenlabs/eleven-multilingual-v2` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 80/0 | - |
| `elevenlabs/eleven-v3` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 80/0 | - |
| `elevenlabs/eleven-v4` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 80/0 | - |
| `minimax/speech-2.8-hd` | text -> speech | leer en voz alta: respuestas habladas, podcasts, accesibilidad | - | 100/0 | - |

## Imagen (78)

crear o editar imagenes: portadas, ilustraciones, quitar fondo

| Modelo | Que hace | Para que sirve en Chase | Contexto | US$/1M in/out | Notas |
|---|---|---|---|---|---|
| `openrouter/auto` | text+image+audio+file+video -> text+image (herramientas, razonamiento) | router de OpenRouter: elige solo el modelo segun la pregunta | 2000k | abierto/abierto | - |
| `openrouter/auto-beta` | text+image+audio+file+video -> text+image (herramientas, razonamiento) | router de OpenRouter: elige solo el modelo segun la pregunta | 2000k | abierto/abierto | - |
| `openrouter/auto-code` | text+image+audio+file+video -> text+image (herramientas, razonamiento) | router de OpenRouter: elige solo el modelo segun la pregunta | 2000k | abierto/abierto | - |
| `black-forest-labs/flux-3-1-image` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 46k | 0/0 | - |
| `black-forest-labs/flux-3-image` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 46k | 0/0 | - |
| `black-forest-labs/flux-3-image-klein` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 46k | 0/0 | - |
| `black-forest-labs/flux.2-flex` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 67k | 0/0 | - |
| `black-forest-labs/flux.2-klein-4b` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 40k | 0/0 | pesos abiertos, descargable |
| `black-forest-labs/flux.2-max` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 46k | 0/0 | - |
| `black-forest-labs/flux.2-pro` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 46k | 0/0 | - |
| `bytedance-seed/seedream-4.5` | image+text -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 4k | 0/0 | - |
| `bytedance-seed/seedream-5-0-flash` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | - | 0/0 | - |
| `bytedance-seed/seedream-5-0-lite` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | - | 0/0 | - |
| `bytedance-seed/seedream-5-0-pro` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | - | 0/0 | - |
| `bytedance-seed/seedream-5-5` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | - | 0/0 | - |
| `krea/k3-edit` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0/0 | - |
| `krea/krea-2-large` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0/0 | - |
| `krea/krea-2-medium` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0/0 | - |
| `krea/krea-2-medium-turbo` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0/0 | - |
| `meta/muse-image` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0/0 | - |
| `qwen/qwen-image-2.1-pro` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0/0 | - |
| `qwen/qwen-image-2.1-turbo` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0/0 | - |
| `qwen/qwen-image-3` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0/0 | - |
| `qwen/qwen-image-3-pro` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0/0 | - |
| `recraft/recraft-v2` | text -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0/0 | - |
| `recraft/recraft-v3` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0/0 | - |
| `recraft/recraft-v4` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0/0 | - |
| `recraft/recraft-v4-pro` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0/0 | - |
| `recraft/recraft-v4-pro-vector` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0/0 | - |
| `recraft/recraft-v4-styles` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0/0 | - |
| `recraft/recraft-v4-styles-pro` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0/0 | - |
| `recraft/recraft-v4-styles-pro-vector` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0/0 | - |
| `recraft/recraft-v4-styles-vector` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0/0 | - |
| `recraft/recraft-v4-vector` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0/0 | - |
| `recraft/recraft-v4.1` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0/0 | - |
| `recraft/recraft-v4.1-flash` | text -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0/0 | - |
| `recraft/recraft-v4.1-flash-v2` | text -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0/0 | - |
| `recraft/recraft-v4.1-pro` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0/0 | - |
| `recraft/recraft-v4.1-pro-vector` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0/0 | - |
| `recraft/recraft-v4.1-utility` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0/0 | - |
| `recraft/recraft-v4.1-utility-pro` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0/0 | - |
| `recraft/recraft-v4.1-vector` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0/0 | - |
| `recraft/remove-background` | image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | - | 0/0 | - |
| `sourceful/riverflow-v2-fast` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 8k | 0/0 | - |
| `sourceful/riverflow-v2-pro` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 8k | 0/0 | - |
| `sourceful/riverflow-v2.5-fast` | text+image -> image (razonamiento) | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 32k | 0/0 | - |
| `sourceful/riverflow-v2.5-pro` | text+image -> image (razonamiento) | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 32k | 0/0 | - |
| `sourceful/riverflow-v2.6-pro` | text+image -> image (razonamiento) | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 32k | 0/0 | - |
| `tencent/hy-image-v3.5-preview` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 100k | 0/0 | - |
| `tencent/hy-world-2.1-panorama` | text -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 4k | 0/0 | - |
| `x-ai/grok-imagine-image-2.0` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0/0 | - |
| `x-ai/grok-imagine-image-2.0:batch` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0/0 | batch mitad de precio |
| `google/gemini-3.1-flash-lite-image:batch` | image+text -> image+text (razonamiento, busqueda web) | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0.125/0.75 | batch mitad de precio |
| `google/gemini-3.1-flash-lite-image` | image+text -> image+text (razonamiento, busqueda web) | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0.25/1.5 | - |
| `google/gemini-2.5-flash-image` | image+text -> image+text (busqueda web) | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 32k | 0.3/2.5 | vence 2027-03-15 |
| `google/gemini-3.1-flash-image` | image+text -> image+text (razonamiento, busqueda web) | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 131k | 0.5/3 | - |
| `google/gemini-3.1-flash-image-preview` | image+text -> image+text (razonamiento, busqueda web) | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0.5/3 | vence 2026-12-28 |
| `google/gemini-nano-banana-2.1:batch` | image+text -> image+text (herramientas, razonamiento, busqueda web) | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 0.75/3.75 | batch mitad de precio |
| `google/gemini-nano-banana-2.1` | image+text -> image+text (herramientas, razonamiento, busqueda web) | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 1.5/7.5 | - |
| `google/gemini-nano-banana-3` | image+text -> image+text (herramientas, razonamiento, busqueda web) | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 131k | 1.5/7.5 | - |
| `microsoft/mai-image-2.6-flash` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 4k | 1.75/0 | - |
| `microsoft/mai-image-2.7-flash` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 4k | 1.75/0 | - |
| `google/gemini-3-pro-image` | image+text -> image+text (herramientas, razonamiento, busqueda web) | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 131k | 2/12 | - |
| `google/gemini-3-pro-image-preview` | image+text -> image+text (razonamiento, busqueda web) | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 65k | 2/12 | vence 2026-12-28 |
| `minimax/minimax-h3-image` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 4k | 2.3/0 | pesos abiertos, descargable |
| `minimax/minimax-h3-image-highspeed` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 4k | 2.3/0 | - |
| `openai/gpt-image-2.5-flare:batch` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 400k | 4/4 | batch mitad de precio |
| `openai/gpt-image-2.5-sunburst:batch` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 400k | 4/4 | batch mitad de precio |
| `openai/gpt-image-2.6-flare:batch` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 400k | 4/4 | batch mitad de precio |
| `openai/gpt-image-2.6-sunburst:batch` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 400k | 4/4 | batch mitad de precio |
| `microsoft/mai-image-2.6` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 4k | 5/0 | - |
| `microsoft/mai-image-2.7` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 4k | 5/0 | - |
| `openai/gpt-5.4-image-2` | image+text+file -> image+text (razonamiento, busqueda web) | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 272k | 8/15 | - |
| `openai/gpt-image-2` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 400k | 8/8 | vence 2027-02-10 |
| `openai/gpt-image-2.5-flare` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 400k | 8/8 | - |
| `openai/gpt-image-2.5-sunburst` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 400k | 8/8 | - |
| `openai/gpt-image-2.6-flare` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 400k | 8/8 | - |
| `openai/gpt-image-2.6-sunburst` | text+image -> image | crear o editar imagenes: portadas, ilustraciones, quitar fondo | 400k | 8/8 | - |

## Video (33)

crear video desde texto o imagen: clips y tutoriales

| Modelo | Que hace | Para que sirve en Chase | Contexto | US$/1M in/out | Notas |
|---|---|---|---|---|---|
| `alibaba/happyhorse-1.0` | text+image -> video | crear video desde texto o imagen: clips y tutoriales | - | 0/0 | - |
| `alibaba/happyhorse-1.1` | text+image -> video | crear video desde texto o imagen: clips y tutoriales | - | 0/0 | - |
| `alibaba/happywan` | text+image+video+audio -> video | crear video desde texto o imagen: clips y tutoriales | - | 0/0 | - |
| `alibaba/happywan-prime` | text+image+video+audio -> video | crear video desde texto o imagen: clips y tutoriales | - | 0/0 | - |
| `alibaba/wan-3.0` | text+image+video+audio -> video | crear video desde texto o imagen: clips y tutoriales | - | 0/0 | - |
| `alibaba/wan-3.0-prime` | text+image+video+audio -> video | crear video desde texto o imagen: clips y tutoriales | - | 0/0 | - |
| `black-forest-labs/flux-3-1-video` | text+image+video+audio -> video | crear video desde texto o imagen: clips y tutoriales | - | 0/0 | - |
| `black-forest-labs/flux-3-video` | text+image+video -> video | crear video desde texto o imagen: clips y tutoriales | - | 0/0 | - |
| `black-forest-labs/flux-video-edit` | text+video -> video | crear video desde texto o imagen: clips y tutoriales | - | 0/0 | - |
| `black-forest-labs/flux-video-upscale` | text+video -> video | crear video desde texto o imagen: clips y tutoriales | - | 0/0 | - |
| `bytedance/seedance-2.0` | text+image+video+audio -> video | crear video desde texto o imagen: clips y tutoriales | - | 0/0 | - |
| `bytedance/seedance-2.0-fast` | text+image+video+audio -> video | crear video desde texto o imagen: clips y tutoriales | - | 0/0 | - |
| `bytedance/seedance-2.0-mini` | text+image+video+audio -> video | crear video desde texto o imagen: clips y tutoriales | - | 0/0 | - |
| `bytedance/seedance-2.5` | text+image+video+audio -> video | crear video desde texto o imagen: clips y tutoriales | - | 0/0 | - |
| `bytedance/seedance-2.5-flash` | text+image+video+audio -> video | crear video desde texto o imagen: clips y tutoriales | - | 0/0 | - |
| `google/veo-3.1` | text+image -> video | crear video desde texto o imagen: clips y tutoriales | - | 0/0 | - |
| `google/veo-3.1-fast` | text+image -> video | crear video desde texto o imagen: clips y tutoriales | - | 0/0 | - |
| `google/veo-3.1-lite` | text+image -> video | crear video desde texto o imagen: clips y tutoriales | - | 0/0 | - |
| `heygen/avatar-iv` | text+image+audio -> video | crear video desde texto o imagen: clips y tutoriales | - | 0/0 | - |
| `heygen/heygen-avatar-6` | text+image+video+audio -> video | crear video desde texto o imagen: clips y tutoriales | - | 0/0 | - |
| `heygen/heygen-avatar-6-turbo` | text+image+video+audio -> video | crear video desde texto o imagen: clips y tutoriales | - | 0/0 | - |
| `heygen/heygen-video-1` | text+image+video+audio -> video | crear video desde texto o imagen: clips y tutoriales | - | 0/0 | - |
| `minimax/hailuo-2.3` | text+image -> video | crear video desde texto o imagen: clips y tutoriales | - | 0/0 | - |
| `minimax/hailuo-3` | text+image+video+audio -> video | crear video desde texto o imagen: clips y tutoriales | - | 0/0 | - |
| `minimax/hailuo-3-max` | text+image -> video | crear video desde texto o imagen: clips y tutoriales | - | 0/0 | - |
| `runway/aleph-2` | text+image+video -> video | crear video desde texto o imagen: clips y tutoriales | - | 0/0 | - |
| `runway/gen-4.5` | text+image -> video | crear video desde texto o imagen: clips y tutoriales | - | 0/0 | - |
| `tbc/mischief-1` | text+image -> video | crear video desde texto o imagen: clips y tutoriales | - | 0/0 | - |
| `x-ai/grok-imagine-video` | text+image+video -> video | crear video desde texto o imagen: clips y tutoriales | - | 0/0 | - |
| `x-ai/grok-imagine-video-1.5` | text+image -> video | crear video desde texto o imagen: clips y tutoriales | - | 0/0 | - |
| `x-ai/grok-imagine-video-1.5-lite` | text+image -> video | crear video desde texto o imagen: clips y tutoriales | - | 0/0 | - |
| `google/gemini-omni-1.1-flash` | text+image+video -> text+video (razonamiento, busqueda web) | crear video desde texto o imagen: clips y tutoriales | 131k | 1.5/9 | - |
| `google/gemini-omni-1.2-flash` | text+image+video -> text+video (razonamiento, busqueda web) | crear video desde texto o imagen: clips y tutoriales | 131k | 1.5/9 | - |

## Audio (5)

conversar por audio de entrada y salida

| Modelo | Que hace | Para que sirve en Chase | Contexto | US$/1M in/out | Notas |
|---|---|---|---|---|---|
| `google/lyria-3-clip-preview` | text+image -> text+audio | conversar por audio de entrada y salida | 1048k | 0/0 | - |
| `google/lyria-3-pro-preview` | text+image -> text+audio | conversar por audio de entrada y salida | 1048k | 0/0 | - |
| `google/lyria-4` | text+audio -> text+audio | conversar por audio de entrada y salida | 1048k | 0/0 | - |
| `openai/gpt-audio-mini` | text+audio -> text+audio (herramientas) | conversar por audio de entrada y salida | 128k | 0.6/2.4 | vence 2027-01-20 |
| `openai/gpt-audio` | text+audio -> text+audio (herramientas) | conversar por audio de entrada y salida | 128k | 2.5/10 | vence 2027-01-20 |

## Texto (452)

chat, redaccion, codigo, analisis: el trabajo general del modelo principal

| Modelo | Que hace | Para que sirve en Chase | Contexto | US$/1M in/out | Notas |
|---|---|---|---|---|---|
| `nvidia/switchyard` | text -> text | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 1000k | abierto/abierto | - |
| `openrouter/bodybuilder` | text -> text | router de OpenRouter: elige solo el modelo segun la pregunta | 128k | abierto/abierto | - |
| `openrouter/fusion` | text -> text | router de OpenRouter: elige solo el modelo segun la pregunta | 1000k | abierto/abierto | - |
| `openrouter/pareto-code` | text -> text (herramientas, razonamiento) | router de OpenRouter: elige solo el modelo segun la pregunta | 2000k | abierto/abierto | - |
| `typesafe/jev-router` | audio+file+image+text+video -> text (herramientas, razonamiento) | router: elige solo el modelo segun la pregunta | 1000k | abierto/abierto | - |
| `~unbiased/pareto-latest` | text+image -> text | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | abierto/abierto | alias movil |
| `google/gemma-4-26b-a4b-it:free` | image+text+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0/0 | gratis, pesos abiertos, descargable |
| `google/gemma-4-31b-it:free` | image+text+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0/0 | gratis, pesos abiertos, descargable |
| `liquid/lfm-3-1.7b:free` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 262k | 0/0 | gratis, pesos abiertos, descargable |
| `nvidia/nemotron-3-nano-omni-30b-a3b-reasoning:free` | text+audio+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 256k | 0/0 | gratis, pesos abiertos, descargable |
| `nvidia/nemotron-3-ultra-550b-a55b:free` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 1000k | 0/0 | gratis, pesos abiertos, descargable |
| `nvidia/nemotron-3.5-lightning:free` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 1000k | 0/0 | gratis, pesos abiertos, descargable |
| `nvidia/nemotron-3.5-super-vl:free` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1000k | 0/0 | gratis, pesos abiertos, descargable |
| `openrouter/free` | text+image -> text (herramientas, razonamiento) | router de OpenRouter: elige solo el modelo segun la pregunta | 200k | 0/0 | - |
| `recursive/flint-v1.1:free` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 262k | 0/0 | gratis, pesos abiertos, descargable |
| `scaledown/toolcall-fast:free` | text -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 100k | 0/0 | gratis |
| `scaledown/toolcall:free` | text -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 1000k | 0/0 | gratis |
| `z-ai/glm-5.3:free` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 1048k | 0/0 | gratis, pesos abiertos, descargable |
| `~recursive/flint-latest:free` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 262k | 0/0 | gratis, alias movil |
| `~z-ai/glm-latest:free` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 1048k | 0/0 | gratis, alias movil |
| `inclusionai/ling-3.0-flash` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 262k | 0.021/0.063 | pesos abiertos, descargable |
| `z-ai/glm-5.3-flash:batch` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.023/0.068 | batch mitad de precio, pesos abiertos, descargable |
| `openai/gpt-oss-20b:batch` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 131k | 0.024/0.112 | batch mitad de precio, pesos abiertos, descargable |
| `qwen/qwen4-35b-a3b` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.024/0.144 | pesos abiertos, descargable |
| `thinkingmachines/inkling-2-mini:tee` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.0241/0.0965 | pesos abiertos, descargable |
| `mistralai/mistral-nemo` | text -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 131k | 0.029/0.03 | pesos abiertos, descargable |
| `qwen/qwen4-35b-a3b:tee` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.029/0.175 | pesos abiertos, descargable |
| `openai/gpt-oss-120b:batch` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 131k | 0.0296/0.136 | batch mitad de precio, pesos abiertos, descargable |
| `inference-net/schematron-v2-turbo` | text -> text | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 128k | 0.03/0.15 | pesos abiertos, descargable |
| `nvidia/nemotron-3.5-lightning` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 1048k | 0.03/0.15 | pesos abiertos, descargable |
| `openai/gpt-oss-20b` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 131k | 0.03/0.13 | pesos abiertos, descargable |
| `qwen/qwen3.7-flash` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1000k | 0.03/0.13 | - |
| `upstage/solar-mini-4-5` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 524k | 0.03/0.12 | - |
| `google/gemma-4-26b-a4b-it:tee` | image+text+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.032/0.117 | pesos abiertos, descargable |
| `amazon/nova-micro-v1` | text -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 128k | 0.035/0.14 | - |
| `deepseek/deepseek-v4.1-flash-1017:batch` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.035/0.149 | batch mitad de precio, pesos abiertos, descargable |
| `qwen/qwen3.8-27b` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1024k | 0.035/1.5 | pesos abiertos, descargable |
| `cohere/command-r7b-12-2024` | text -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 128k | 0.0375/0.15 | pesos abiertos, descargable |
| `sao10k/l3-lunaris-8b` | text -> text | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 8k | 0.04/0.05 | pesos abiertos, descargable |
| `scaledown/extract` | text+image+file -> text | extraer datos estructurados de documentos | 1000k | 0.04/0 | - |
| `scaledown/summarize` | text+image+file -> text | resumir documentos largos barato | 1000k | 0.04/0 | - |
| `tencent/hy-mt2-1.8b` | text -> text | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 8k | 0.044/0.177 | pesos abiertos, descargable |
| `deepseek/deepseek-v4.1-flash-1017` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.045/0.25 | pesos abiertos, descargable |
| `deepseek/deepseek-v4-flash-0731:batch` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 1048k | 0.048/0.144 | batch mitad de precio, pesos abiertos, descargable |
| `anthropic/claude-haiku-5.5:batch` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 0.05/0.25 | batch mitad de precio |
| `deepseek/deepseek-v4.1-flash` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.05/0.48 | pesos abiertos, descargable |
| `deepseek/deepseek-v4.1-flash-1214:batch` | text+image -> text (razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.05/0.2 | batch mitad de precio, pesos abiertos, descargable |
| `deepseek/deepseek-v4.1-flash:batch` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.05/0.15 | batch mitad de precio, pesos abiertos, descargable |
| `google/gemma-3-12b-it` | text+image -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 131k | 0.05/0.15 | pesos abiertos, descargable |
| `google/gemma-3-4b-it` | text+image -> text | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 131k | 0.05/0.1 | pesos abiertos, descargable |
| `inference-net/schematron-v2-small` | text -> text | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 128k | 0.05/0.23 | pesos abiertos, descargable |
| `liquid/lfm-2.5-24b-a2b` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 128k | 0.05/0.7 | pesos abiertos, descargable |
| `meta-llama/llama-3.1-8b-instruct` | text -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 131k | 0.05/0.08 | pesos abiertos, descargable |
| `meta-llama/llama-3.2-3b-instruct` | text -> text | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 131k | 0.05/0.33 | pesos abiertos, descargable |
| `mistralai/mistral-small-24b-instruct-2501` | text -> text | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 32k | 0.05/0.08 | pesos abiertos, descargable |
| `openai/gpt-5-nano` | text+image+file -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 400k | 0.05/0.4 | vence 2027-02-09 |
| `openai/gpt-6-luna-pro:batch` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 0.05/0.25 | batch mitad de precio |
| `openai/gpt-6-luna:batch` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 0.05/0.25 | batch mitad de precio |
| `amazon/nova-lite-v1` | text+image -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 300k | 0.06/0.24 | - |
| `deepseek/deepseek-v4-flash-0731` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 1048k | 0.06/0.18 | pesos abiertos, descargable |
| `ibm-granite/granite-4.2-8b` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 131k | 0.06/0.15 | pesos abiertos, descargable |
| `nvidia/nemotron-3-nano-30b-a3b` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 262k | 0.06/0.24 | pesos abiertos, descargable |
| `qwen/qwen3.8-27b:tee` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.06/1.25 | pesos abiertos, descargable |
| `~deepseek/deepseek-v4-flash-latest` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 1048k | 0.06/0.18 | alias movil |
| `z-ai/glm-4.7-flash` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 131k | 0.0605/0.4 | pesos abiertos, descargable |
| `qwen/qwen3.5-35b-a3b` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.065/0.75 | pesos abiertos, descargable |
| `qwen/qwen3.5-flash-02-23` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1000k | 0.065/0.26 | - |
| `z-ai/glm-5.3` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 1048k | 0.0697/1.4 | pesos abiertos, descargable |
| `meta/muse-ember-1.1` | text+image+video+file+audio -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 0.07/0.35 | - |
| `microsoft/phi-4` | text -> text | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 16k | 0.07/0.14 | pesos abiertos, descargable, vence 2026-12-31 |
| `particle-ai/particle-1` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.07/0.5 | - |
| `tencent/hy4-flash` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.07/0.281 | pesos abiertos, descargable |
| `qwen/qwen3.5-9b` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.074/0.108 | pesos abiertos, descargable |
| `tencent/hy-mt2-30b-a3b` | text -> text | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 8k | 0.074/0.295 | pesos abiertos, descargable |
| `tencent/hy-mt2-7b` | text -> text | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 8k | 0.074/0.295 | pesos abiertos, descargable |
| `z-ai/glm-5.3-flash` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.074/0.24 | pesos abiertos, descargable |
| `~z-ai/glm-flash-latest` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.074/0.24 | alias movil |
| `inclusionai/ling-3.1-flash` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 1048k | 0.075/0.225 | pesos abiertos, descargable |
| `mistralai/ministral-8b-2512:batch` | text+image -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.075/0.075 | batch mitad de precio, pesos abiertos, descargable |
| `mistralai/mistral-small-2603:batch` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.075/0.3 | batch mitad de precio, pesos abiertos, descargable |
| `mistralai/mistral-small-3.2-24b-instruct` | image+text -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 131k | 0.075/0.2 | pesos abiertos, descargable |
| `nvidia/nemotron-3-super-120b-a12b` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 262k | 0.075/0.4 | pesos abiertos, descargable |
| `openai/gpt-4o-mini:batch` | text+image+file -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 128k | 0.075/0.3 | batch mitad de precio |
| `prism-ml/ternary-bonsai-2-27b` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.075/0.5 | pesos abiertos, descargable |
| `thinkingmachines/inkling-2-mini` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.075/0.3 | pesos abiertos, descargable |
| `google/gemma-3-27b-it` | text+image -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 131k | 0.08/0.16 | pesos abiertos, descargable |
| `gryphe/mythomax-l2-13b` | text -> text | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 4k | 0.08/0.11 | pesos abiertos, descargable |
| `liquid/lfm-3-1.7b` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 262k | 0.08/0.2 | pesos abiertos, descargable |
| `prism-ml/ternary-bonsai-2-9b` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.08/0.13 | pesos abiertos, descargable |
| `qwen/qwen3-32b` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 131k | 0.08/0.28 | pesos abiertos, descargable |
| `z-ai/glm-5.3-flash:tee` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.08/0.5 | pesos abiertos, descargable |
| `~z-ai/glm-flash-latest:tee` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.08/0.5 | alias movil |
| `deepseek/deepseek-v4-flash` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 1048k | 0.09/0.18 | pesos abiertos, descargable |
| `google/gemma-4-26b-a4b-it` | image+text+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.09/0.27 | pesos abiertos, descargable |
| `openai/gpt-oss-120b` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 131k | 0.09/0.36 | pesos abiertos, descargable |
| `qwen/qwen3-235b-a22b-2507` | text -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 262k | 0.09/0.55 | pesos abiertos, descargable |
| `qwen/qwen3-next-80b-a3b-instruct` | text -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 262k | 0.09/1.1 | pesos abiertos, descargable |
| `upstage/solar-pro-4-contributor` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 524k | 0.09/0.36 | - |
| `google/gemma-4-31b-it:tee` | image+text+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 131k | 0.096/0.296 | pesos abiertos, descargable |
| `anthropic/claude-haiku-5.5` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 0.1/0.5 | - |
| `bytedance-seed/seed-2.0-mini` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.1/0.4 | - |
| `bytedance/ui-tars-1.5-7b` | image+text -> text | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 128k | 0.1/0.2 | pesos abiertos, descargable |
| `google/gemini-2.5-flash-lite` | text+image+file+audio+video -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 0.1/0.4 | - |
| `meta-llama/llama-4-scout` | text+image -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1310k | 0.1/0.3 | pesos abiertos, descargable |
| `meta/muse-ember` | text+image+video+file+audio -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 0.1/0.5 | - |
| `meta/muse-spark-1.2-contributor` | text+image+video+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 0.1/0.2 | - |
| `meta/muse-spark-1.3-contributor` | text+image+video+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 0.1/0.2 | - |
| `mistralai/ministral-3b-2512` | text+image -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 131k | 0.1/0.1 | pesos abiertos, descargable |
| `mistralai/voxtral-small-24b-2507` | text+audio+file -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; lee archivos | 32k | 0.1/0.3 | pesos abiertos, descargable |
| `openai/gpt-4.1-nano` | image+text+file -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1047k | 0.1/0.4 | - |
| `openai/gpt-5.4-nano:batch` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 400k | 0.1/0.625 | batch mitad de precio |
| `openai/gpt-5.6-luna-pro:batch` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 0.1/0.6 | batch mitad de precio |
| `openai/gpt-5.6-luna:batch` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 0.1/0.6 | batch mitad de precio |
| `openai/gpt-6-luna` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 0.1/0.5 | - |
| `openai/gpt-6-luna-pro` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 0.1/0.5 | - |
| `qwen/qwen3-30b-a3b-instruct-2507` | text -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 262k | 0.1/0.3 | pesos abiertos, descargable |
| `rekaai/reka-edge` | image+text+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 16k | 0.1/0.1 | pesos abiertos, descargable |
| `rekaai/reka-flash-3` | text -> text (razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 65k | 0.1/0.2 | pesos abiertos, descargable |
| `~anthropic/claude-haiku-latest` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 0.1/0.5 | alias movil |
| `~openai/gpt-luna-latest` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 0.1/0.5 | alias movil |
| `inclusionai/lingsante-3.1-air-vl` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 131k | 0.12/0.36 | pesos abiertos, descargable, vence 2027-01-10 |
| `qwen/qwen3-14b` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 40k | 0.12/0.24 | pesos abiertos, descargable |
| `qwen/qwen3-30b-a3b` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 40k | 0.12/0.5 | pesos abiertos, descargable |
| `qwen/qwen3-coder-next` | text -> text (herramientas) | programar: generar y corregir codigo | 262k | 0.12/0.8 | pesos abiertos, descargable |
| `qwen/qwen3.6-35b-a3b` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.12/0.9 | pesos abiertos, descargable |
| `google/gemini-3.1-flash-lite:batch` | text+image+video+file+audio -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 0.125/0.75 | batch mitad de precio |
| `meta/muse-glimmer-30b` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 131k | 0.13/0.9 | pesos abiertos, descargable |
| `xiaomi/mimo-v2.6-flash` | text+image+video+audio -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.14/0.28 | pesos abiertos, descargable |
| `cohere/command-r-08-2024` | text -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 128k | 0.15/0.6 | pesos abiertos, descargable |
| `deepseek/deepseek-v4.1-flash-1214` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.15/0.6 | pesos abiertos, descargable |
| `google/gemini-3.5-flash-lite:batch` | text+image+video+file+audio -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 0.15/1.25 | batch mitad de precio |
| `minimax/minimax-m3.1-flash` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.15/0.6 | pesos abiertos, descargable |
| `mistralai/codestral-2508:batch` | text+file -> text (herramientas) | programar: generar y corregir codigo | 256k | 0.15/0.45 | batch mitad de precio, vence 2026-12-31 |
| `mistralai/ministral-8b-2512` | text+image -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.15/0.15 | pesos abiertos, descargable |
| `mistralai/mistral-small-2603` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.15/0.6 | pesos abiertos, descargable |
| `nvidia/nemotron-3.5-super-vl` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.15/0.47 | pesos abiertos, descargable |
| `openai/gpt-4o-mini` | text+image+file -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 128k | 0.15/0.6 | - |
| `openai/gpt-4o-mini-2024-07-18` | text+image+file -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 128k | 0.15/0.6 | - |
| `perceptron/perceptron-mk1` | text+image+video -> text (razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 32k | 0.15/1.5 | - |
| `perceptron/perceptron-mk1.5` | text+image+video+audio -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 36k | 0.15/1.5 | - |
| `qwen/qwen3-coder-30b-a3b-instruct` | text -> text (herramientas) | programar: generar y corregir codigo | 262k | 0.15/0.6 | pesos abiertos, descargable |
| `qwen/qwen3-vl-30b-a3b-instruct` | text+image -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.15/0.6 | pesos abiertos, descargable |
| `qwen/qwen3.8-flash` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1000k | 0.15/0.47 | - |
| `qwen/qwen3.8-flash-next` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.15/0.5 | pesos abiertos, descargable |
| `qwen/qwen3.8-omni-flash` | text+image+audio+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1000k | 0.15/0.47 | - |
| `radixark/daisyrose-27b` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.15/1.875 | pesos abiertos, descargable |
| `thinkingmachines/inkling-2-small` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.15/0.5 | pesos abiertos, descargable |
| `upstage/solar-pro4` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 524k | 0.15/0.6 | - |
| `~deepseek/deepseek-flash-latest` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.15/0.6 | alias movil |
| `qwen/qwen3.8-27b:batch` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.16/2 | batch mitad de precio, pesos abiertos, descargable |
| `openai/gpt-oss-safeguard-20b` | text -> text (herramientas, razonamiento) | guardarrail: detectar contenido riesgoso | 131k | 0.17/0.36 | pesos abiertos, descargable |
| `meta-llama/llama-guard-4-12b` | image+text -> text | guardarrail: detectar contenido riesgoso | 163k | 0.18/0.18 | pesos abiertos, descargable |
| `qwen/qwen3.5-27b:tee` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.18/1.5 | pesos abiertos, descargable |
| `qwen/qwen3.6-flash` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1000k | 0.1875/1.125 | - |
| `moonshotai/kimi-k3` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.192/15.9 | pesos abiertos, descargable |
| `~moonshotai/kimi-latest` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.192/15.9 | alias movil |
| `qwen/qwen3-coder-flash` | text -> text (herramientas) | programar: generar y corregir codigo | 1000k | 0.195/0.975 | - |
| `cognitivecomputations/dolphin-mistral-24b-venice-edition` | text -> text | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 128k | 0.2/0.9 | pesos abiertos, descargable |
| `google/gemma-4-31b-it` | image+text+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.2/0.4 | pesos abiertos, descargable |
| `kt/midm-k-3.0-pro` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 261k | 0.2/0.8 | - |
| `mistralai/ministral-14b-2512` | text+image -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.2/0.2 | pesos abiertos, descargable |
| `openai/gpt-4.1-mini:batch` | image+text+file -> text (herramientas, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1047k | 0.2/0.8 | batch mitad de precio, vence 2027-01-14 |
| `openai/gpt-5.4-nano` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 400k | 0.2/1.25 | - |
| `openai/gpt-5.6-luna` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 0.2/1.2 | - |
| `openai/gpt-5.6-luna-pro` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 0.2/1.2 | - |
| `qwen/qwen3-vl-235b-a22b-instruct` | text+image -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.2/0.88 | pesos abiertos, descargable |
| `ricursiveai/ripple-65b-preview` | text -> text (razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 131k | 0.2/0.6 | pesos abiertos, descargable |
| `stepfun/step-3.7-flash` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 256k | 0.2/1.15 | pesos abiertos, descargable |
| `z-ai/glm-4.5-air` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 131k | 0.2/1.1 | pesos abiertos, descargable |
| `moonshotai/kimi-k3.1-pro` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.21/8.1 | pesos abiertos, descargable |
| `~moonshotai/kimi-pro-latest` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.21/8.1 | alias movil |
| `deepseek/deepseek-v4-flash-vision-exp` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.2156/0.6468 | pesos abiertos, descargable |
| `minimax/minimax-m3:batch` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 524k | 0.224/0.88 | batch mitad de precio, pesos abiertos, descargable |
| `qwen/qwen3.7-plus:batch` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.23/0.92 | batch mitad de precio |
| `meta/muse-glimmer-30b:batch` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 131k | 0.24/0.96 | batch mitad de precio, pesos abiertos, descargable |
| `qwen/qwen3.6-27b:tee` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.249/2.43 | pesos abiertos, descargable |
| `bytedance-seed/seed-2.0-lite` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.25/2 | - |
| `deepseek/deepseek-chat-v3-0324` | text -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 163k | 0.25/1 | pesos abiertos, descargable |
| `deepseek/deepseek-chat-v3.1` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 163k | 0.25/0.95 | pesos abiertos, descargable |
| `google/gemini-3-flash-preview:batch` | text+image+file+audio+video -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 0.25/1.5 | batch mitad de precio |
| `google/gemini-3.1-flash-lite` | text+image+video+file+audio -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 0.25/1.5 | - |
| `google/gemini-3.1-flash-lite-preview` | text+image+video+file+audio -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 0.25/1.5 | vence 2026-12-28 |
| `mistralai/mistral-large-2512:batch` | text+image+file -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 262k | 0.25/0.75 | batch mitad de precio, pesos abiertos, descargable |
| `openai/gpt-5-mini` | text+image+file -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 400k | 0.25/2 | - |
| `openai/gpt-5.1-codex-mini` | image+text -> text (herramientas, razonamiento) | programar: generar y corregir codigo | 400k | 0.25/2 | - |
| `qwen/qwen3-vl-8b-instruct` | image+text -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.25/0.75 | pesos abiertos, descargable |
| `deepseek/deepseek-chat` | text -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 163k | 0.2574/1.029 | pesos abiertos, descargable |
| `qwen/qwen-plus` | text -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 1000k | 0.26/0.78 | - |
| `qwen/qwen3.5-122b-a10b` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.26/2.08 | pesos abiertos, descargable |
| `qwen/qwen3.5-27b` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.26/2.6 | pesos abiertos, descargable |
| `qwen/qwen3.5-plus-02-15` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1000k | 0.26/1.56 | - |
| `deepseek/deepseek-v3.1-terminus` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 163k | 0.27/1 | pesos abiertos, descargable |
| `deepseek/deepseek-v3.2-exp` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 163k | 0.27/0.41 | pesos abiertos, descargable |
| `baidu/ernie-5.5-flash-preview` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 1024k | 0.28/1.13 | pesos abiertos, descargable |
| `deepseek/deepseek-v3.2` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 163k | 0.28/0.42 | pesos abiertos, descargable |
| `z-ai/glm-5.3:batch` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 1048k | 0.28/1.249 | batch mitad de precio, pesos abiertos, descargable |
| `cohere/command-a-plus` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 192k | 0.3/1.5 | pesos abiertos, descargable |
| `deepseek/deepseek-v4.1-flash-1017:tee` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.3/1.2 | pesos abiertos, descargable |
| `google/gemini-3.5-flash-lite` | text+image+video+file+audio -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 0.3/2.5 | - |
| `inclusionai/ling-3.2-flash` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.3/0.9 | pesos abiertos, descargable |
| `minimax/minimax-m2.5` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 65k | 0.3/1.2 | pesos abiertos, descargable |
| `minimax/minimax-m3` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.3/1.2 | pesos abiertos, descargable |
| `mistralai/codestral-2508` | text+file -> text (herramientas) | programar: generar y corregir codigo | 256k | 0.3/0.9 | vence 2026-12-31 |
| `motif-technologies/motif-3` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 262k | 0.3/1.2 | pesos abiertos, descargable |
| `qwen/qwen3-coder` | text -> text (herramientas) | programar: generar y corregir codigo | 262k | 0.3/1 | pesos abiertos, descargable |
| `qwen/qwen3.5-plus-20260420` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1000k | 0.3/1.8 | - |
| `reflection/beam-1.0-501b-a23b` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 1048k | 0.3/1 | pesos abiertos, descargable |
| `thedrummer/cydonia-24b-v4.1` | text -> text | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 131k | 0.3/0.5 | pesos abiertos, descargable |
| `z-ai/glm-4.6v` | image+text+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 131k | 0.3/0.9 | pesos abiertos, descargable |
| `~deepseek/deepseek-flash-latest:tee` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.3/1.2 | alias movil |
| `qwen/qwen3.6-27b` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.32/3.2 | pesos abiertos, descargable |
| `qwen/qwen3.7-plus` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1000k | 0.32/1.28 | - |
| `qwen/qwen3.6-plus` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1000k | 0.325/1.95 | - |
| `amazon/nova-2-lite-v1` | text+image+video+file -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 0.33/2.75 | - |
| `meta-llama/llama-4-maverick` | text+image -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 524k | 0.35/1 | pesos abiertos, descargable |
| `mistralai/mistral-small-3.1-24b-instruct` | text+image -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 128k | 0.351/0.555 | pesos abiertos, descargable |
| `qwen/qwen-2.5-72b-instruct` | text -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 32k | 0.36/0.4 | pesos abiertos, descargable |
| `thinkingmachines/inkling-small:batch` | text+image+audio -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 524k | 0.36/0.96 | batch mitad de precio, pesos abiertos, descargable |
| `z-ai/glm-5.3-flashx` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.37/1.25 | - |
| `z-ai/glm-5.3-flashx-legal` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.37/1.25 | - |
| `moonshotai/kimi-k3.1-pro:batch` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.372/5.583 | batch mitad de precio, pesos abiertos, descargable |
| `google/gemini-3.6-flash:batch` | text+image+video+file+audio -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 0.375/1.875 | batch mitad de precio, vence 2027-01-28 |
| `google/gemini-3.7-flash:batch` | text+image+video+file+audio -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 0.375/1.875 | batch mitad de precio, vence 2027-01-28 |
| `google/gemini-3.8-flash:batch` | text+image+video+file+audio -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 0.375/1.875 | batch mitad de precio |
| `openai/gpt-5.4-mini:batch` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 400k | 0.375/2.25 | batch mitad de precio |
| `morph/morph-v3-fast:batch` | text -> text | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 81k | 0.4/0.6 | batch mitad de precio |
| `openai/gpt-4.1-mini` | image+text+file -> text (herramientas, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1047k | 0.4/1.6 | vence 2027-01-14 |
| `thedrummer/unslopnemo-12b` | text -> text | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 1024k | 0.4/0.4 | pesos abiertos, descargable |
| `z-ai/glm-4.7` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 202k | 0.4/1.75 | pesos abiertos, descargable |
| `tencent/hy4` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.417/1.25 | pesos abiertos, descargable |
| `xiaomi/mimo-v2.6-pro` | text+image+video+audio -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.435/0.87 | pesos abiertos, descargable |
| `morph/morph-v3-large:batch` | text -> text | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 262k | 0.45/0.95 | batch mitad de precio |
| `thinkingmachines/inkling-small` | text+image+audio -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 524k | 0.45/1.2 | pesos abiertos, descargable |
| `anthropic/claude-haiku-4.5:batch` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 200k | 0.5/2.5 | batch mitad de precio |
| `bytedance-seed/seed-2-1-turbo` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.5/2.5 | - |
| `deepseek/deepseek-r1-0528` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 163k | 0.5/2.15 | pesos abiertos, descargable |
| `google/gemini-3-flash-preview` | text+image+file+audio+video -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 0.5/3 | - |
| `inclusionai/ling-3.2-air` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.5/1 | pesos abiertos, descargable |
| `mistralai/mistral-large-2512` | text+image+file -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 262k | 0.5/1.5 | pesos abiertos, descargable |
| `moonshotai/kimi-k2.5` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.5/2.5 | pesos abiertos, descargable |
| `nvidia/nemotron-3-ultra-550b-a55b` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 262k | 0.5/2.2 | pesos abiertos, descargable |
| `openai/gpt-6.1-terra-pro:batch` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 0.5/2.5 | batch mitad de precio |
| `openai/gpt-6.1-terra:batch` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 0.5/2.5 | batch mitad de precio |
| `xiaomi/mimo-v2.6-flash-mopd` | text+image+video+audio -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.5/1 | pesos abiertos, descargable |
| `z-ai/glm-4.6` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 202k | 0.5/2 | pesos abiertos, descargable |
| `thedrummer/skyfall-36b-v2` | text -> text | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 32k | 0.55/0.8 | pesos abiertos, descargable |
| `meta-llama/llama-3.3-70b-instruct` | text -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 131k | 0.59/0.79 | pesos abiertos, descargable |
| `elorian/glimpse` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.6/3 | - |
| `minimax/minimax-m2.7` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 196k | 0.6/1.8 | pesos abiertos, descargable |
| `qwen/qwen3.5-397b-a17b` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.6/3.6 | pesos abiertos, descargable |
| `writer/palmyra-x5` | text -> text | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 1040k | 0.6/6 | - |
| `z-ai/glm-4.5` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 131k | 0.6/2.2 | pesos abiertos, descargable, vence 2026-12-31 |
| `z-ai/glm-4.5v` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 65k | 0.6/1.8 | pesos abiertos, descargable, vence 2026-12-31 |
| `z-ai/glm-5.2` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 1048k | 0.62/2.42 | pesos abiertos, descargable |
| `openai/gpt-5.1:batch` | image+text+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 400k | 0.625/5 | batch mitad de precio |
| `moonshotai/kimi-k2.7-code` | text+image -> text (herramientas, razonamiento) | programar: generar y corregir codigo | 262k | 0.63/3.5 | pesos abiertos, descargable |
| `amazon/ergo-1.0:tee` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 1048k | 0.6375/1.988 | pesos abiertos, descargable |
| `google/gemma-2-27b-it` | text -> text | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 8k | 0.65/0.65 | pesos abiertos, descargable |
| `moonshotai/kimi-k2.6` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 0.65/3.41 | pesos abiertos, descargable |
| `deepseek/deepseek-v4-pro-0813` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 1048k | 0.66/1.98 | pesos abiertos, descargable |
| `qwen/qwen-2.5-coder-32b-instruct` | text -> text | programar: generar y corregir codigo | 32k | 0.66/1 | pesos abiertos, descargable |
| `~deepseek/deepseek-pro-latest` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 1048k | 0.66/1.98 | alias movil |
| `aion-labs/aion-3.0-mini` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 131k | 0.7/1.4 | - |
| `aion-labs/aion-3.5-mini` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 262k | 0.7/1.4 | - |
| `mistralai/mistral-large-4-0` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 0.7/2.1 | pesos abiertos, descargable |
| `meta-llama/llama-3.1-70b-instruct` | text -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 131k | 0.72/0.72 | pesos abiertos, descargable |
| `google/gemini-3.5-flash:batch` | text+image+video+file+audio -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 0.75/4.5 | batch mitad de precio |
| `google/gemini-3.6-flash` | text+image+video+file+audio -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 0.75/3.75 | vence 2027-01-28 |
| `google/gemini-3.7-flash` | text+image+video+file+audio -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 0.75/3.75 | vence 2027-01-28 |
| `google/gemini-4-hydrogen:batch` | audio+file+image+text+video -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 0.75/3.75 | batch mitad de precio |
| `mistralai/mistral-medium-3-5:batch` | text+image+file -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 262k | 0.75/3.75 | batch mitad de precio, pesos abiertos, descargable |
| `openai/gpt-5.4-mini` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 400k | 0.75/4.5 | - |
| `~openai/gpt-mini-latest` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 400k | 0.75/4.5 | alias movil |
| `aion-labs/aion-2.0` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 131k | 0.8/1.6 | - |
| `aion-labs/aion-rp-llama-3.1-8b` | text -> text | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 32k | 0.8/1.6 | pesos abiertos, descargable |
| `amazon/nova-pro-v1` | text+image -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 300k | 0.8/3.2 | - |
| `minimax/minimax-m4` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1000k | 0.8/3.1 | - |
| `morph/morph-v3-fast` | text -> text | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 262k | 0.8/1.2 | - |
| `qwen/qwen2.5-vl-72b-instruct` | text+image -> text | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 128k | 0.8/1 | pesos abiertos, descargable |
| `google/gemini-3.8-flash` | text+image+video+file+audio -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 0.825/4.125 | - |
| `relace/relace-apply-3` | text -> text | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 256k | 0.85/1.25 | - |
| `openai/gpt-5.2:batch` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 400k | 0.875/7 | batch mitad de precio |
| `deepseek/deepseek-v4-pro` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 1048k | 0.8882/1.508 | pesos abiertos, descargable |
| `morph/morph-v3-large` | text -> text | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 262k | 0.9/1.9 | - |
| `z-ai/glm-5.1:tee` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 202k | 0.94/2.95 | pesos abiertos, descargable |
| `amazon/ergo-1.0` | text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 1048k | 1/3 | pesos abiertos, descargable |
| `anthropic/claude-haiku-4.5` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 200k | 1/5 | - |
| `anthropic/claude-sonnet-5.5:batch` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 1/5 | batch mitad de precio |
| `anthropic/claude-sonnet-5:batch` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 1/5 | batch mitad de precio |
| `google/gemini-3.1-pro-preview:batch` | audio+file+image+text+video -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 1/6 | batch mitad de precio |
| `nousresearch/hermes-4-405b` | text -> text (razonamiento) | buscar en la web con citas | 131k | 1/3 | pesos abiertos, descargable |
| `openai/gpt-4.1:batch` | image+text+file -> text (herramientas, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1047k | 1/4 | batch mitad de precio |
| `openai/gpt-5.6-terra-pro:batch` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 1/6 | batch mitad de precio |
| `openai/gpt-5.6-terra:batch` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 1/6 | batch mitad de precio |
| `openai/gpt-6-sol-pro:batch` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 1/5 | batch mitad de precio |
| `openai/gpt-6-sol:batch` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 1/5 | batch mitad de precio |
| `openai/gpt-6.1-sol-pro:batch` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 1/5 | batch mitad de precio |
| `openai/gpt-6.1-sol:batch` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 1/5 | batch mitad de precio |
| `openai/gpt-6.1-terra` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 1/5 | - |
| `openai/gpt-6.1-terra-pro` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 1/5 | - |
| `openai/gpt-6.2-sol-pro:batch` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 1/5 | batch mitad de precio |
| `openai/gpt-6.2-sol:batch` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 1/5 | batch mitad de precio |
| `perplexity/sonar` | text+image -> text (busqueda web) | investigar en la web con citas | 127k | 1/1 | - |
| `relace/relace-search` | text -> text (herramientas) | buscar en la web con citas | 256k | 1/3 | - |
| `stepfun/step-5` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 1/2.7 | pesos abiertos, descargable |
| `tngtech/deepseek-r1t2-chimera` | text -> text (razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 131k | 1/2.625 | pesos abiertos, descargable |
| `x-ai/grok-4.3:batch` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 1/2 | batch mitad de precio |
| `z-ai/glm-5` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 204k | 1/3.2 | pesos abiertos, descargable |
| `~openai/gpt-terra-latest` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 1/5 | alias movil |
| `baidu/ernie-light-dt-1.0-intl` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 1024k | 1.13/3.94 | - |
| `qwen/qwen3.8-max-0902:batch` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 262k | 1.15/3.45 | batch mitad de precio |
| `thinkingmachines/inkling` | text+image+audio -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 1.2/5 | pesos abiertos, descargable |
| `z-ai/glm-5-turbo` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 202k | 1.2/4 | - |
| `z-ai/glm-5v-turbo` | image+text+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 202k | 1.2/4 | - |
| `google/gemini-2.5-pro-preview` | file+image+text+audio -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 1.25/10 | vence 2026-12-28 |
| `meta/muse-spark-1.1` | text+image+video+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 1.25/4.25 | - |
| `meta/muse-spark-1.2` | text+image+video+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 1.25/4.25 | - |
| `meta/muse-spark-1.3` | text+image+video+file -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 1.25/4.25 | - |
| `meta/muse-spark-open` | text+image+video+file+audio -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 1.25/4.25 | pesos abiertos, descargable |
| `openai/gpt-4o:batch` | text+image+file -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 128k | 1.25/5 | batch mitad de precio |
| `openai/gpt-5` | text+image+file -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 400k | 1.25/10 | vence 2027-02-09 |
| `openai/gpt-5.1` | image+text+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 400k | 1.25/10 | - |
| `openai/gpt-5.1-codex` | text+image -> text (herramientas, razonamiento) | programar: generar y corregir codigo | 400k | 1.25/10 | - |
| `openai/gpt-5.1-codex-max` | text+image -> text (herramientas, razonamiento) | programar: generar y corregir codigo | 400k | 1.25/10 | - |
| `openai/gpt-5.4:batch` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 1.25/7.5 | batch mitad de precio |
| `x-ai/grok-4.20` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 2000k | 1.25/2.5 | - |
| `x-ai/grok-4.20-multi-agent` | text+image+file -> text (razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 2000k | 1.25/2.5 | - |
| `x-ai/grok-4.3` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 1.25/2.5 | - |
| `z-ai/glm-5.1` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 204k | 1.4/4.4 | pesos abiertos, descargable |
| `z-ai/glm-5.4` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 1.4/4.4 | pesos abiertos, descargable |
| `~z-ai/glm-latest` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 1.4/4.4 | alias movil |
| `qwen/qwen4-max` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1000k | 1.425/4.275 | - |
| `qwen/qwen3.7-max` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 1000k | 1.475/4.425 | - |
| `anthropic/claude-sonnet-4.6:batch` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 1.5/7.5 | batch mitad de precio |
| `google/gemini-3.5-flash` | text+image+video+file+audio -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 1.5/9 | - |
| `google/gemini-4-hydrogen` | audio+file+image+text+video -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 1.5/7.5 | - |
| `google/gemini-4-neon:batch` | audio+file+image+text+video -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 1.5/7.5 | batch mitad de precio |
| `mistralai/mistral-medium-3-5` | text+image+file -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 262k | 1.5/7.5 | pesos abiertos, descargable |
| `~google/gemini-flash-latest` | audio+file+image+text+video -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 1.5/7.5 | alias movil |
| `~google/gemini-hydrogen-latest` | audio+file+image+text+video -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 1.5/7.5 | alias movil |
| `x-ai/grok-4.6:batch` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 500k | 1.6/4.8 | batch mitad de precio |
| `x-ai/grok-4.7:batch` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 500k | 1.6/4.8 | batch mitad de precio |
| `z-ai/glm-5.3-prime` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 1000k | 1.68/5.28 | - |
| `openai/gpt-5.2` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 400k | 1.75/14 | - |
| `openai/gpt-5.2-chat` | file+image+text -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 128k | 1.75/14 | - |
| `openai/gpt-5.2-codex` | text+image -> text (herramientas, razonamiento) | programar: generar y corregir codigo | 400k | 1.75/14 | - |
| `openai/gpt-5.3-codex` | text+image+file -> text (herramientas, razonamiento, busqueda web) | programar: generar y corregir codigo | 400k | 1.75/14 | - |
| `sakana/sakana-namazu` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 262k | 1.9/6 | - |
| `anthropic/claude-opus-5.5:batch` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 2/10 | batch mitad de precio |
| `anthropic/claude-sonnet-5` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 2/10 | - |
| `anthropic/claude-sonnet-5.5` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 2/10 | - |
| `google/gemini-3.1-pro-preview` | audio+file+image+text+video -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 2/12 | - |
| `google/gemini-3.1-pro-preview-customtools` | text+audio+image+video+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 2/12 | - |
| `google/gemini-4-argon:batch` | audio+file+image+text+video -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 2/10 | batch mitad de precio |
| `google/gemini-4-carbon:batch` | audio+file+image+text+video -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 2/10 | batch mitad de precio |
| `mistralai/pixtral-large-2502` | text+image -> text | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 128k | 2/6 | - |
| `openai/gpt-4.1` | image+text+file -> text (herramientas, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1047k | 2/8 | - |
| `openai/gpt-5.6-terra` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 2/12 | - |
| `openai/gpt-5.6-terra-pro` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 2/12 | - |
| `openai/gpt-6-sol` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 2/10 | - |
| `openai/gpt-6-sol-pro` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 2/10 | - |
| `openai/gpt-6.1-sol` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 2/10 | - |
| `openai/gpt-6.1-sol-pro` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 2/10 | - |
| `openai/gpt-6.2-sol` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 2/10 | - |
| `openai/gpt-6.2-sol-pro` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 2/10 | - |
| `perplexity/sonar-deep-research` | text -> text (razonamiento, busqueda web) | investigar en la web con citas | 128k | 2/8 | - |
| `perplexity/sonar-reasoning-pro` | text+image -> text (razonamiento, busqueda web) | investigar en la web con citas | 128k | 2/8 | - |
| `qwen/qwen3.8-2.4t-a95b` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 1000k | 2/6 | pesos abiertos, descargable |
| `qwen/qwen3.8-max-0902` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1000k | 2/6 | - |
| `sakana/fugu-max` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 2/6 | - |
| `x-ai/grok-4.5` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 500k | 2/6 | - |
| `x-ai/grok-4.6` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 500k | 2/6 | - |
| `x-ai/grok-4.7` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 500k | 2/6 | - |
| `~anthropic/claude-sonnet-latest` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 2/10 | alias movil |
| `~openai/gpt-sol-latest` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 2/10 | alias movil |
| `~x-ai/grok-latest` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 500k | 2/6 | alias movil |
| `moonshotai/kimi-k3:batch` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 2.28/11.4 | batch mitad de precio, pesos abiertos, descargable |
| `anthropic/claude-opus-4.5:batch` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 200k | 2.5/12.5 | batch mitad de precio |
| `anthropic/claude-opus-4.6:batch` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 2.5/12.5 | batch mitad de precio |
| `anthropic/claude-opus-4.7:batch` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 2.5/12.5 | batch mitad de precio |
| `anthropic/claude-opus-4.8:batch` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 2.5/12.5 | batch mitad de precio |
| `anthropic/claude-opus-5:batch` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 2.5/12.5 | batch mitad de precio |
| `cohere/command-a` | text -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 256k | 2.5/10 | pesos abiertos, descargable |
| `cohere/command-r-plus-08-2024` | text -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 128k | 2.5/10 | pesos abiertos, descargable |
| `openai/gpt-4o` | text+image+file -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 128k | 2.5/10 | - |
| `openai/gpt-4o-2024-08-06` | text+image+file -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 128k | 2.5/10 | - |
| `openai/gpt-4o-2024-11-20` | text+image+file -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 128k | 2.5/10 | - |
| `openai/gpt-5.4` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 2.5/15 | - |
| `openai/gpt-5.5:batch` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 2.5/15 | batch mitad de precio |
| `openai/gpt-5.6-sol-pro:batch` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 2.5/15 | batch mitad de precio |
| `openai/gpt-5.6-sol:batch` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 2.5/15 | batch mitad de precio |
| `aion-labs/aion-3.0` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 131k | 3/6 | - |
| `aion-labs/aion-3.5` | text -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal | 262k | 3/6 | - |
| `anthropic/claude-sonnet-4.5` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 3/15 | - |
| `anthropic/claude-sonnet-4.6` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 3/15 | - |
| `fireworks/ember-1` | text+image -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 3/15 | - |
| `google/gemini-4-neon` | audio+file+image+text+video -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 3/15 | - |
| `perplexity/sonar-pro` | text+image -> text (busqueda web) | investigar en la web con citas | 200k | 3/15 | - |
| `perplexity/sonar-pro-search` | text+image -> text (razonamiento, busqueda web) | investigar en la web con citas | 200k | 3/15 | - |
| `~google/gemini-neon-latest` | audio+file+image+text+video -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 3/15 | alias movil |
| `anthropic/claude-fable-5.2:batch` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 4/20 | batch mitad de precio |
| `anthropic/claude-opus-5.5` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 4/20 | - |
| `google/gemini-4-argon` | audio+file+image+text+video -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 4/20 | - |
| `google/gemini-4-carbon` | audio+file+image+text+video -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 4/20 | - |
| `juice/juice-1` | text+image -> text | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 32k | 4/22 | - |
| `meta/muse-wonder` | text+image+video+file+audio -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 4/20 | - |
| `openai/gpt-6.2-astra-pro:batch` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 4/20 | batch mitad de precio |
| `openai/gpt-6.2-astra:batch` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 4/20 | batch mitad de precio |
| `openai/gpt-6.3-astra:batch` | file+image+text+audio -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 4/20 | batch mitad de precio |
| `qwen/qwen3.8-max-prime` | text+image+video -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1000k | 4/12 | - |
| `~anthropic/claude-opus-latest` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 4/20 | alias movil |
| `~google/gemini-carbon-latest` | audio+file+image+text+video -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 4/20 | alias movil |
| `~google/gemini-pro-latest` | audio+file+image+text+video -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1048k | 4/20 | alias movil |
| `xiaomi/mimo-v2.6-pro-ultraspeed` | text+image+video+audio -> text (herramientas, razonamiento) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1048k | 4.35/8.7 | - |
| `anthropic/claude-fable-5.1:batch` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 5/25 | batch mitad de precio |
| `anthropic/claude-fable-5:batch` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 5/25 | batch mitad de precio |
| `anthropic/claude-opus-4.5` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 200k | 5/25 | - |
| `anthropic/claude-opus-4.6` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 5/25 | - |
| `anthropic/claude-opus-4.7` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 5/25 | - |
| `anthropic/claude-opus-4.8` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 5/25 | - |
| `anthropic/claude-opus-5` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 5/25 | - |
| `openai/gpt-4o-2024-05-13` | text+image+file -> text (herramientas) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 128k | 5/15 | vence 2027-01-13 |
| `openai/gpt-5.5` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 5/30 | - |
| `openai/gpt-5.6-sol` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 5/30 | - |
| `openai/gpt-5.6-sol-pro` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 5/30 | - |
| `openai/gpt-6-astra-pro:batch` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 5/25 | batch mitad de precio |
| `openai/gpt-6-astra:batch` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 5/25 | batch mitad de precio |
| `openai/gpt-chat-latest` | text+image+file -> text (herramientas, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 400k | 5/30 | - |
| `sakana/fugu-ultra` | text+image -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 1000k | 5/30 | - |
| `sakana/fugu-ultra-v2` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 5/30 | - |
| `anthropic/claude-opus-4.1:batch` | image+text+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 200k | 7.5/37.5 | batch mitad de precio, vence 2026-12-28 |
| `anthropic/claude-fable-5.2` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 8/40 | - |
| `anthropic/claude-mythos-5.2` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 8/40 | - |
| `openai/gpt-6.2-astra` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 8/40 | - |
| `openai/gpt-6.2-astra-pro` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 8/40 | - |
| `openai/gpt-6.3-astra` | file+image+text+audio -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 8/40 | - |
| `~anthropic/claude-fable-latest` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 8/40 | alias movil |
| `~openai/gpt-astra-latest` | file+image+text+audio -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 8/40 | alias movil |
| `anthropic/claude-fable-5` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 10/50 | - |
| `anthropic/claude-fable-5.1` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 10/50 | - |
| `anthropic/claude-mythos-5` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 10/50 | - |
| `anthropic/claude-mythos-5.1` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1000k | 10/50 | - |
| `openai/gpt-6-astra` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 10/50 | - |
| `openai/gpt-6-astra-pro` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 10/50 | - |
| `openai/gpt-5.2-pro:batch` | image+text+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 400k | 10.5/84 | batch mitad de precio |
| `openai/gpt-5.6-cyber` | text+image -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas) | 400k | 12.5/75 | - |
| `anthropic/claude-opus-4.1` | image+text+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 200k | 15/75 | vence 2027-01-08 |
| `openai/gpt-5.4-pro:batch` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 15/90 | batch mitad de precio |
| `openai/gpt-5.5-pro:batch` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 15/90 | batch mitad de precio |
| `openai/gpt-5.2-pro` | image+text+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 400k | 21/168 | - |
| `openai/gpt-5.4-pro` | text+image+file -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 30/180 | - |
| `openai/gpt-5.5-pro` | file+image+text -> text (herramientas, razonamiento, busqueda web) | chat, redaccion, codigo, analisis: el trabajo general del modelo principal; ve imagenes (fotos, capturas, hojas enfermas); lee archivos | 1050k | 30/180 | - |


# Cosecha Graphiti para Chase

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Fuente revisada el 2026-12-17: https://github.com/getzep/graphiti
— licencia **Apache-2.0**, framework Python de grafos de contexto
temporales para agentes. Se cosechan ideas, no código: Chase es
Go, MIT, local y sin servidor de grafos obligatorio.

## Qué ya tenía Chase

Grafo de notas enlazadas (`internal/graph`), memoria por
fragmentos BM25 + semántica híbrida, procedencia por archivo y
vecindad determinista a 0 tokens. Eso ya cubre la recuperación
híbrida palabra + grafo que Graphiti propone.

## Qué entró de esta cosecha

Hechos temporales en Go (`internal/graph/temporal.go`):

- Cada hecho es tripleta sujeto → relación → objeto con ventana
  de vigencia (`desde` / `hasta`): qué es verdad ahora y qué
  era verdad antes.
- Lo superado se **invalida, no se borra**: un hecho nuevo del
  mismo sujeto+relación cierra la ventana del anterior y la
  historia sigue consultable.
- Procedencia por episodio: archivo fuente, línea y huella de
  la línea original; tiempo del mundo y tiempo de registro
  separados (bi-temporal).
- Deduplicación de entidades por plegado de acentos/mayúsculas,
  determinista y local, sin modelo.

Se declara en cualquier nota del cerebro, una línea por hecho:

```text
hecho: Finca La Esperanza | estado | renovada | desde 2026-01-15
hecho: Finca La Esperanza | estado | en producción | desde 2026-06-01
```

Y se consulta en lenguaje natural, a 0 tokens: «hechos de
<tema>», «historia de <tema>» y «qué era verdad el 2026-02-01
sobre <tema>».

## Qué no entró y por qué

- Neo4j/FalkorDB/Neptune y Python: Chase no depende de servidor
  de grafos ni de otro lenguaje para su memoria; el cerebro
  Markdown sigue siendo la fuente de verdad portable.
- Extracción automática de entidades con LLM en cada mensaje:
  quemaría tokens y puede inventar hechos; en Chase los hechos
  temporales se declaran o se confirman, nunca se alucinan.
- Ontologías prescritas complejas y comunidades tipo GraphRAG:
  filita, solo si un caso real de campo lo pide.

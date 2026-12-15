# Agente liviano en Go — memoria cerebro, presupuesto de tokens

[Español](README.md) · [English](README.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Un agente personal que **no quema tokens**: lo frecuente se responde
con scripts deterministas (0 tokens), la memoria vive en archivos
Markdown estilo cerebro y solo entran al prompt los fragmentos que
caben en un presupuesto cerrado. Go, solo biblioteca estándar, un
binario único.

## Por qué quema tokens un agente pesado

1. Mete el historial completo en cada turno.
2. Carga todas las skills y herramientas siempre, se usen o no.
3. Llama al modelo hasta para decir la hora.
4. No tiene presupuesto: si el contexto crece, la factura crece.

## Cómo lo evita este diseño

| Pieza | Qué hace | Ahorro |
|---|---|---|
| Router determinista | Hora, fecha, presupuesto, búsqueda en memoria sin modelo | 100 % en lo frecuente |
| Memoria cerebro | `MEMORY.md` índice <10 KB + temas + diarios + handoff + carta | Nada se carga entero |
| Búsqueda BM25 | Solo fragmentos relevantes, tope en bytes | Contexto mínimo |
| Empacador | Prompt = línea de sistema + fragmentos que caben + pregunta | Presupuesto duro |
| Presupuesto | Tope por turno y por día, ledger JSONL, falla cerrado | Nunca gasto sorpresa |
| Modelo por niveles | Barato para el diario, fuerte solo si se pide | Costo por tarea |
| Skills bajo demanda | Índice de una línea; el cuerpo carga solo si el tema coincide | Sin catálogo gigante |

## Uso

```bash
go build -o agente ./cmd/agente
./agente "¿qué hora es?"                 # determinista, 0 tokens
./agente "busca: presupuesto tokens"     # memoria, 0 tokens
./agente -dry "¿cómo ahorro tokens?"     # muestra prompt y estimación
AGENTE_API_KEY=... AGENTE_MODEL_CHEAP=... ./agente "pregunta abierta"
```

La clave va por variable de entorno, nunca en archivos ni en el chat.
Sin clave, el agente trabaja en modo determinista + memoria.

## Estructura

```
cmd/agente/        CLI
internal/router/   intenciones deterministas (0 tokens)
internal/memory/   cerebro Markdown + BM25
internal/packer/   prompt mínimo bajo presupuesto, skills bajo demanda
internal/budget/   topes y ledger de tokens
internal/model/    cliente OpenAI-compatible, niveles barato/fuerte
examples/cerebro/  memoria de ejemplo (ficticia)
docs/              diseño completo ES/EN
```

## Estado

Prototipo v0.1.0 probado con `go vet`, `go test ./...` y corrida
`-dry` en CI. Pendiente: canales (WhatsApp/Telegram), herramientas
con lista blanca y aprobación, compactación de sesión.

# Chase 0.25.0 — Fase 2: confiabilidad y control

[Español](version-0.25.0.md) · [English](version-0.25.0.en.md)

Inbox/outbox durable con WAL y fsync sin dependencia nueva (Telegram encola antes de confirmar offset; reinicio sin pérdida ni duplicado), filita con prioridades en lenguaje natural y poda cada 50 misiones, pasos de plan tipados DAG con reanudación exacta y escalación de modelos por dificultad con presupuesto duro. Compuerta: go vet limpio y go test -race ./... en verde en 75 paquetes.

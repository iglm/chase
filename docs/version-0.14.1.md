# Chase 0.14.1 — cableado en vivo con Gemini por GemBridge

[Español](version-0.14.1.md) · [English](version-0.14.1.en.md)

- Gemini reclama y entrega encargos por GemBridge con
  `workflow_chase_encargos` (companion Go 0.11.0, 50 herramientas):
  list → claim con lease atómico → heartbeat → deliver con evidencia.
- Chase verifica solo al listar encargos, 0 tokens, sin mensajero.
- Sin GemBridge, Chase sigue 100 % local.

# Chase 0.14.1 — live wire with Gemini through GemBridge

[Español](version-0.14.1.md) · [English](version-0.14.1.en.md)

- Gemini claims and delivers assignments through GemBridge with
  `workflow_chase_encargos` (Go companion 0.11.0, 50 tools):
  list → claim with atomic lease → heartbeat → deliver with evidence.
- Chase verifies on its own when listing assignments, 0 tokens,
  no messenger.
- Without GemBridge, Chase stays 100% local.

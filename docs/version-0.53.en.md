# Chase 0.53 — safe GemBridge pairing

Author: Lucas Mateo Tabares Franco · MIT License

Pattern harvested from the SecondPhone audit (MIT, 68/100) and implemented on Lucas order on 2026-12-22, without installing SecondPhone on the primary phone.

- `chase pair connect <your-GemBridge-url>`: OAuth2 dynamic registration, PKCE S256, owner approval in their own GemBridge, read-only `/mcp/ro` resource by default. Nobody copies or pastes tokens.
- Local `0600` state, expiring access and rotating refresh serialized across processes.
- `chase pair status|pause|resume|revoke`: local pause cuts the bridge without network, revoke deletes the stored connection.
- Protected categories denied: banking, payments, health, government, primary mail/messaging, authenticators, passwords; sensitive actions require approval.
- `0600` JSONL audit with hash and decision, no tokens, screen, clipboard or free text.

Honest limit: first connection against a real GemBridge is the missing test; tests use a strict fake GemBridge.

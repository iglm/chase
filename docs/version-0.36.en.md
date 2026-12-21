# Chase 0.36 — Price Excel at the root and local-model HTTP 400

Live failure 2026-12-20: the V-Strom 250 parts price Excel order returned the task, and the local Qwen2.5 1.5B failed HTTP 400 with the fallback answering.

Price Excel: closed order executed by Go before the model, typo corrected, family reformulations, real page reading, prices with source/link/evidence, .xlsx attached via Telegram and WhatsApp (real document; WhatsApp used to drop it), Prices/Gaps/Notes sheets. It never returns the task.

Local HTTP 400: engine started at `-c 2048` while the RAM-declared window reached 8192. They now match (2048-8192), llama.cpp overflow is recognized, no native tools to the local engine, tiny profile wins over strong turns, escalation pages to the real window. `/status` names the last primary failure.

Installers and ISO await Lucas's word; server deployed on 0.36.

Tool discovery (second front published as 0.36, merged in 0.37): "ayuda sha256" and "busca herramienta fertilizante" degraded without a model and live search hijacked the second. Discovery is now closed syntax at 0 tokens before live search, and without a model local tools claim their clear intent.

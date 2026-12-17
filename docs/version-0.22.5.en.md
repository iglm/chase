# Chase 0.22.5 — "descárgalo" really downloads the local model

[Español](version-0.22.5.md)

Author: Lucas Mateo Tabares Franco · MIT License

- **Root cause (live failure 2026-12-16):** Chase recommended
  Qwen2.5 1.5B and said "dime descárgalo", but the pending
  offer lived only in agent memory: a service restart, another
  chat/clone or another surface lost it and "descárgalo" fell
  into conversation downloading nothing. With no ack or
  progress, a ~1 GB download also looked like silence.
- **Fix (M-328):** the offer persists to a file and survives
  restarts and clones; bare "descárgalo", even with no prior
  recommendation in the thread, recommends by RAM and
  downloads model + own engine, tests it, switches live and
  persists. Immediate ack on Telegram/filita, progress via
  "cómo va la descarga", and on failure a clear cause with
  retry by saying "descárgalo" again (partial downloads are
  reused). Regression with the exact phrase after a simulated
  restart.
- **No premium:** the free version stays complete and functional.

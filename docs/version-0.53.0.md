# Chase 0.53.0 — Filita paralela

[Español](version-0.53.0.md) · [English](version-0.53.0.en.md)

Lucas: la filita era para orden y desplegar muchos subagentes, no secuestrar. Ahora cada petición arranca en su propio subagente en paralelo (8 por chat, CHASE_FILITA_PARALLEL), la fila solo ordena el arranque por prioridad/llegada cuando los cupos están llenos, cada misión con plazo duro y mensaje final siempre, anti-duplicado y clon propio. Una misión atascada nunca bloquea a las demás. Incluye experto en plataformas (0.51.0) y prueba real de modelos (0.52.0).

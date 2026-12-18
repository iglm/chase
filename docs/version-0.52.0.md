# Chase 0.52.0 — Termina tareas

[Español](version-0.52.0.md) · [English](version-0.52.0.en.md)

Bug Lucas: «prueba cada modelo» devolvía la lista y la misión quedaba eterna en la filita puesto 1. Raíz reparada: probar modelos ejecuta una llamada real mínima por modelo de chat con plazo por modelo y total, compatible solo si responde el token exacto, mensaje final siempre con probados/compatibles/incompatibles/no probados. Filita: plazo duro por misión (300 s, CHASE_FILITA_TIMEOUT_SECONDS), latido a los 60 s, anti-duplicado, final declarado al vencer y la fila sigue. Experto en plataformas de 0.51.0 incluido.

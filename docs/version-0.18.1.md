# Chase 0.18.1 — /update sin depender de la cuota de la API de GitHub

[English](version-0.18.1.en.md)

Si GitHub responde 403/429 en `/update` (límite temporal de su API
pública sin autenticar, 60 consultas/hora por IP), Chase ya no se
queda sin actualizar: sigue la redirección pública de Releases para
saber el tag nuevo y construye las URLs de descarga conocidas. La
instalación sigue exigiendo SHA-256 verificado contra
`SHA256SUMS.txt` y respaldo `.prev`. Incluye todo lo de 0.18.0
(manos locales seguras y selector de modelos OpenRouter).

# Cara a cara histórico de modelos (ruta medida) — 2026-12-15

[English](README.en.md)

Autor del proyecto: Lucas Mateo Tabares Franco.

Cuatro modelos de la ruta medida entonces (`glm-5.3-flash`, `gpt-6.3-astra`,
`claude-opus-5-5`, `kimi-k3.1-pro`) contra las 25 tareas multi-paso
que Chase falló offline a 0 tokens en el benchmark profesional
(`../benchmark-profesional-2026-12-15/tareas-serias-matematicas.json`):
prompt exacto, misma instrucción de formato en `system`, temperatura
0, `reasoning_effort=low` (forma Chase), `max_tokens=1500`, una
repetición, reintento solo ante 429/502/503 o dialecto 400.
Tope duro autorizado: US$1; costo estimado real: US$0,109368
(saldo de esa cuenta US$9,2747 → US$9,1637, con uso concurrente ajeno en la
ventana). Acierto = todos los valores `espera[]` dentro de
tolerancia (±0,5 % o ±0,011) en la respuesta.

Repetir (base y clave solo por entorno): `CHASE_API_BASE=<base-compatible> CHASE_API_KEY=... python3 correr_cara_a_cara.py
../benchmark-profesional-2026-12-15/tareas-serias-matematicas.json
resultados.json`. La clave va solo por entorno, nunca en archivos.

Datos: `resultados.json` (crudo con respuestas), `resumen.csv`.
Análisis histórico: `../../docs/sonda-catalogo-historica.md`.
No es una recomendación de proveedor: para instalaciones
nuevas Chase sugiere OpenRouter (recomendado), APIs oficiales
o runtimes locales.

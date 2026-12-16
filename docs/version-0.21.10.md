# Chase 0.21.10 — Modelo local según tu hardware

[Español](version-0.21.10.md) · [English](version-0.21.10.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

- Nuevo comando `chase modelo-local`: detecta la RAM del equipo y
  recomienda el mejor modelo local probado en español para ese
  hardware (2 GB → Qwen2.5 0.5B, 4 GB → 1.5B, 8 GB+ → 3B).
- Una sola pregunta simple: descargar el modelo una vez y trabajar
  sin internet ni clave API, pegar una clave API, o ahora no.
- Descarga verificada por tamaño, configuración automática en
  `chase.env` y guía bilingüe
  [modelo-local-segun-hardware.md](modelo-local-segun-hardware.md).
- En ChaseOS el primer arranque ofrece esta elección.

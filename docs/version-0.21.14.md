# Chase 0.21.14 — Motor local propio: sin Ollama, sin instalar nada

[English](version-0.21.14.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

- Orden de Lucas (2026-12-16): «no quiero depender de Ollama o
  así, yo quiero que él pueda descargar y utilizar».
- `chase modelo-local` mira tu RAM, recomienda el modelo probado
  en español (2 GB: Qwen2.5 0.5B; 4 GB o más: 1.5B, Apache-2.0),
  lo descarga de Hugging Face y descarga también el motor propio
  de Chase: llama.cpp fijado en la versión b13361 (MIT), paquete
  oficial verificado por tamaño exacto y SHA-256 antes de usarlo.
- Chase prueba el motor con tu modelo antes de decir «listo».
- Al abrir `chase`, el motor arranca solo e invisible en
  127.0.0.1 con un puerto libre y se apaga al salir. Nunca
  escribes comandos del motor ni instalas Ollama, LM Studio ni
  nada parecido. Esos motores siguen disponibles como opción
  para quien ya los usa (`chase modelo-local --motores`).
- Plataformas con motor propio verificado: Linux x64/arm64,
  Windows x64/arm64, macOS Apple Silicon y Android arm64.
  En otra plataforma Chase lo dice en claro y ofrece clave API.
- Probado de verdad el 2026-12-16 en servidor: descarga del
  modelo 0.5B y del motor, arranque automático al abrir Chase,
  respuesta del modelo local y apagado del motor al salir, sin
  ningún motor externo corriendo.

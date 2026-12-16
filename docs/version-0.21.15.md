# Chase 0.21.15 — Modelo local desde el chat, igual que en terminal

[English](version-0.21.15.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

- Corrección de Lucas (2026-12-16): desde Telegram Chase respondió
  con instrucciones de instalar Ollama a mano. Eso es fricción:
  el chat debe hacer lo mismo que la terminal.
- Ahora «¿cuál modelo local me sirve?» en cualquier canal
  (Telegram, desktop, terminal, WhatsApp) mira la RAM real del
  equipo, recomienda el modelo probado en español y se ofrece a
  descargarlo él mismo, sin tocar tu API.
- «descárgalo» o «usa un modelo local» descarga el modelo y el
  motor propio de Chase, lo prueba, cambia en vivo sin reiniciar
  y lo persiste para el próximo arranque. Nunca manda a instalar
  Ollama ni runtimes externos.
- En Telegram, descargar y cambiar el proveedor es solo del
  dueño; un aprobado puede pedir la recomendación.

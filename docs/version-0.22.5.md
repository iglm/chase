# Chase 0.22.5 — «descárgalo» descarga de verdad el modelo local

[English](version-0.22.5.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

- **Causa raíz (fallo en vivo 2026-12-16):** Chase recomendaba
  Qwen2.5 1.5B y decía «dime descárgalo», pero la oferta
  pendiente vivía solo en memoria del agente: un reinicio del
  servicio, otro chat/clon o otra superficie la perdía y
  «descárgalo» caía en conversación sin descargar nada. Sin
  acuse ni progreso, además, una descarga de ~1 GB parecía
  silencio.
- **Corrección (M-328):** la oferta se persiste en archivo y
  sobrevive reinicios y clones; «descárgalo» a secas, aun sin
  recomendación previa en el hilo, recomienda por RAM y
  descarga modelo + motor propio, lo prueba, cambia en vivo y
  guarda. Acuse inmediato en Telegram/filita, progreso
  consultable con «cómo va la descarga», y si falla, causa
  clara con reintento diciendo «descárgalo» otra vez (lo ya
  descargado se reutiliza). Regresión con la frase exacta tras
  reinicio simulado.
- **Sin premium:** la versión libre sigue completa y funcional.

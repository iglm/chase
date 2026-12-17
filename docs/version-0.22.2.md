# Chase 0.22.2 — Nunca devolver la tarea: oro, documento e IA con más libertad

[English](version-0.22.2.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

- **Oro y mercados (M-317):** «puedes analizar el oro, está en
  tendencia al alza o ala baja?» va solo a investigación web
  citada con precio actual y tendencia semanal/mensual. Chase ya
  no responde pidiendo que digas «busca precio del oro hoy».
- **Documento en el hilo (M-318/M-319):** un documento de
  Telegram se lee desde sus bytes, nunca como ruta temporal
  tratada como comando. Sin caption da ficha a 0 tokens; con
  caption responde desde fragmentos; la pregunta siguiente
  «según este documento» responde desde el contenido guardado
  acotado en el hilo, sin volver a subirlo. Una ruta con segundo
  `/` nunca es comando slash.
- **Más libertad de IA (M-320):** lo local sigue primero, pero
  sin auxiliar de imagen/voz Chase entrega resultado local ahora
  (SVG / texto listo para leer) en vez de «repíteme el pedido»;
  el presupuesto abierto sube a 4000 de entrada / 1500 de salida
  con el mismo tope diario duro, y el sistema ordena encadenar
  herramientas en un turno y confirmar solo lo consecuente.
- **Sin premium:** la versión libre sigue completa y funcional.

# Chase 0.27 — «Descárgalo» determinista antes del modelo

Fallo en vivo (2026-12-20): tras la oferta de `/api`, el dueño ordenó «descárgalo» y el modelo respondió que no tenía terminal ni podía descargar, aunque el runtime sí tiene esa capacidad. Corrección: la orden formal y cerrada de modelo local (descarga directa, «descárgalo» y consulta de progreso) es sintaxis del dueño, igual que `/api`, y ejecuta antes que modelo-primero; Telegram ya limita la orden al dueño antes de llegar al agente. Prueba de regresión permanente del caso.

Además, la CI quedó en rojo el domingo porque una prueba de agenda creaba un evento «mañana» y lo buscaba en «agenda semana»: el domingo, mañana ya pertenece a la semana siguiente. La prueba ahora crea el evento hoy, válido cualquier día.

Instaladores de todas las plataformas desde la etiqueta `v0.27` y redespliegue del servidor con el binario oficial verificado contra las sumas publicadas.

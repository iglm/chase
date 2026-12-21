# Chase 0.36 — Excel de precios de raíz y HTTP 400 del modelo local

Fallo vivo 2026-12-20: «crea un Excel sobre precios de repuestos de la moto vstrong 250 y mandamelo» devolvió la tarea tras mirar catálogos sin precios unitarios, y el Qwen2.5 1.5B local falló HTTP 400 respondiendo el respaldo.

Excel de precios: orden cerrada ejecutada por Go antes que el modelo (`internal/agent/excel_precios.go`), typo corregido (vstrong → Suzuki V-Strom 250), reformulaciones por familia, lectura real de páginas sin precio en el fragmento, precios con fuente/enlace/evidencia, .xlsx adjunto por Telegram y WhatsApp (documento real; antes WhatsApp lo descartaba) con hojas Precios/Huecos/Notas. Nunca devuelve la tarea.

HTTP 400 local: el motor arrancaba con `-c 2048` mientras la ventana declarada por RAM llegaba a 8192. Ahora coinciden (2048-8192), el overflow de llama.cpp se reconoce, no van tools nativas al motor local, el perfil tiny manda sobre turno fuerte y la escalación pagina a la ventana real. `/status` nombra el último fallo del principal.

Instaladores e ISO en espera de la palabra de Lucas; servidor desplegado en 0.36.

# Chase 0.31 — /status y /restart reales y set completo de comandos

Caso que lo motiva: Chase descargó Qwen2.5 1.5B y su motor local, Lucas preguntó «como reinicio chase» y Chase devolvió instrucciones genéricas de terminal/systemd/Docker en vez de reiniciarse él mismo; el modelo local falló HTTP 400 y respondió el respaldo. Regla desde esta versión: lo que Chase puede hacer, Chase lo hace.

Examinados Claude Code, OpenCode, OpenClaw, Hermes y jcode. Registro central único (`internal/comandos`, patrón Hermes) con 23 comandos que genera ayuda (/help, /commands), menú de Telegram (`setMyCommands`), lista de WhatsApp y tarjetas/plantillas slash del desktop, para que ningún canal quede atrás. Todos también en palabras ordinarias exactas, deterministas a 0 tokens antes del modelo, sin secuestrar conversación abierta.

- `/restart`: reinicio real de sí mismo en cualquier montaje (exec mismo PID en Unix/Termux/systemd/Docker; spawn+salida en Windows), marca con canal/chat destino, hilo y filita persistidos, aviso «ya volví» al mismo chat con versión y tiempo fuera. Solo dueño; en grupo, silencio.
- `/status`: salud probada, no declarada: versión, proveedor/modelo y respaldo, último fallo real registrado, motor local sondeado en vivo, RAM del proceso y del equipo, uptime, gasto medido, sesiones vivas y canales configurados.
- `/doctor`: sondas reales acotadas (config y permisos, disco escribible, DNS, proveedor, motor local, reloj/zona, versión vs última publicada) con arreglo propuesto.
- Nuevos: `/new /compact /sessions /memory /tools /usage /stop /undo /export /logs /version /whoami /commands`; unificados `/help /model /provider /api /cli /update /goal`. `/stop` limpia la filita del chat al instante.
- Terminal: `chase status`, `chase restart`, `chase comandos`, `chase doctor`.

Instaladores e ISO en espera de la palabra de Lucas («no lo hagas aun»); servidor desplegado en 0.31. Fuera con razón: /rewind de archivos y /fork esperan madurez de la oleada 5.

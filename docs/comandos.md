# Comandos de Chase

[Español](comandos.md) · [English](comandos.en.md)

Registro central único (`internal/comandos`): de ahí salen la ayuda,
el menú de Telegram (`setMyCommands`), la lista de WhatsApp y las
tarjetas/plantillas slash del desktop. Todos funcionan también en
palabras ordinarias exactas («reiníciate», «¿cómo estás de salud?»,
«nueva conversación»), deterministas a 0 tokens antes del modelo, sin
secuestrar la conversación abierta: «¿cómo reinicio el router?» sigue
siendo conversación.

| Comando | Qué hace | Dueño |
|---|---|---|
| `/help` `/commands` | Ayuda y lista completa del registro | |
| `/status` | Estado real probado: versión, proveedor/modelo y respaldo, último fallo real, motor local sondeado, RAM, gasto, sesiones, canales | |
| `/doctor` | Diagnóstico activo con sondas reales y arreglo propuesto | |
| `/restart` | Chase se reinicia él mismo (exec mismo PID en Unix/Termux/systemd/Docker; spawn en Windows), guarda hilo/filita y avisa «ya volví» al mismo chat | ✓ |
| `/new` | Conversación nueva sin perder memoria durable | |
| `/compact` | Pliega el hilo en resumen con procedencia y sigue | |
| `/sessions [id]` | Sesiones vivas: listar y mostrar hilo | ✓ |
| `/memory [buscar\|olvidar <texto>]` | Qué recuerda, buscar, olvidar del hilo con confirmación | |
| `/tools [filtro]` | Catálogo real de herramientas invocables | |
| `/usage` | Tokens/costo hoy y semana por modelo, medidos | |
| `/stop` | Limpia la filita del chat; lo ya corriendo entrega su final | ✓ |
| `/undo` | Deshace el último turno registrado del hilo | |
| `/export` | Exporta la conversación a Markdown adjunto | |
| `/logs [n]` | Últimas líneas del registro, redactadas | ✓ |
| `/version` | Versión y canal de actualización | |
| `/whoami` | Tu nivel de permiso en este canal | |
| `/model` `/provider` | Modelo/proveedor activo y cambio guiado | proveedor ✓ |
| `/api` `/cli` | Bloque de conexión listo para copiar | ✓ |
| `/update` | Actualización con informe de mejoras | ✓ |
| `/goal` | Meta activa: crear, ver, ejecutar al decir «sí» | |
| `/termux` | Teléfono completo por Termux:API (foto, GPS, SMS/llamada con freno, trabajo persistente, cola offline) | ✓ |
| `/potencia [estado\|desahogo\|coloros]` | Potenciar el celular: lo pesado a tu servidor, desahogo con vista previa y confirmación, guía ColorOS | ✓ |
| `/verificar [caso.json]` | Verificador independiente: criterios deterministas con evidencia, productor distinto del verificador | ✓ |

En canales con aprobados (Telegram/WhatsApp) los comandos de dueño
solo responden al dueño; en grupo, silencio. En terminal/desktop
local eres el dueño en tu equipo. También desde la terminal:
`chase status`, `chase restart`, `chase comandos`, `chase doctor`.

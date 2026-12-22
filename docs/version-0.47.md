# Chase 0.47 — Poda de botones de la app

[Español](version-0.47.md) · [English](version-0.47.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

De la captura de Lucas el 2026-12-22: la bienvenida «Empieza ya,
sin clave» reaparecía aunque ya tenía Gemini importado, y el chat
mostraba «No pude cargar este chat: TypeError: Failed to fetch».
Su veredicto: la app estaba llena de botones inútiles. La auditoría
botón por botón confirmó el fondo: casi ninguno estaba muerto, pero
la misma acción se ofrecía hasta seis veces (139 botones estáticos
más 15 tarjetas en la página que sirve la APK).

Ahora la pantalla principal tiene seis controles: ☰, Nuevo chat y
Panel en la cabecera; Dictar, Foto/Adjuntar y Enviar en el
composer. Todo lo demás vive en una sola lista dentro de ☰ (Centro,
Notas y memoria, Termux, Campo híbrido, Aprobaciones, Configurar,
Ajustes, Ayuda, Dosis, Cuentas y el interruptor de modelo fuerte),
con la paleta Ctrl+K en desktop. Botones estáticos: 139→84, y 76
servidos cuando ya hay proveedor configurado.

Fuera los duplicados y los engañosos: 📊 Estado (abría Presupuesto),
la parrilla CARDS de escaparate con Reiniciar sin confirmación,
Accesos rápidos, Secciones móvil, los 8 botones de navegación del
inspector y, en el panel Termux nativo, Captura de campo (enviaba
lo mismo que Termux estado) y la Bandeja de frenos duplicada. Notas
se fusionó en Memoria; Grafo y Conectores quedaron en Ajustes;
Herramientas, Archivos y Presupuesto, en las pestañas del Centro.
Ninguna capacidad se pierde: todo sigue alcanzable por palabras
normales, la paleta o el Centro.

Las dos reparaciones de la captura: la bienvenida ya no se inyecta
si hay proveedor configurado, y el «ya visto» se persiste en el
servidor (`<cerebro>/.chase/primer-exito.json`), no en el
almacenamiento del navegador interno que se perdía al cambiar el
puerto local. Y un fallo de red ya no imprime el error técnico en
inglés como si Chase lo hubiera dicho: muestra «Chase se está
reiniciando…», reintenta solo en lecturas idempotentes y ofrece
botón Reintentar; la lista de chats ya no traga el error en
silencio.

Honesto: nada de esto está probado aún en el Reno7 real de Lucas,
esa prueba sigue siendo la compuerta, y ChaseOS sigue en 0.39.

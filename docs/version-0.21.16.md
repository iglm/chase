# Chase 0.21.16 — Frontend completo: incluir conectores y MCP desde la interfaz

[English](version-0.21.16.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

- Pregunta de Lucas (2026-12-16): «¿ya el frontend está perfecto
  y con los botones cableados y completos con posibilidad de
  incluir conectores y MCP?». Auditoría honesta: los botones
  principales sí estaban cableados, pero **Conectores solo
  listaba texto**: no se podía incluir, activar, probar ni borrar
  un MCP desde la interfaz, y el buscador prometía «correo» pero
  el filtro lo rechazaba. Eso no era completo; ahora sí.
- Desktop, botón **Conectores**: tarjetas con estado real de cada
  conector/MCP/CLI en este equipo y botones que hacen cosas de
  verdad: **▶ Probar** (MCP lista sus herramientas, CLI verifica
  que está instalado, sin ejecutar nada), **💬 Usar en el chat**,
  **＋ Incluir / activar**, **⏸ Apagar / ▶ Activar** y **🗑 Borrar**
  (solo los tuyos; el catálogo solo se apaga).
- **＋ Incluir conector / MCP**: formulario en lenguaje simple
  (MCP HTTP, MCP local, CLI local o conector API) que guarda en
  `connectors.json` (0600) junto a tu configuración, y el mismo
  registro lo ven chat, terminal, Telegram y Android. Nunca se
  pega una clave: solo el **nombre** de la variable del token.
  Validación en el servidor: sin shell, sin URL con credenciales,
  sin reemplazar los conectores que ya vienen activos.
- Buscador de conectores con texto libre de verdad: `correo`,
  `nube`, `git`, `gembridge`… además de `mcp` y `cli`, también en
  el chat (`conectores` sigue igual).
- Prueba mecánica permanente contra botones muertos: cada botón
  estático del desktop debe tener su handler, o el test falla.
- Android ya incluía MCP HTTP desde Configurar (JSON cifrado) y su
  botón Conectores/MCP estaba cableado; sin cambios ahí.

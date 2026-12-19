# Chase Desktop — chat principal, canales y chats paralelos

[English](desktop-chats.en.md)

`chase desktop` abre el chat de escritorio local (solo `127.0.0.1`,
sin Telegram y sin servidor) con barra lateral como
una app de chat de verdad:

- **Buscar**: filtra chats por título y por texto de los mensajes,
  sin importar acentos (`cafe` encuentra `café`). Determinista,
  0 tokens.
- **Chat principal**: tu conversación de siempre en desktop. El
  historial que ya tenías queda como chat principal, no se pierde.
- **Canales**: los hilos de Terminal y Telegram se ven en
  la barra, **solo visualización**. Desde desktop no se responde
  dentro de un canal, para no suplantar ese canal; para hablar,
  usa ese canal o un chat paralelo.
- **Chats paralelos**: botón «+ Nuevo chat paralelo». Cada uno es
  un hilo independiente, con su propio contexto: lo que hables en
  uno no contamina el otro. El primer mensaje le pone el título
  (puedes renombrarlo) y se puede borrar; el principal y los
  canales no se borran desde aquí.

## Interfaz completa (botones y paneles)

Desktop es una app completa, no una caja de chat pelada:

- **Barra superior**: nuevo chat, grafo, herramientas, conectores,
  estado y saldo, tema claro/oscuro, tamaño de letra, ayuda y un
  indicador de salud local con la versión.
- **Acciones rápidas**: tarjetas que tocan y trabajan a 0 tokens
  (herramientas, status, conectores, trabajo de campo, trading,
  Binance solo lectura, gráficos de barras/torta, conversiones,
  grafo y backtest de ejemplo).
- **Panel de conectores**: catálogo MCP/CLI/correo/nubes con filtro,
  servido por la API local.
- **Chats paralelos con botones**: renombrar ✏️ y borrar 🗑 desde la
  barra lateral, cableados a la API (antes existía la API sin botón).
- **Composer completo**: dictado por voz si el navegador lo ofrece,
  interruptor de modelo fuerte, contador de caracteres, copiar
  respuesta y medidor de tokens de la sesión.
- **Grafo con controles**: buscar, filtrar, zoom, centrar y recargar.
- **Atajos**: `Ctrl+K` buscar, `Alt+N` chat nuevo, `Alt+G` grafo.
  En pantallas pequeñas la barra lateral se vuelve cajón con ☰.

La APK Android muestra esta misma interfaz adaptada a pantalla de celular, sin frontend paralelo.

Todo va incrustado en el binario (sin CDN ni fuentes externas):
funciona sin internet, solo en `127.0.0.1`, con token de sesión.

## Paralelo de verdad

No son pestañas decorativas: cada chat responde con su propio clon
del agente, así varios chats pueden estar respondiendo **al mismo
tiempo** sin cruzarse el hilo ni las confirmaciones de permisos.
Puedes cambiar de chat mientras otro piensa; un punto verde marca
las respuestas que llegaron mientras estabas en otro chat y un
indicador girando marca los que siguen respondiendo.

## Límites honestos

- El hilo guardado por chat es el mismo de siempre: últimos turnos
  + resumen determinista, con vencimiento de 48 horas sin uso y
  máximo 50 sesiones entre todos los canales. Es contexto corto
  para trabajar, no un archivo histórico completo.
- Los canales se ven solo si ese proceso (Telegram/
  terminal) comparte el mismo archivo de sesiones de esta máquina.

## Desktop funcional de verdad

Además de chatear, la pantalla trabaja como una app completa:

- **Resumen vivo e inspector 📌**: notas del cerebro, tokens de
  hoy contra tu límite diario, modelo diario/fuerte (nunca la
  clave), chats, habilidades y versión, leídos del estado real
  por `/api/status` a 0 tokens.
- **Mis notas 📓**: explorador local de tu carpeta cerebro con
  búsqueda sin acentos y lector incorporado; solo lee dentro de
  esa carpeta (sin escapar por rutas ni enlaces) y puedes pedirle
  a Chase que analice la nota abierta.
- **Paleta de comandos ⌘ (`Ctrl+K`)**: busca acciones y chats con
  teclado (↑ ↓ Enter), sin cazar botones.
- **Adjuntos 📎**: arrastra un archivo de texto (o usa el botón)
  y viaja con tu mensaje; plantillas con 💡 o escribiendo `/`.
- **Mensajes con acciones**: copiar, escuchar 🔊, editar y
  reenviar, regenerar, cronómetro mientras trabaja y cancelar la
  espera. El Markdown se lee bien: títulos, listas, tablas, citas
  y código.
- **Exportar ⬇**: descarga el chat abierto en Markdown.
- **Fijar chats ⭐** arriba, **ajustes ⚙️** (tema, acento,
  compacto, Enter para enviar, resumen/acciones) guardados solo
  en tu computador.

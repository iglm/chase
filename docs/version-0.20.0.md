# Chase 0.20.0 — grafo, memoria semántica, offline, Binance, trading, expediente y cola de misiones

[Español](version-0.20.0.md) · [English](version-0.20.0.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Informe de mejoras real de esta versión (lo que un Chase instalado
recibe con `/update`): todo lo que entró al árbol desde la 0.19.6 y
quedaba sin publicar, ahora en una sola estable verificada.

- **Grafo de interconexiones local (0 tokens):** «grafo»,
  «grafo de café», «vecinos de café» sobre los enlaces del cerebro:
  notas, etiquetas, enlaces faltantes, huérfanas y centros
  ([grafo-interconexiones.md](grafo-interconexiones.md)).
- **Memoria semántica con turbovec-companion:** búsqueda por
  significado en la primera carpeta, local y sin claves, con
  respaldo BM25 cuando el companion no está.
- **Modelos pequeños offline:** frontera declarada de qué puede
  hacer un modelo local pequeño y qué no, con herramientas locales
  primero y OpenRouter recomendado cuando hay red
  ([OFFLINE_AND_MODELS.md](OFFLINE_AND_MODELS.md)).
- **Créditos y donaciones:** créditos del autor y canales de apoyo
  activados (Binance y cripto, ver README).
- **Binance Spot seguro (solo lectura por defecto):**
  `binance_ping`, `binance_price`, `binance_balance`,
  `binance_orders` y `binance_order_test` (solo valida, nunca
  ejecuta dinero real; retiros: nunca) ([BINANCE.md](BINANCE.md)).
- **Trading y análisis técnico:** motor universal con indicadores,
  gestión de riesgo y puente MT4/MT5 en modo seguro
  ([TRADING.md](TRADING.md)).
- **Expediente local invocable desde el chat (0 tokens):**
  «expediente en /ruta», «cronología del expediente en /ruta»,
  «plazos del expediente en /ruta», «evidencias de <término> en
  /ruta» y «contradicciones del expediente en /ruta», siempre sobre
  la carpeta que el dueño autorice (`CHASE_CASEWORK_DIR` como
  defecto opcional), con fuente exacta archivo:línea y sin seguir
  enlaces que escapen de esa carpeta.
- **Cola de misiones S/M/L invocable (0 tokens):** «cola de
  misiones», «agrega misión S|M|L <título>» y «siguiente misión»,
  registrada antes de ejecutarse y verificada releyendo el archivo.
- **Investigación, continuidad y evidencia invocables:**
  «verifica doi 10.xxxx/yyyy» normaliza el DOI y declara que falta
  contrastarlo con Crossref/editorial (nunca cita de memoria);
  «estado de continuidad» y «respaldos de memoria» reportan
  existencia sin volcar contenido; «hash de /ruta/archivo» entrega
  el SHA-256 como evidencia verificable.
- **Documentación integral bilingüe:** mapa de capacidades en
  README, arquitectura, offline/modelos, grafo y trading en
  español e inglés, y [ESTADO.md](ESTADO.md) al día.
- **Higiene del árbol:** fixtures con IP de ejemplo (nunca la real)
  y estado de pruebas fuera del repo (notas/agenda/copia sin ruta
  de estado van a carpeta temporal, no contaminan el código).
- Verificado antes de publicar con `go vet ./...`,
  `go test ./...` completo y compilación Windows amd64.
  Instaladores Linux, Windows, macOS, Termux, paquetes .deb y APK
  Android con checksums SHA-256; un Chase instalado se actualiza
  con `/update`.

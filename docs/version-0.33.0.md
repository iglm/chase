# Chase 0.33.0 — Cosecha completa forks y ATAK/Meshtastic (solo Linux)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Por orden de Lucas el 2026-12-17 se aplican en Chase todas las mejoras cosechables de ATAK/Meshtastic y de sus 40 forks, reescritas en Go con biblioteca estándar, sin copiar código GPL ni evasiones. Solo Linux en esta etapa: APK, Windows, macOS, Termux e ISO quedan quietos hasta que Lucas pruebe y apruebe actualizar todo el stack.

## Campo y mapas
- GPX importar/exportar y KML exportar con edad y vencimiento del punto.
- Cola offline guardado/enviado/confirmado/fallo con dedup y reintentos.
- Simulador LoRa formato propio: paquete mínimo, anti-repetición, saltos, envío por movimiento/tiempo. Radio real queda tras verificar banda/potencia en Colombia y consentimiento.
- SRTM .hgt local: altitud y pendiente aproximadas, declaradas aproximadas.
- Inspector MBTiles/GeoPackage y catálogo de fuentes de mapa solo offline permitido, con licencia y atribución.

## Seguridad y licencias
- `licencias` en lenguaje natural: clasifica MIT/BSD/Apache/CC0, copyleft condicional y rechazo no comercial/sin licencia; parsea go.mod y genera avisos.
- Escáner local ECC de skills/MCP con semáforo antes de instalar.
- Verificación después de actuar y foto antes de tocar con deshacer.
- Aprobación clara solo en lo sensible.

## Memoria y relevo
- Relevo entre agentes/máquinas, correcciones MEIS con aprobación de la persona, cerebro por proyecto, hechos editables con fuente/fecha/confianza, perfiles campo/casa/trabajo, checkpoint reanudable e índice de habilidades a 0 tokens.

## Datos de campo
- Serie etiquetada tipo xarray en Go, estadística con huecos tipo bottleneck (sin dato no es cero), sparse, notas Markdown tipo zk con índice reconstruible, tabla dinámica y gráfico por grupo sin perder el streaming de archivos grandes.

## Investigación y navegador
- Investigación profunda con subpreguntas, huecos, segunda búsqueda, costo antes de gastar, evidencia etiquetada y perspectivas múltiples con fuentes por sección.
- Navegador por accesibilidad numerada sin stealth, pausa login/CAPTCHA humano; modo clase, ayuda offline, checklist español natural, modelo según RAM y ficha de conector.

## No aplicado por diseño
- gemini-mcp-bridge, autoaprobación, stealth, cuentas/cookies/proxies, sculta GPL y duplicados sin idea nueva.

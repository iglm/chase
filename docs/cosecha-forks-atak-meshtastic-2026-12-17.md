# Cosecha para Chase: ATAK/Meshtastic y todos los forks de iglm

Fecha: 2026-12-17, America/Bogota. Autor del proyecto: Lucas Mateo Tabares Franco.

Inventario verificado por GitHub API: cuenta `iglm`, 67 repos propios en la lista de owner, **40 forks** y 27 originales. En esta cosecha se revisan los 40 forks, uno por uno. No se copió código protegido: se cosechan ideas y se reescriben en Go liviano, o se interoperan formatos abiertos.

Regla de licencia en sencillo: MIT, BSD y Apache-2.0 permiten aprender y reutilizar conservando avisos; en Apache cuidar `NOTICE`. GPL-3.0 no se copia ni se mete dentro de Chase MIT; solo idea general reescrita desde cero o herramienta externa separada. Sin licencia o `NOASSERTION` es sin permiso claro: no copiar texto ni código. En listas awesome, la licencia cubre la lista, no cada proyecto enlazado. En mapas, la licencia del programa no cubre el mapa de fondo.

## 1. ATAK / Meshtastic: qué cosechamos para Chase

| Pieza | Idea para Chase | Licencia / riesgo | Prioridad | Cuándo |
|---|---|---|---|---|
| ATAK-CIV oficial | Punto con dueño, tipo, hora, precisión y vencimiento: si la posición es vieja, Chase dice “hace 2 horas” en gris, no la finge actual. Capas prendibles: lotes, sensores, rutas, alertas. Paquete de salida ZIP sin señal. | Licencia no estándar en GitHub, riesgo alto. No copiar código ni redistribuir binario. | Media | Filita: capas y paquete de salida |
| Meshtastic firmware | Red de radios que se pasan mensajes: número único anti-repetición, límite de saltos, confirmación solo en alertas, guardar y reintentar. Sensor que duerme y despierta a transmitir poco. | GPL-3.0. No copiar ni empaquetar en Chase. Verificar banda y potencia permitidas en Colombia antes de radio real. | Alta concepto | Filita hardware; ya simulador Linux |
| Meshtastic Android | Cola de salida sin señal con estados claros: guardado, enviado, confirmado, falló. Mapa guardado antes de salir. Aviso si GPS apagado o posición vieja. | GPL-3.0, no copiar. Idea general segura reescrita. | Alta | Ya: cola offline Linux |
| Meshtastic ATAK-Plugin | Traductor en gateway: paquete LoRa chiquito se vuelve evento claro “sensor 12, humedad 31 %, batería 78 %, hace 4 min”. Separar posición, alerta, texto y telemetría. | GPL-3.0, no copiar traductor ni definiciones. Formato propio Chase. | Alta | Ya: formato propio y lector simulado |
| ATAK-Maps | Catálogo de fuentes de mapa con ficha: zoom, atribución, licencia, fecha y si permite offline. Rechazar fuentes sin permiso de caché. | Repo MIT, pero el mapa de fondo no es MIT. Riesgo real: términos del proveedor. | Media | Ya: catálogo solo fuentes permitidas |
| Elevación SRTM | Altitud y pendiente aproximadas del lote y perfil de ruta offline, siempre diciendo “aproximado”, útil en café de ladera. | Dato de uso amplio con fuente y atribución. Resolución gruesa, error en cañada/bosque. | Alta | Ya: lector local con caché del distrito |
| MBTiles | Un archivo con mapa del distrito sin señal; Chase inspecciona zona, zooms, peso, fuente y fecha. | Formato abierto tipo SQLite. Riesgo en licencia del mapa y de la librería Go SQLite. | Alta | Ya: inspector Linux |
| GeoPackage | Capas serias en un archivo: lotes, veredas, caminos, sensores, visitas, para QGIS y técnicos. | Estándar abierto. Costo técnico mayor que GPX. | Media | Filita, después de GPX/MBTiles |
| GPX | Importar/exportar rutas de visita, puntos de lote y sensor, recorrido del día con hora y altura. Puente celular-GPS-ATAK-QGIS-Chase. | Formato abierto, riesgo muy bajo. Validar coordenadas y fechas. | Alta | **Ya aplicado en rama: ver abajo** |
| KML/KMZ | Exportar lotes y puntos para Google Earth/ATAK con nombre y descripción. Importar KMZ complejo después, con límites anti-ZIP/XML peligroso. | Formato abierto. KMZ es ZIP y KML es XML: poner límites. | Media-alta | **Ya exportar KML en rama** |
| LoRa posiciones | Paquete mínimo: id, secuencia, lat/lon enteros, altura, batería, precisión, tipo. Enviar si se movió >50 m o cada 5-15 min, con espera aleatoria. Privacidad: exacto solo equipo autorizado. | Idea y formato propio: riesgo bajo. Riesgo radio y privacidad. | Alta | Ya simulador; filita radios reales |

## 2. Los 40 forks, uno por uno

| # | Fork iglm (upstream) | Idea cosechable para Chase | Licencia | Prioridad |
|---:|---|---|---|---|
| 1 | awesome-agentos (Egv2) | Misión reanudable con punto de guardado paso verificado: si se va luz/internet en campo, retomar sin repetir todo. | CC0 lista | Alta |
| 2 | awesome-ai-agent-platforms (Agenta-AI) | Ficha antes de conectar: licencia, local/nube, costo y offline en español sencillo. | CC0 lista | Media |
| 3 | awesome-ai-agents (e2b-dev) | Nada nuevo: lista enorme, lo útil ya está en swarm/herramientas/memoria. | NOASSERTION | No |
| 4 | awesome-ai-agents-jenqyang (Jenqyang) | Índice local buscable de habilidades para elegir herramienta a 0 tokens desde lenguaje natural. | Sin licencia | Baja, solo idea |
| 5 | awesome-harness-engineering (ai-boost) | Verificar después de actuar: archivo existe, Excel abre, filas cuadran, comando salió bien; si falla, decirlo y probar otra ruta. | NOASSERTION, tratar sin permiso claro | Alta |
| 6 | awesome-local-ai (msb-msb) | “¿Qué modelo cabe en mi computador?” según RAM, con cuantización y límites explicados. Chase ya recomienda por hardware; pulir explicación. | Sin licencia | Alta, ya parcial |
| 7 | awesome-muse (cszach) | Aprobación clara solo para lo sensible: enviar, borrar, gastar, publicar. Lo demás libre, sin autoaprobación. | CC0 lista | Media |
| 8 | awesome-personal-ai-assistants (elyase) | Perfiles campo/casa/trabajo con memoria, canales y permisos separados. | CC0 lista | Media |
| 9 | browser-use (browser-use) | Nada de stealth. Solo navegador visible, pasos numerados y pausa para login/CAPTCHA humano. | MIT, riesgo términos si stealth | Baja, parte limpia |
| 10 | deja-vu (vshulcz) | Relevo entre agentes/máquinas: objetivo, decisiones, archivos, pruebas y abierto; memoria local 0 tokens. Muy espíritu Chase. | MIT | Alta |
| 11 | ECC (affaan-m) | Escáner local antes de instalar skill/MCP: permisos, secretos y comandos peligrosos con semáforo en español, 0 tokens. No importar cientos de skills en bloque. | MIT | Alta |
| 12 | excel-mcp-server (haris-musa) | Tabla dinámica y gráfico por vereda en lenguaje natural sobre Excel grande, sin perder streaming 500.000 filas; subconjunto en Go. | MIT, Python pesado no meter | Alta |
| 13 | Game-Anything (HKUDS) | Aprender jugando: mini-simulador offline de decisiones de finca con retroalimentación. Para capacitar, no núcleo ahora. | MIT | Baja |
| 14 | GemBridge (mingzi206-gh) | Foto antes de tocar y deshacer en 1 clic; modo solo-lectura para auditar. Mano opcional, nunca obligatoria. | MIT | Alta |
| 15 | gemini-mcp-bridge (DaBinBinah) | Nada: usa sesión web para gastar otra cuota, evasión y riesgo de cuenta. Ruta limpia es API oficial. | MIT, riesgo términos Google | No |
| 16 | go (golang) | Prácticas Go: context, embed, slog, fuzzing en GPX/KML/LoRa, perfiles antes de optimizar. No mantener fork del lenguaje para Chase. | BSD-3 | Alta prácticas |
| 17 | gpt-researcher (assafelovic) | Investigación ordenada: subpreguntas, fuentes con fecha/enlace, citas y costo antes de gastar; primero local offline. Método, no pila Python. | Apache-2.0 | Media-alta |
| 18 | humanizer (blader) | Checklist local español natural: frases de robot, repeticiones y tono tieso. Para escribir natural, no engañar detectores. Ya hay humanizador externo. | MIT | Baja |
| 19 | iglm.github.io (cotes2020/chirpy-starter) | Ayuda offline embebida en binario desde README: instalación y ejemplos sin internet. | MIT | Media |
| 20 | local-deep-research (LearningCircuit) | “Investiga a fondo”: preguntas, buscar, detectar huecos, buscar otra vez, informe citado; también sobre documentos locales. | MIT, método no código pesado | Alta |
| 21 | MEIS (Armorys) | Memoria que aprende de correcciones: “salió mal → regla”, fecha, confianza y caducidad; cambios de reglas los aprueba la persona. | MIT | Alta |
| 22 | multi-agent-account-manager (ldjx7, Duohai) | Para Chase nada nuevo de cuentas. Lo útil ya fue PR 61-74 a Duohai y fork de integración. No cookies/proxies. | Apache-2.0 | No para Chase |
| 23 | muse-auto-approve (homieyangg) | Nada. Quita frenos de seguridad; Chase pide permiso en lo importante. | MIT, riesgo seguridad | No |
| 24 | muse-xkit (Jonnyhlkw) | Leer X público abierto citando enlace y decir “pide login, no lo leí” si hay muro. Sin evadir. | MIT, riesgo plataforma | Baja |
| 25 | muse4ai (andrew-babo) | Perfil de agente con identidad, memoria y skills por rol, sin atarlo a cuentas de terceros. Verificar README antes de adoptar más. | MIT | Baja |
| 26 | OpenMAIC (THU-MAIC) | Modo clase sobre documento local: uno explica, otro pregunta como alumno, otro evalúa mini-prueba. Solo guion de roles, no app enorme. | MIT | Media |
| 27 | pip-licenses (poetry-in-the-code) | `chase licencias`: revisar dependencias Go, generar avisos de terceros y frenar licencia que impida monetizar. Automatiza puerta manual. | MIT | Alta |
| 28 | playwright-mcp (microsoft) | Navegar por árbol de accesibilidad con elementos numerados en vez de capturas: menos tokens, más preciso. Módulo opcional externo, no binario liviano. | Apache-2.0 | Alta opcional |
| 29 | project-brain (OoneBreath) | “Conoce este proyecto”: indexar repo local 0 tokens, mapa/decisiones/estado en archivo cerebro actualizable. Fusionar con MEIS. | MIT | Media-alta |
| 30 | pygments (pygments) | Colorear código en terminal/respuestas con resaltador mínimo Go offline. Comodidad visual. | BSD-2 | Baja |
| 31 | requests (psf) | Nada nuevo: tiempos límite, reintentos con espera y errores claros ya los da Go estándar bien usado. | Apache-2.0 | No |
| 32 | sculta (wrong-nebula) | Nada: 3D Rust lejos del núcleo y GPL contaminaría MIT/monetización. | GPL-3.0 | No |
| 33 | sparse (pydata) | Guardar solo lo que existe en tablas lote×día×variable; y clave: sin dato no es cero. Lluvia cero, sensor apagado y dañado son tres cosas. | BSD-3 | Media-baja |
| 34 | storm (stanford-oval) | Informe mirando varios lados: productor, agrónomo, clima, mercado, suelo, sanidad; índice y fuentes por sección, sin inventar citas. | MIT | Media-alta |
| 35 | turbovec (RyanCodrai) | Búsqueda por significado con vectores comprimidos, id estable, borrado y filtro por colección. Medir en Linux contra búsqueda actual antes de meter núcleo Rust. | MIT, riesgo técnico | Media, prueba |
| 36 | ViceNET (trevaun23) | Memoria por finca/persona seria y editable: hechos con fecha, fuente y confianza; ver/corregir/borrar. Nada de rasgos inventados ni voz clonada. | MIT | Alta diseño |
| 37 | xarray (pydata) | Serie de campo etiquetada: tiempo, lote, sensor, variable, unidad, fuente y huecos; alinear lluvia con humedad sin mezclar unidades. En Go pequeño. | Apache-2.0 | Alta |
| 38 | xbased (crazyriddler) | Solo idea suelta: lista de compatibilidad probada por equipo/sensor. Emulador Xbox no encaja. | NOASSERTION | No |
| 39 | zk (zk-org) | Notas Markdown planas del usuario: plantilla visita, etiquetas, enlaces, índice borrable y reconstruible. Nota manda, índice es desechable. | GPL-3.0, solo idea | Alta |
| 40 | bottleneck (pydata) | Estadística de sensores con huecos: promedio/mediana móvil ignorando faltantes y exigiendo mínimo de datos buenos, diciendo “112 de 168 lecturas”. Reescribir en Go. | BSD-2 | Alta |

## 3. Orden de cosecha recomendado

Ya, solo Linux y reversible: GPX importar/exportar y KML exportar; serie etiquetada tipo xarray más estadística tipo bottleneck; notas Markdown tipo zk; `chase licencias`; verificación después de actuar; relevo tipo deja-vu; escáner ECC de skills/MCP; foto y deshacer GemBridge; cola offline y simulador LoRa con formato propio; SRTM local e inspector MBTiles.

Filita: investigación profunda local-deep-research + gpt-researcher + storm con presupuesto visible; navegador accesibilidad playwright-mcp opcional; Excel dinámico/gráficos; perfiles campo/casa/trabajo; modo clase OpenMAIC; ayuda offline embebida; GeoPackage; gateway LoRa real tras verificar Colombia; prueba medida turbovec.

No: gemini-mcp-bridge, muse-auto-approve, stealth de browser-use, sculta GPL, xbased sin licencia, requests duplicado, awesome-ai-agents sin idea nueva, cuentas/cookies/proxies de Duohai para Chase.

## 4. Aplicado en esta pasada

Ver sección de cierre del reporte entregado a Lucas: rama aislada en `iglm/chase` con paquete Go stdlib de campo GPX/KML y pruebas, más este informe en workspace y misiones en filita. No se tocó `main` porque Muse 6 estaba empujando Chase 0.32.0 esa mañana; no se pisa su carril y no se fuerza instalador por una rama sin fusionar.

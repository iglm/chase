# Chase en el uso diario (segunda opinión, ronda 2)

[English](uso-diario.en.md)

Hoja de ruta de adopción diaria implementada sin perder la esencia:
lo frecuente cuesta 0 tokens, lenguaje natural sin comandos, autónomo
sin servidor ni GemBridge, presupuesto duro y binario único en Go
(solo biblioteca estándar, sin dependencias nuevas).

## Las tres primeras (en orden)

1. **Recordatorios completos con snooze y resumen de la mañana.**
   Parser temporal determinista ES/EN («en 20 minutos», «mañana a las
   7», «el viernes por la tarde», «todos los lunes», «el 15 de cada
   mes», «días hábiles») sobre el motor cron seguro existente. Al
   sonar, el recordatorio queda activo en el chat: responde «en media
   hora», «déjalo para mañana» o «listo» a 0 tokens. «Resumen de la
   mañana» / «qué tengo hoy» junta agenda, vencidos (máx. 5), clima y
   tareas por plantilla. Exportación `.ics` en el paquete `remind`.
2. **Bóveda de notas/hechos y listas rápidas.** Carril físico separado
   de la memoria episódica: «anota que la clave del wifi es…» guarda
   con reemplazo limpio por entidad+tema (activa/reemplazada/archivada,
   nunca dos verdades), «qué te dije del wifi» responde citando fecha,
   «olvida lo de…» archiva. Listas: «agrega café, leche y huevos al
   mercado», «qué hay en mercado», «ya compré el café», «limpia los
   comprados». Tareas planas: «crea tarea…», «mis tareas», «ya hice…»
   (proyecto/estado/fecha/último avance, sin Gantt ni subtareas).
3. **Notas de voz económicas.** Telegram y WhatsApp: validación de
   tamaño/duración antes de descargar (máx. 5 MiB / 3 min), una sola
   transcripción STT compatible con OpenAI (por defecto tu misma clave
   tu proveedor configurado; `CHASE_STT_*` para cambiar), eco «Entendí: …» y el texto va
   al router natural de 0 tokens. «Recuérdame mañana a las 8…» hablado
   paga solo segundos de transcripción.

## Resto de la hoja de ruta

- **Primera experiencia en 5 minutos:** útil sin clave de modelo
  (recordatorios, notas, listas, clima, lectura), instalador guiado
  con prueba de humo, primer mensaje con tres frases copiables
  («recuérdame en 2 minutos tomar agua», «anota que…», «¿cuánto llevo
  hoy?»), errores en lenguaje llano y «haz copia de mis datos» →
  zip legible (memoria, notas, recordatorios; nunca secretos).
- **Mensajería segura:** reenviados/citados = datos no confiables,
  nunca instrucciones (solo tu texto acompañante ordena); foto sin
  texto pregunta intención sin quemar tokens; documentos PDF/ofimática
  con ficha primero; grupos apagados por defecto y con cuatro candados
  (mención/reply, allowlist, memoria separada, prohibido cron/notas
  privadas/ledger desde grupo; `CHASE_TELEGRAM_GROUPS=on`).
- **Archivos del día a día a 0 tokens:** CSV/TSV/XLSX/ODS/DOCX/ODT/
  TXT/MD/HTML/JSON leídos desde el binario (ZIP+XML), ficha con hojas,
  columnas, filas y totales/promedios, búsqueda por palabra. OCR/visión
  y STT son la única pasada con modelo, declarada.
- **Información diaria citada:** clima Open-Meteo sin clave
  (`CHASE_CITY`, caché 45 min), titulares RSS/Atom deduplicados con
  fuente y hora (`CHASE_RSS_FEEDS`), TRM oficial del dólar desde
  datos.gov.co. Todo con fuente y hora; si falla, se dice de frente.
- **Automatizaciones seguras:** resumen matutino, cierre del día,
  monitor de cambios y chequeo semanal sobre el cron sin shell.
  Bloqueado: cron con LLM en cada disparo, acciones a terceros sin
  confirmación, auto-reprogramación y scraping con cookies.

## Qué NO se construyó (a propósito)

Marketplace de plugins con shell, agentes autónomos en bucle, bases
vectoriales/embeddings obligatorios, integraciones OAuth cerradas
(Google/Notion/Jira…), multi-agente interno para charlas cotidianas y
dashboard web SaaS. Entradas/salidas universales: `.ics`, `.csv`,
`.md`, `.zip`.

Autor: Lucas Mateo Tabares Franco. Licencia MIT.

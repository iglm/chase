# Mejoras 1–50 (audio, visión, campo, memoria, automatización)

Paquetes nuevos, solo stdlib, 0 tokens, sin red ni modelo. Cada paquete
declara en su cabecera qué parte de cada idea cubre y qué queda fuera
(motor STT/TTS, clasificador entrenado, dron, radio LoRa).

- `internal/tramo150audio`: procedencia/intención de nota de voz,
  elección whisper por RAM + verificación SHA-256, troceo TTS, actas
  extractivas con marca de tiempo, rasgos de sonido, normalizar/recortar
  silencio, SRT/VTT, redacción de datos dictados.
- `internal/tramo150vision`: medición de hoja + fotos faltantes, conteo
  asistido con corrección del usuario, extracción de facturas/capturas
  desde texto OCR marcando lo dudoso, NPK de etiqueta, binarizado Otsu,
  informe de video, área de croquis con escala confirmada, cobertura
  verde antes/después, biblioteca visual por dHash.
- `internal/tramo150campo`: dictado estructurado, manifiesto de mapa
  offline verificable, GPX/KML, geocercas con tiempo por lote, clima
  local (grados-día, mojado foliar), cola LoRa store-and-forward,
  calibración de sensores, riego por umbral explicado, grilla de vuelo,
  presupuesto de energía, sincronización con conflictos visibles.
- `internal/tramo150memoria`: índice de libros con cita, evidencia o
  abstención («no consta»), memoria con procedencia/caducidad/reemplazo,
  cuadernos, relevo cifrado AES-GCM, preferencias con olvido real
  (tombstone), repaso espaciado, auditor de contradicciones por DOI,
  grafo con evidencia, cierre del día extractivo.
- `internal/tramo150auto`: cola anti-olvido con presupuesto, DAG
  reanudable validado, árbitro de evidencia, disparadores por evento
  una-sola-vez, programador de campo (señal/batería), conectores
  declarativos con simulación, especialistas con frenos, relevo firmado,
  auditor frío y detector de rutinas.

Bloqueos declarados: wake word (7, modelo acústico + hardware) y LoRa
(25, banda/potencia legal en Colombia + hardware). Whisper (2), TTS (4),
sonidos (6) y dron (28) tienen núcleo determinista; falta motor/hardware.

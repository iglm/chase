# Chase v0.9.0 — versión estable

[Español](version-0.9.0.md) · [English](version-0.9.0.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Chase v0.9.0 consolida tres tandas en una versión estable, sin
perder su norte: capaz y económico por sí solo, sin servidor ni
GemBridge obligatorios, lo frecuente a 0 tokens, presupuesto duro y
lenguaje natural sin comandos que aprender. El preset de entonces era un
proveedor compatible (hoy el recomendado es OpenRouter); la API de Google con tier gratis oficial es solo opción de
compatibilidad y respaldo.

## Novedades

- **Encadenamiento multi-paso a 0 tokens**
  ([encadenamiento-multi-paso.md](encadenamiento-multi-paso.md)):
  los problemas serios que antes salían 0/25 sin modelo —finanzas,
  regresión/estadística y dosis/café— se resuelven ahora en el
  binario, sin modelo y sin red, con pasos numerados, fórmula con
  números sustituidos y línea de verificación por el camino
  inverso. Resultado medido: 25/25 a 0 tokens.
- **Memoria semántica local y primera carpeta en 2 minutos**
  ([memoria-semantica-primera-carpeta.md](memoria-semantica-primera-carpeta.md)):
  «mi primera carpeta es ~/Libros» indexa recursivo con dedup
  SHA-256 y «busca abonado en mi carpeta» responde con citas por
  archivo y página/capítulo/hoja. La búsqueda híbrida fusiona BM25
  con semántica local ES/EN (vectores int8 de 128 dimensiones,
  sidecar persistente con huella SHA-256) mediante RRF: nada sale
  de la máquina y cuesta 0 tokens.
- **Medición real de ahorro de 14 días**
  ([medicion-ahorro.md](medicion-ahorro.md)): el ledger local
  separa gasto medido del proveedor, turnos respondidos y ahorro
  evitado estimado con su línea base declarada. Se pide en lenguaje
  natural («informe de ahorro de 14 días»), con botón en el APK o
  `chase -usage-days 14`. Una ventana parcial nunca se disfraza de
  14 días y el dinero solo aparece con precios configurados por el
  dueño.
- **Voz y OCR nativos en Android**
  ([voz-ocr-android.md](voz-ocr-android.md)): dictado con el
  reconocedor del sistema, lectura en voz alta local y OCR
  Tesseract 5 en español en el teléfono, con confirmación del dueño
  antes de cualquier acción. En esta versión estable el payload OCR
  va empaquetado en el APK: el workflow de release lo descarga de
  las coordenadas fijadas y verifica su SHA-256 antes de compilar
  (ver `android/vendor/README.md`); nunca se descarga en ejecución
  y la foto nunca sale del teléfono por defecto. Límites honestos:
  lee bien español impreso en foto nítida y derecha; rinde mal con
  letra a mano, borroso, brillo o recibos torcidos, y tarda
  segundos. La calidad e idioma del dictado offline dependen del
  teléfono y del fabricante.

## Instalación y actualización

Descarga el paquete de tu sistema o `Chase.apk` desde
[Releases](https://github.com/iglm/chase/releases/tag/v0.9.0), o usa
el instalador por terminal de [instalacion.md](instalacion.md).

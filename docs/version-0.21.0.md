# Chase 0.21.0 — desktop de verdad, precios a la vista y foto de Chase

[Español](version-0.21.0.md) · [English](version-0.21.0.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Versión estable consolidada: todo lo acumulado desde 0.20.1 llega
ahora por `/update` y en los instaladores/APK de Releases.

- **`/model` muestra precios:** cada modelo de tu API con su precio
  tal como lo lista el proveedor (por 1M de tokens y caché cuando
  existe), y `/model baratos` ordena del más barato al más caro
  para elegir con el bolsillo a la vista. Sin precio publicado, lo
  dice en claro; nunca inventa cifras.
- **Chase Desktop realmente funcional:** resumen vivo (notas,
  tokens del día contra tu límite, modelo listo), inspector,
  explorador de notas del cerebro con lector, paleta de comandos
  `Ctrl+K`, adjuntos arrastrando archivos, plantillas, mensajes
  con Markdown rico, escuchar, editar/reenviar, regenerar,
  exportar chat a Markdown, fijar chats y ajustes. Botones y
  paneles reales, todo local en 127.0.0.1 y sin red externa.
- **Foto grande y colorida de Chase** en desktop y terminal en
  color verdadero; murió la carita ASCII. **Icono bonito en
  Windows:** `chase.exe` lleva la misma huellita de la APK.
- **Gráficos estadísticos locales a 0 tokens** en lenguaje
  natural: barras, líneas, histograma, torta y dispersión con
  tendencia y correlación, desde datos dictados o CSV, guardados
  como SVG con resumen estadístico.
- **Blindaje y herramientas locales (Fase A/B) a 0 tokens:**
  índice incremental de memoria, estimador/reparador/caché para
  modelos pequeños, bóveda y respaldo cifrados AES-256-GCM,
  `doctor`, detector de deriva de columnas en Excel, cortafuegos
  de privacidad, y herramientas de datos, duplicados, libro
  mayor, auditoría de docs, GPS de fotos y monitor de URLs.
  Di «herramientas locales» para ver el catálogo.
- **Modelos pequeños probados de verdad:** 6 modelos reales
  (0.5B–3B) con contexto de 2048 y tabla RAM/resultados en la
  guía offline; extracción de líneas relevantes a 0 tokens para
  que el contexto pequeño no sea la limitante.
- **Trading opcional más completo:** órdenes OCO en Binance Spot
  (pareja protectora SL/TP) con guardarraíles intactos: solo
  lectura y paper por defecto, retiros bloqueados siempre.
- **`/update` robusto:** valida SHA-256 con la línea exacta de
  `SHA256SUMS.txt` y ya no muere si la carpeta de instalación es
  de solo lectura; deja el binario verificado preparado y explica
  el arreglo en lenguaje claro.

Instaladores y APK actualizados en
[Releases](https://github.com/iglm/chase/releases); ya instalado,
escribe `/update` y Chase sube solo a 0.21.0 con este informe.

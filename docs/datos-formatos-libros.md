# Datos, formatos y libros pesados

[English](datos-formatos-libros.en.md)

Chase analiza localmente a 0 tokens: `internal/datatable` (CSV/TSV/JSON, números colombianos, agrupar/pivotar/cruzar con huérfanos, estadística IQR, correlación con advertencia), `internal/convert` (CSV/TSV/JSON/MD/HTML y DOCX/ODT/EPUB a MD/TXT con acta SHA-256 y pérdidas declaradas), `internal/bookread` (EPUB/PDF/MD/TXT/DOCX/ODT, índice persistente por SHA-256, BM25 con citas por capítulo/página, escaneado declarado) e `internal/chartsvg` (barras/líneas/histograma SVG).

Ejemplos: «suma kilos por vereda en fincas.csv», «convierte fincas.csv a json», «busca fertilización en libro.epub».

Seguridad: anti zip-bomb/XXE, anti inyección de fórmulas, límites duros, original intacto. Límites honestos: sin OCR ni macros; PDF escaneado se declara; conversión visual Office compleja no se promete.

## Biblioteca tipo NotebookLM local
«Lee la carpeta /ruta» indexa recursivamente PDF/EPUB/DOCX/ODT/MD/TXT/CSV/XLSX, deduplica por SHA-256, guarda índice incremental y busca BM25 multi-documento con citas. En Android la carpeta se elige con SAF/Compartir; en Termux/servidor ruta directa. Repos hermanitos fundidos: lectura-web-universal, muse-xkit/facebook companion, turbovec idea semántica local y cerebro Muse por fragmentos.

Memoria semántica híbrida (sinónimos que BM25 no ve, sidecar int8 reutilizable) y onboarding de primera carpeta en 2 minutos sin comandos: [memoria-semantica-primera-carpeta.md](memoria-semantica-primera-carpeta.md).

## Carpeta de solo lectura (v0.10.2)

Si la carpeta no se puede escribir (por ejemplo el cerebro del servidor bajo `ProtectSystem=strict`), Chase ya no falla: el índice y la memoria semántica se guardan fuera de la carpeta, en su carpeta de estado (`CHASE_LIBRARY_INDEX_DIR`, `/var/lib/chase/library-index` en el servidor, o la caché del usuario), y la respuesta declara dónde quedaron. La segunda vez se reutilizan desde ahí.

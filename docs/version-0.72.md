# Chase 0.72

Fecha: 2026-12-26

- **Suite ofimática real adjunta en Go puro (0 tokens)**:
  - `crear_pdf`: PDF A4 con encabezados, viñetas, tablas, saltos de página, pie `Página X de Y` y directiva `GRAFICO:` embebida como JPEG desde `internal/graficos`.
  - `crear_word`: documentos Word `.docx` reales desde Markdown sencillo.
  - `crear_pptx`: presentaciones PowerPoint `.pptx` 16:9 reales.
- **Confiabilidad y recursos**:
  - Test anti falsa negativa (`TestNoFalseRefusalOfficeToolsExposed`).
  - Limpieza automática TTL (7 días) de `<Cerebro>/salidas` (`salidas_gc.go`).
  - Persistencia local RAG con `semsearch.LocalStore` (`rag-store.jsonl`, escritura atómica `0600`).
  - `AdaptiveBatchWorkers(ramMiB, cpus)` para adaptar concurrencia a equipos modestos vs capaces.
  - Constantes de seguridad PDF alineadas (`internal/documentos/pdf/limits_unify.go`).
- **Hoja de ruta**: 105 mejoras priorizadas en [100-mejoras-proxima-generacion.md](100-mejoras-proxima-generacion.md).

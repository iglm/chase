# Chase 0.72

Date: 2026-12-26

- **Real pure-Go attached office suite (0 tokens)**:
  - `crear_pdf`: A4 PDFs with headings, bullets, tables, page breaks, `Página X de Y` footer, and `GRAFICO:` embedded JPEG charts from `internal/graficos`.
  - `crear_word`: real `.docx` Word documents from simple Markdown.
  - `crear_pptx`: real 16:9 `.pptx` PowerPoint presentations.
- **Reliability and resources**:
  - No-false-refusal regression test (`TestNoFalseRefusalOfficeToolsExposed`).
  - Automatic 7-day TTL cleanup for `<Cerebro>/salidas` (`salidas_gc.go`).
  - Persistent local RAG via `semsearch.LocalStore` (`rag-store.jsonl`, atomic `0600` writes).
  - `AdaptiveBatchWorkers(ramMiB, cpus)` scaling worker pools to humble vs capable hosts.
  - Aligned PDF safety constants (`internal/documentos/pdf/limits_unify.go`).
- **Roadmap**: 105 prioritized improvements in [100-mejoras-proxima-generacion.md](100-mejoras-proxima-generacion.md).

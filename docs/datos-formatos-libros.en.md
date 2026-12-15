# Data, formats and heavy books

[Español](datos-formatos-libros.md)

Chase analyzes locally at 0 tokens: `internal/datatable` (CSV/TSV/JSON, Colombian numbers, group/pivot/join with orphans, IQR statistics, correlation with warning), `internal/convert` (CSV/TSV/JSON/MD/HTML and DOCX/ODT/EPUB to MD/TXT with SHA-256 loss report), `internal/bookread` (EPUB/PDF/MD/TXT/DOCX/ODT, persistent SHA-256 index, BM25 with chapter/page citations, scanned declared) and `internal/chartsvg` (SVG bars/lines/histogram).

Examples: "suma kilos por vereda en fincas.csv", "convierte fincas.csv a json", "busca fertilización en libro.epub".

Security: anti zip-bomb/XXE, anti formula injection, hard limits, original untouched. Honest limits: no OCR or macros; scanned PDF is declared; complex visual Office conversion is not promised.

## Local NotebookLM-style library
"Lee la carpeta /path" recursively indexes PDF/EPUB/DOCX/ODT/MD/TXT/CSV/XLSX, dedupes by SHA-256, keeps an incremental index and searches multi-document BM25 with citations. On Android the folder is chosen via SAF/Share; on Termux/server direct path. Sibling repos merged: lectura-web-universal, muse-xkit/facebook companion, turbovec local semantic idea and Muse brain fragments.

Hybrid semantic memory (synonyms BM25 misses, reusable int8 sidecar) and 2-minute first-folder onboarding with no commands: [memoria-semantica-primera-carpeta.en.md](memoria-semantica-primera-carpeta.en.md).

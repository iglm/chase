# Local semantic memory and a 2-minute first folder

[Español](memoria-semantica-primera-carpeta.md)

Author: Lucas Mateo Tabares Franco · MIT License

## First folder, no commands

Nobody has to learn commands or slashes. The first useful experience
with a heavy folder of books is two plain sentences:

1. **Minute 1:** "my first folder is ~/Books" — Chase indexes the
   folder recursively (PDF, EPUB, DOCX, ODT, MD, TXT, CSV, XLSX, ODS,
   JSON, HTML), dedupes by SHA-256, declares broken files without
   blocking the rest, and answers with a summary plus example
   questions built from your documents' real titles.
2. **Minute 2:** "search fertilizer in my folder" — no path repeated:
   Chase remembers your folder (`.chase-mi-carpeta.json` in the
   cerebro, 0600, path only) and answers with citations by file and
   page/chapter/sheet, at 0 tokens.

Also: "how do i start" / "no commands" give the 2-minute guide;
"what is in my folder" repeats the summary; "forget my folder"
deletes only the memory, never your files or their index. Spanish
works the same: «mi primera carpeta es ~/Libros», «busca abonado en
mi carpeta». A generic question ("what is a folder") or a destructive
one ("delete the folder …") indexes **nothing**.

## Local semantic memory for heavy folders/books

BM25 is exact-word: "fertilizer" misses a chapter that only says
"nutrition". `Library.SearchHybrid` fuses the BM25 ranking with a
local semantic ranking (`internal/semsearch`: deterministic ES/EN
hashing with curated concept features — fertilizer = abonado =
fertilización = nutrition — and a light 6-letter stem) by
reciprocal-rank fusion (RRF), the blend measured in the author's
turbovec companion. No model download, no service, no tokens:
nothing leaves the machine.

Heavy-folder rules:

- **int8 vectors at 128 dimensions:** 128 bytes per chunk. 50,000
  chunks (a shelf of heavy books) cost ~6.4 MB, not the ~77 MB of
  float32 at 384 dimensions.
- **Persistent sidecar** `.chase-library-semantic.bin` next to the
  JSON index, 0600 and atomic, bound by a SHA-256 fingerprint of
  every chunk text plus the embedder version. A stale, corrupt or
  foreign sidecar is never trusted: it is rebuilt. Reopening the
  folder re-embeds nothing.
- **Lazy, batched building** on the first hybrid search, capped at
  75,000 embedded chunks; beyond that the rest stays BM25-searchable
  and the truncation is declared in `SemanticStats`, never silent.
- **Secret-looking chunks** (key/token/password) get a zero vector:
  BM25-searchable as today, never embedded into the sidecar.
- **An unchanged JSON index is not rewritten:** if the folder did
  not change, `Ensure` does not touch the multi-MB JSON or its mtime
  (`Report.SavedIndex` declares it); only a real content, path or
  error change saves.

## Honest limits

This is concept hashing, **not** a neural embedding: synonyms outside
the curated ES/EN table still rely on BM25, and a scanned PDF is
declared, never OCR'd. The JSON index still stores extracted text
(treat it like the documents) and loading it in a new process still
costs its size; what no longer repeats is re-embedding and rewriting.
Verification:
`go test ./internal/semsearch/ ./internal/library/ ./internal/agent/`
(synonym BM25 misses, sidecar reused/corrupt/stale, secret never
embedded, unchanged index not rewritten, full onboarding, and no
hijacking of generic/destructive sentences).

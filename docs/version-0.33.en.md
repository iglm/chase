# Chase 0.33 — Local tools strengthened

[Español](version-0.33.md) · [English](version-0.33.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Owner's order (2026-12-20): strengthen the local tools by documenting them far better, testing them and giving them a true upgrade.

- **Live inventory:** 128 entries in `Catalog()`, 120 master tools, 0 overlaps, 247 callable names, 156 aliases and 157 live examples; only 1 entry declares network use, the rest runs offline at 0 tokens.
- **Per-tool documentation:** [herramientas-catalogo.md](herramientas-catalogo.md) and [herramientas-catalogo.en.md](herramientas-catalogo.en.md), generated from the real catalog with `scripts/generar-catalogo-herramientas.go` and a `-check` gate (byte identity, counts, uniqueness, anchors and links). Each card: name, aliases, description, live examples, how to invoke it, inputs, honest output, preconditions and limits. In English the structure is translated and literal catalog text is labeled as such.
- **Adversarial battery:** 317 cases in `internal/tools/bateria_fortalecimiento_test.go`. It caught 3 real defects, fixed without weakening assertions: conversational mentions («háblame del interés compuesto», «suma de voluntades») are no longer hijacked; density/dose with negatives no longer silently drop the sign; formatting deeply nested JSON no longer amplifies output without bound (bounded with declared truncation). The missing-file error also no longer leaks the absolute root path.
- **Zero-token discovery upgrade:** «herramientas» returns a 17-line category overview; «ayuda sha256» or «¿cómo uso interés compuesto?» returns the card; «busca herramienta fertilizante» finds by topic; a near typo («ayuda calculadroa») suggests the right name without executing anything. Ordinary conversation is still not hijacked.
- Installers and ISO for 0.33 await the owner's word («no lo hagas aun»); server deployed on 0.33.

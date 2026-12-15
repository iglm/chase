# Chase 0.17.1 — Windows panic fix when opening `chase`

[Español](version-0.17.1.md)

- Fixed the `panic: slice bounds out of range [:-1]` in
  `sessionPath` when typing `chase` on Windows: the ledger path
  uses backslashes (`examples\cerebro\.ledger.jsonl`) and the
  code searched for `/` by hand. It now uses `filepath`, each
  system's native separator, with a regression test.
- No behavior change on Linux/macOS/Android: sessions still live
  next to the ledger, at 0 tokens.
- Update with `/update` or rerun your system's installer.

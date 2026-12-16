# Chase 0.19.4 — improvements report with real notes

[Español](version-0.19.4.md) · [English](version-0.19.4.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

- **Real improvements report**: `/update` builds the report first
  from the tag's version document (`docs/version-X.Y.Z.md`), not
  from the generic text the release body used to carry; release
  notes remain the fallback.
- **Releases with real notes**: the publish workflow uses
  `docs/version-X.Y.Z.md` as the release body, so the report
  Lucas sees on update is that version's own.
- Includes everything from 0.19.3: plain `/update` updates by
  itself, small improvements report, and the Shih Tzu face in
  code on startup, with Windows free of Access denied.

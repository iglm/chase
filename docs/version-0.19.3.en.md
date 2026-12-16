# Chase 0.19.3 — plain /update, improvements report, Shih Tzu face

[Español](version-0.19.3.md) · [English](version-0.19.3.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Lucas's orders (2026-12-15): "simply if I say /update it updates,
that's it", "on startup make the little Shih Tzu dog face in
code", and "when it updates show me what was updated or a small
improvements report".

- **Plain `/update` updates by itself**: no "/update aplicar"
  step (the old alias still works). "check for updates" only
  queries and reports.
- **Small improvements report on update**: title and bullets from
  the release notes; if the GitHub API answered 403, they come
  from the tag's `docs/version-X.Y.Z.md` document. It also shows
  when you are already current. It never blocks the update.
- **Shih Tzu face in code** when the terminal chat or desktop
  starts, topknot, long ears and beard, no images.
- **Windows without Access denied** (M-197 consolidation): the
  running executable is moved aside to a unique name with
  retries, and if Windows will not move it, the new version is
  staged and applies by itself when Chase exits.

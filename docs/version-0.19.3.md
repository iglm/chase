# Chase 0.19.3 — /update solo, informe de mejoras y carita Shih Tzu

[Español](version-0.19.3.md) · [English](version-0.19.3.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Órdenes de Lucas (2026-12-15): «simplemente si le digo /update se
actualiza y ya», «al iniciar en código se haga la carita de un
perrito Shih Tzu» y «al actualizar me muestre qué cosas se
actualizaron o un pequeño informe de las mejoras».

- **`/update` a secas se actualiza solo**: sin «/update aplicar»
  (el alias viejo sigue valiendo). «busca actualizaciones» solo
  consulta y avisa.
- **Informe pequeño de mejoras al actualizar**: título y viñetas
  de las notas de la release; si la API de GitHub dio 403, salen
  del documento `docs/version-X.Y.Z.md` del tag. También se
  muestra si ya estás al día. Nunca bloquea la actualización.
- **Carita Shih Tzu en código** al iniciar el chat en terminal y
  el desktop, con moño, orejas largas y barba, sin imágenes.
- **Windows sin Access denied** (consolidación M-197): el
  ejecutable en uso se aparta a nombre único con reintentos, y si
  Windows no lo deja mover, la versión nueva queda preparada y se
  aplica sola al salir de Chase.

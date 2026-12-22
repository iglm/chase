# Chase 0.52 — explorador seguro de archivos

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Patrones de la auditoría RustyFiles del 2026-12-22 reimplementados en Go, solo biblioteca estándar, en `internal/archivos`, con subcomando `chase archivos`.

- `chase archivos listar <carpeta> [desde] [limite]`: enumeración paginada cancelable, sin seguir enlaces.
- `chase archivos previa <archivo> [bytes]`: vista previa acotada con hash y truncamiento declarado.
- `chase archivos archivo <zip|tar|tar.gz>`: listado de solo lectura con defensas contra rutas que escapan, enlaces y bombas.
- `chase archivos buscar <raiz> <texto>`: búsqueda por nombre con cobertura declarada.
- `chase archivos copiar|mover <origen> <destino> [--sobrescribir]`: plan, conflicto, recibo y hash; no sobrescribe por defecto.
- `chase archivos cuarentena <archivo> <dir>` y `restaurar <ruta>`: borrado reversible con manifiesto.
- Renombrado masivo con vista previa y deshacer en la API del paquete.

No se copia Rust/GPUI, no se activa Ferry y no se ejecuta ningún archivo. ChaseOS recibe esta capacidad en su siguiente pasada de pin e ISO.

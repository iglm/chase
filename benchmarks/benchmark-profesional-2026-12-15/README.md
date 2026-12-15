# Benchmark profesional Chase 2026-12-15 / Professional benchmark

Informe / Report: `../../docs/benchmark-profesional.md` · `../../docs/benchmark-profesional.en.md`

65 tareas con prompt exacto y verdad de terreno en `tareas*.json`:
20 ejecutables complejas offline, 25 matemáticas/financieras/cafeteras serias
multi-paso y 20 de datos/carpeta/PDF/libro/inyección/negación.

```bash
go build -o /tmp/chase ./cmd/chase
CHASE_BIN=/tmp/chase python3 correr_benchmark.py --repeticiones 3
python3 modelo-economico.py --verificar
```

Sin red (`unshare -rn`), sin claves (`env -i`), sin secretos.

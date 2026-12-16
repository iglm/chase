# internal/research — investigación científica local, 0 tokens

Núcleo determinista de investigación de Chase. Solo biblioteca estándar de Go,
sin dependencias de otros paquetes de Chase, sin modelo y **sin red por
defecto**: locales primero. No lee ningún cerebro privado ni memoria; guarda
solo estado de investigación (plan, fuentes, veredictos) en archivos 0600 que
el llamador elige.

## Qué hace

- **Evidencia etiquetada** (`research.go`): etiquetas `[directa]`,
  `[extrapolación]`, `[por verificar]`, `[preprint]`, `[opinión]`,
  `[cautela]`; fuerza de fuente ordenada (metaanálisis → … → opinión).
  La opinión es contexto, nunca evidencia, y ni ella ni un preprint
  sostienen solos una dosis o recomendación. Fuente sin fecha de consulta
  se trata como no leída.
- **Verificación de citas** (`citation.go`): normaliza DOI (prefijos
  `doi:`/`doi.org/` fuera, minúsculas) y compara la cita del borrador contra
  el registro real (Crossref/editorial/índice regional): DOI, título
  (similitud ≥ 0,80), primer autor, número de autores, año, revista,
  volumen y páginas. Veredictos: `verificada`, `discrepancia`,
  `no_localizada` († con motivo), `no_verificable`. `Bibliography` deja
  entrar solo verificadas y devuelve las excluidas con su motivo: nada se
  descarta en silencio.
- **Retractación DOI con caché** (`retraction.go`): caché JSON local
  (0600, escritura atómica, TTL 30 días, poda). `Check` responde de caché
  si está fresca (0 red); sin red devuelve el veredicto vencido marcado
  `Stale` o un `desconocido` honesto, jamás un «limpio» inventado. La
  única ruta de red es `CrossrefFetcher`, construido explícitamente por el
  llamador: lee avisos `update-to` (retractación > preocupación >
  corrección) y relaciones `is-retracted-by`/`is-corrected-by`; 404 =
  `no_localizado`.
- **Plan con presupuesto, checkpoint y puerta de citas** (`plan.go`):
  pregunta exacta + criterio de decisión antes de buscar; 3–5 frentes no
  solapados; presupuesto cerrado por frente (defecto 10 búsquedas, rango
  de la casa 8–12) y **0 tokens por defecto** — `SpendTokens` cierra en
  falso hasta que el llamador suba el tope a propósito. Bitácora con
  carril, cadena exacta, resultados/seleccionados y consecuencia
  obligatoria de cada «no encontrado»; saturación tras 2 pasadas sin
  primarias nuevas; frente atascado se cancela con motivo y los demás
  siguen. `SaveCheckpoint`/`LoadCheckpoint` reanudan sin perder estado.
  `Gate` es la puerta de ensamblaje: bloquea el cierre si una afirmación
  de carga (recomendación/dosis/conclusión) va `[por verificar]`, sin
  triangulación (≥2 orígenes independientes), con cita no verificada, con
  DOI retractado/no localizado/en preocupación/sin chequeo, o si faltan
  las listas de conflictos y huecos.

## Uso mínimo

```go
plan := research.NewPlan("inv-1", "¿La dosis X sirve en café de Sevilla?",
    "Si no hay efecto directo, no se recomienda.",
    []research.Front{{ID: "colombia", Question: "Evidencia colombiana"},
        {ID: "mundial", Question: "Evidencia mundial"}},
    research.DefaultBudget()) // 10 búsquedas/frente, 0 tokens

cache := research.NewCache("retractions.json")
res, _ := cache.Check(ctx, "10.1234/abc", nil) // offline: caché o desconocido
// Con red explícita: cache.Check(ctx, doi, research.CrossrefFetcher{})

gate := research.Gate(checkpoint) // gate.Pass, gate.Blockers, gate.Warnings
```

## Tests

```bash
go test ./internal/research/...
go vet ./internal/research/...
```

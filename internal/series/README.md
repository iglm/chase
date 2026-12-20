# series — series de tiempo en Go (solo stdlib, sin cgo)

Paquete propio de la oleada 1 de ciencia de datos para Chase. Paquete `github.com/iglm/chase/internal/series` (sin go.mod propio), sin dependencias
externas: solo `fmt`, `math`, `sort` y `time` de la biblioteca estándar.

## Capacidades

| Capacidad | API |
|---|---|
| Serie con fechas (ordenada, sin duplicados ni NaN/Inf) | `New([]Point)`, `Series.Len/Values/Times` |
| Remuestreo diario/semanal/mensual con agregación | `Resample(Frequency, Aggregation)` — media, suma, mín, máx, primero, último, conteo; semana desde el lunes |
| Media móvil simple | `MovingAverage(ventana)` (trailing) |
| Media móvil exponencial | `ExponentialMovingAverage(alpha)`, `ExponentialMovingAverageSpan(span)` |
| Tendencia lineal (OLS, x = días transcurridos) | `LinearTrend()` → pendiente/día, intercepto, R², desviación residual |
| Descomposición estacional simple | `SeasonalIndices(ByMonth\|ByWeekday)`, `Decompose(...)` multiplicativa: valor ≈ tendencia × índice + residuo |
| Pronóstico lineal con intervalo | `ForecastLinear(pasos, frecuencia, z)` — intervalo de predicción OLS |
| Detección de huecos y relleno declarado | `Gaps(frecuencia)`, `FillGaps(frecuencia, método)` → serie + fechas imputadas |
| Variación porcentual periodo a periodo | `PctChange(rezago)` en % |

## Convenciones declaradas

- El remuestreo solo emite periodos con datos; nunca inventa periodos
  vacíos. Los huecos se ven con `Gaps` y se rellenan solo si se pide.
- `FillGaps` devuelve la lista exacta de fechas imputadas (`Filled`):
  ningún relleno es silencioso. Métodos: cero, forward, backward, media
  y lineal en el tiempo. Exige un punto por periodo (remuestrear antes
  si hay varios, para que la agregación sea explícita).
- La tendencia usa días transcurridos desde el primer punto, no el
  índice, así el espaciamiento irregular no se finge regular.
- `PctChange` omite los puntos con base cero (variación indefinida).
- Índices estacionales: media del grupo / media global; los grupos sin
  datos no aparecen en el mapa.

## Pruebas y paridad

Fixtures sintéticos: precio de café diario (60 días desde 2024-01-01) y
lluvia mensual (24 meses desde 2022-01). El oráculo (no embarcado) recalcula las
mismas operaciones solo con la biblioteca estándar de Python y escribe
`testdata/paridad.json` (39 métricas); `TestParidadOraculoPython` exige
coincidencia dentro de 1e-9 relativo e imprime el conteo en el log
(`paridad oráculo Python stdlib: 39/39 métricas coinciden`, visible con
`go test -v`). La prueba lee el JSON ya generado: no ejecuta Python.

```sh
# el oráculo Python no se embarca; su salida es testdata/paridad.json
go vet ./...
CGO_ENABLED=0 go test ./... -count=1
```

## Ejemplo

```go
s, _ := series.New([]series.Point{
    {Time: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), Value: 1500},
    // ...
})
semanal, _ := s.Resample(series.Weekly, series.AggMean)
pron, _ := s.ForecastLinear(7, series.Daily, 1.96)
_ = semanal
_ = pron // pron[i].Value con pron[i].Lower/Upper
```

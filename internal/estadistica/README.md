# estadistica

Paquete Go propio de estadística para Chase (oleada 1, ciencia de datos).
Solo biblioteca estándar, sin cgo. Paquete `github.com/iglm/chase/internal/estadistica` (sin go.mod propio).

## API

- Descriptiva: `Media`, `Mediana`, `Moda`, `Percentil` (interpolación
  lineal tipo 7), `Cuartiles`, `RangoIntercuartilico`,
  `VarianzaMuestral`/`VarianzaPoblacional` (alias `Varianza` = muestral),
  `DesviacionMuestral`/`DesviacionPoblacional`, `Asimetria` (G1 ajustado
  de Fisher-Pearson), `Describir` → `Resumen`.
- Asociación: `CovarianzaMuestral`, `CorrelacionPearson`,
  `CorrelacionSpearman` (rangos promedio ante empates).
- Regresión OLS: `RegresionLinealSimple(x, y)`,
  `RegresionLinealMultiple(X, y)` (filas = observaciones, intercepto
  añadido) y `RegresionLinealMultipleConOpciones` (`SinIntercepto`,
  `Nombres`). Resuelve las ecuaciones normales por Gauss-Jordan con
  pivoteo parcial. `ResultadoRegresion` trae coeficientes, errores
  estándar, t, p bilaterales, IC 95 %, R², R² ajustado, F y Prob(F),
  sigma, predichos y residuos; `Informe()` lo imprime estilo statsmodels.
- Pruebas: `PruebaTUnaMuestra`, `PruebaTDosMuestras` (Student agrupada o
  Welch), `PruebaTPareada`, `ANOVAUnFactor`, `ChiCuadradoIndependencia`
  (sin corrección de Yates), `IntervaloConfianzaMedia` (t) e
  `IntervaloConfianzaMediaSigma` (z).
- Distribuciones propias vía beta/gamma incompletas regularizadas
  (`BetaIncompletaRegularizada`, `GammaIncompletaRegularizadaP/Q`):
  `CDFNormal`/`CuantilNormal`, `CDFT`/`CuantilT`/`ValorPBilateralT`,
  `CDFF`/`SupervivenciaF`/`CuantilF`,
  `CDFChiCuadrado`/`SupervivenciaChiCuadrado`/`CuantilChiCuadrado`.

Errores centinela: `ErrVacio`, `ErrLongitudes`, `ErrInsuficiente`,
`ErrSingular`, `ErrParametro` (comparables con `errors.Is`).

## Pruebas y paridad

```sh
go vet ./...
go test ./... -count=1
# el oráculo Python no se embarca; su salida es testdata/fixtures.json
```

El oráculo (no embarcado) usa solo `statistics`/`math` de la
biblioteca estándar de Python sobre datos sintéticos; `TestParidadPython`
exige conteo idéntico y compara cada valor dentro de la tolerancia
declarada en el fixture (relativa 1e-9, absoluta 1e-12): **109/109**.
Además hay pruebas contra valores clásicos de tablas t/F/chi-cuadrado y
casos conocidos (regresión perfecta, colinealidad, chi-cuadrado 2×2).

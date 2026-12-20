# graficos

Paquete Go propio (solo biblioteca estándar, sin cgo) de gráficos para
Chase, oleada 1 de ciencia de datos. No depende de ningún paquete externo.

## Capacidades

- **SVG** (texto, determinista byte a byte): barras agrupadas, líneas,
  dispersión con recta de regresión opcional por serie, histograma y
  diagrama de caja (boxplot de Tukey con atípicos).
- **PNG** rasterizado propio con `image/draw` de la stdlib y una fuente
  bitmap 3×5 propia: barras, líneas y dispersión con regresión.
- Ejes con marcas «bonitas» (pasos 1/2/5×10^k), rejilla, título,
  etiquetas de ejes, leyenda y paleta accesible Okabe–Ito, apta para
  daltonismo. El SVG lleva `role="img"`, `<title>` y `<desc>`.
- Salida determinista: misma entrada, mismos bytes (sin marcas de
  tiempo, sin iteración de mapas en la salida, formato numérico fijo).

## Uso

```go
svg, err := graficos.BarrasSVG(
    []string{"Ene", "Feb", "Mar"},
    []graficos.Serie{{Nombre: "Cosecha", Valores: []float64{12, 19, 15}}},
    graficos.Opciones{Titulo: "Cosecha", EjeY: "kg"},
)
png, err := graficos.DispersionPNG(
    []graficos.SerieXY{{Nombre: "Lote A", Puntos: []graficos.Punto{{X: 1, Y: 2}, {X: 2, Y: 4}}}},
    true, // recta de regresión
    graficos.Opciones{Titulo: "Dispersión"},
)
```

## Núcleo numérico exportado

`EscalaLineal`, `TicksBonitos`, `BinsHistograma`, `Cuartiles`
(interpolación lineal tipo 7), `ResumenCaja` y `RegresionLineal`,
verificados contra un oráculo en Python stdlib (no embarcado; su salida es `testdata/paridad.json`)
sobre los mismos datos sintéticos (`testdata/datos.json`).
`TestParidadPython` lee la fixture de paridad, sin ejecutar Python; solo en
prueba; si no hay Python en el PATH se salta limpiamente (`t.Skip`) y
el resto de la suite corre igual. El código de producción nunca invoca
Python.

## Pruebas

```sh
go vet ./...
go test ./...
```

## Integración 0.28

Topes de entrada: dimensiones máximas 2400×1800, 12 series, 2000
puntos por serie, 500 categorías, 60 grupos/porciones. La torta
del retirado `internal/chartsvg` vive ahora en `TortaSVG`, y
`chartAnswer` usa este único motor. El oráculo Python no se
embarca; su salida es `testdata/paridad.json` (34/34).

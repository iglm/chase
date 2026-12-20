# geo — capacidad geoespacial de finca (oleada 1, ciencia de datos)

Paquete Go propio, **solo biblioteca estándar, sin cgo**, para medir lotes
y mapear suelos en la finca. Paquete `github.com/iglm/chase/internal/geo` (sin go.mod propio).
Coordenadas en grados decimales (WGS84); distancias en metros, áreas en
hectáreas, rumbos en grados desde el norte verdadero.

## Qué hace

| Área | API |
|---|---|
| Distancia y rumbo | `HaversineM`, `BearingDeg`, `Destination`, `TrackLengthM` |
| Polígonos | `AreaSphericalHa` (esférica, Chamberlain–Duquette), `AreaPlanarHa` (proyección equirectangular local + shoelace), `PerimeterM`, `Centroid`, `PointInPolygon` (borde = dentro), `Bounds`, `Summarize` |
| GPX 1.1 | `ReadGPX` / `WriteGPX`: waypoints, tracks (rutas se leen como tracks); los polígonos se escriben como track cerrado porque GPX no tiene elemento polígono |
| KML 2.2 | `ReadKML` / `WriteKML`: Point, LineString y Polygon (con carpetas anidadas al leer); los tres tipos hacen ida y vuelta |
| Suelos (IDW) | `IDW` (potencia configurable, muestra exacta gana), `IDWGrid` sobre una grilla regular, `WriteGridCSV` (`lat,lon,value`), `WriteGridSVG` (mapa de calor simple con leyenda min/max) |

El modelo común de intercambio es `Document{Name, Waypoints, Tracks,
Polygons}`. Los anillos aceptan el punto de cierre repetido o no.
Limitación declarada: anillos que cruzan el antimeridiano no se soportan
(escala de finca); la proyección plana es precisa a escala de pocos km.

## Pruebas y paridad

```sh
go vet ./...
go test ./...          # fixtures sintéticos de un lote de café (~1 ha)
# el oráculo Python no se embarca; su salida es testdata/oracle.json
```

La paridad se verifica contra un oráculo independiente en Python con solo
`math` (`scripts/oracle.py`): distancia, rumbos, perímetro, áreas esférica
y plana, centroide e IDW (potencias 1 y 2) coinciden con tolerancia
relativa 1e-9 en `TestOracleParity`.

Fixtures en `testdata/`: `lote_cafe.gpx`, `lote_cafe.kml`,
`muestras_suelo.csv` (pH sintético) y `oracle.json`.

## Integración 0.28

Endurecido como el retirado `internal/fieldgeo`: `ReadGPX`/`ReadKML`
rechazan DOCTYPE/entidades (anti-XXE) y acotan la entrada a
`MaxInputBytes` (32 MiB); los huecos KML (`innerBoundaryIs`) se
restan en `Summarize`, los segmentos GPX se conservan en
`Track.Segments` (distancia y desnivel por segmento, sin salto) y
`ElevationGain`/`CheckPath` migraron aquí. `internal/office/geo.go`
queda como lector streaming de memoria acotada para documentos
grandes. El oráculo Python no se embarca; su salida es
`testdata/oracle.json`.

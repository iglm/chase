# Chase 0.28 — Ciencia de datos local (oleada 1)

Autorización del dueño (2026-12-20): compilar y probar en local,
integrar la oleada 1 de ciencia de datos, publicar versión nueva
y desplegarla. Esta nota cubre la integración; la publicación y
el despliegue van después, con el commit de esta versión.

## Qué entró

- **`internal/estadistica`** (nuevo, entero): descriptiva,
  correlaciones, distribuciones normal/t/F/chi-cuadrado,
  prueba t de una muestra, dos muestras (Student y Welch) y
  pareada, ANOVA de un factor, chi-cuadrado de independencia,
  intervalos de confianza y regresión lineal simple y múltiple
  con errores estándar, t, p bilaterales e IC 95 %. La regresión
  OLS vive aquí; `internal/regresion` sigue siendo la lista de
  casos de regresión de comportamiento, sin tocar.
- **`internal/series`** (nuevo, entero): series con fechas,
  remuestreo diario/semanal/mensual, medias móviles, tendencia
  lineal, índices estacionales, descomposición, huecos con
  relleno declarado y pronóstico lineal con intervalo.
- **`internal/geo`** (nuevo, endurecido como fieldgeo): puerta
  anti-XXE (rechazo de DOCTYPE/entidades) y tope de 32 MiB en
  GPX/KML, huecos KML (`innerBoundaryIs`) restados del área,
  segmentos GPX conservados para no saltar entre segmentos,
  histéresis de desnivel y `CheckPath` migrados de fieldgeo.
  `internal/fieldgeo` se retira; `internal/office/geo.go` queda
  como lector streaming de memoria acotada para documentos
  grandes, declarado distinto. IDW de suelos con mapa SVG y
  grilla CSV adjuntos.
- **`internal/graficos`** (nuevo): barras agrupadas, líneas,
  dispersión con regresión, histograma, caja de Tukey (SVG) y
  barras/líneas/dispersión PNG, con topes de dimensiones
  (2400×1800), series, puntos y categorías. La torta de
  `internal/chartsvg` migró a `graficos.TortaSVG` y chartsvg se
  retira: `chartAnswer` usa un solo motor.
- **Tabla sin duplicar**: `internal/datatable` ya era el motor
  de tablas completo (CSV/TSV/JSON con números colombianos,
  filtro/agrupar/pivotar/cruzar, describir, correlación,
  límites). De `tabla` solo se portó lo que faltaba, adaptado a
  `Value`/`KindNull`: `ContarFaltantes`, `TieneFaltantes`,
  `Rellenar`, `RellenarConMedia`, `DescartarFaltantes` y
  `DescribirColumnas`. El resto de tabla se descarta por
  duplicado, declarado aquí.
- Sin `go.mod` propios: todo vive en el módulo
  `github.com/iglm/chase`. Los oráculos Python no se embarcan;
  sus salidas quedan como fixtures de paridad en `testdata/`
  (estadistica 109/109, series 39/39, geo contra oracle.json,
  graficos 34/34).

## Cableado (modelo primero, local ejecuta)

- Cinco herramientas descubribles del modelo, arg `consulta`:
  `analizar_tabla`, `prueba_estadistica`, `serie_tiempo`,
  `geo_finca`, `graficar_datos`, descritas en
  `descubrir_herramientas` y con cláusula corta en el hint del
  catálogo sin pasar el tope de candidatas. Observación resumen
  acotada a 6000 runas; PNG/SVG/CSV salen como adjuntos.
- Respaldo determinista estrecho en `herramientas_locales` y en
  `answerInner` junto a `chartAnswer`, detrás de
  `templateAllowed`, nunca en el fast-path ni antes de
  modelo-primero: solo reclama verbo explícito con datos
  completos; si faltan datos, no reclama y conversa el modelo.
- Entrada `ciencia-datos` en el catálogo de herramientas
  (116→117 entradas, 236 nombres invocables) con ficha segura
  en el registro y negativos conversacionales en el corpus
  dorado. Pruebas de no-secuestro: charla sobre estadística,
  opinión y seguimientos no se reclaman.

## Límites declarados

Listas inline acotadas (10.000 valores por grupo, 20 grupos),
archivos confinados a raíces autorizadas y hasta 32 MiB (más
grande va por streaming office), pronóstico hasta 60 pasos,
dimensiones PNG con tope. El pronóstico lineal supone que la
tendencia sigue y lo declara; IDW interpola cercanía, no mide;
el área geo es esférica WGS84 y no reemplaza topografía.

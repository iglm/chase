# Gráficos estadísticos locales (0 tokens)

Chase hace gráficos estadísticos con herramientas locales en Go
(biblioteca estándar, sin internet ni modelo): `internal/chartsvg`
genera SVG autónomos y el chat los invoca en lenguaje natural,
guarda el archivo en `<cerebro>/graficos/` y responde con el
resumen estadístico y una vista ASCII.

| Tipo | Pídelo así |
|---|---|
| Barras | `grafica de barras: Café=120, Plátano=80` |
| Líneas | `grafica de líneas: ene=10, feb=14, mar=12` |
| Histograma | `histograma: 1, 2, 2, 3, 4, 5, 6, 9` (opcional `bins=5`) |
| Torta | `grafica de torta: Café=60, Plátano=40` (porcentajes en la leyenda) |
| Dispersión | `grafica de dispersión: (1,2) (2,4) (3,6)` (tendencia por mínimos cuadrados y correlación r) |
| Desde CSV | `grafica de barras desde /ruta/datos.csv` (etiqueta, valor; encabezado se salta) |

Números colombianos: `1.234,5`. Cada respuesta trae n, suma,
promedio, mediana, mínimo, máximo y desviación estándar, todo
calculado localmente. Seguridad: etiquetas escapadas en el SVG,
colores solo hex, NaN/infinito rechazados, topes de puntos y CSV
de máximo 5 MB leído solo de la ruta que indiques.

Límites honestos: todavía no hay caja y bigotes (boxplot) ni
mapas de calor; el SVG se abre en navegador o se pega en un
informe, no es una imagen PNG.

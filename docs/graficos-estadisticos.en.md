# Local statistical charts (0 tokens)

Chase draws statistical charts with local Go tools (standard
library, no internet, no model): `internal/chartsvg` renders
standalone SVG and the chat invokes it in natural language, saves
the file under `<brain>/graficos/` and replies with the statistical
summary plus an ASCII preview.

| Kind | Ask like this |
|---|---|
| Bars | `grafica de barras: Café=120, Plátano=80` |
| Lines | `grafica de líneas: ene=10, feb=14, mar=12` |
| Histogram | `histograma: 1, 2, 2, 3, 4, 5, 6, 9` (optional `bins=5`) |
| Pie | `grafica de torta: Café=60, Plátano=40` (percentages in the legend) |
| Scatter | `grafica de dispersión: (1,2) (2,4) (3,6)` (least-squares trend and correlation r) |
| From CSV | `grafica de barras desde /path/data.csv` (label, value; header skipped) |

Colombian numbers work: `1.234,5`. Every reply includes n, sum,
mean, median, min, max and standard deviation, all computed
locally. Safety: labels XML-escaped in the SVG, hex-only colours,
NaN/infinity rejected, point caps, CSV capped at 5 MB and read
only from the path you name.

Honest limits: no boxplot or heatmap yet; the SVG opens in a
browser or drops into a report, it is not a PNG image.

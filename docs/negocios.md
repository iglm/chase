# Chase Negocios — núcleo local y libre (0 tokens)

**English version:** [negocios.en.md](negocios.en.md)

La mayoría de preguntas de un negocio pequeño no necesitan un modelo de IA: necesitan sumar bien, comparar contra una meta y detectar qué se atrasó. Chase Negocios hace eso **en tu equipo, con 0 tokens**, de forma determinista y repetible. Todo lo de esta página es **libre**: no hay paywall, licencias ni precios en el código.

> Límites honestos: no es contabilidad oficial, no declara impuestos, no reemplaza contador ni abogado, no mueve dinero y no inventa datos. Si falta una variable o hay una división por cero, responde `sin_dato` con el motivo, jamás un cero disfrazado.

## Qué puedes pedir en el chat (español natural)

| Dices | Chase calcula |
|---|---|
| «valor ganado: bac=100 pv=50 ev=40 ac=50» | PV/EV/AC, CPI, SPI, EAC, VAC, TCPI con interpretación |
| «ruta crítica: permiso:3; obra:5>permiso; apertura:1>obra» | CPM: duración mínima, tareas críticas y holguras |
| «pert: optimista=2 probable=5 pesimista=14» | Duración esperada y desviación PERT |
| «salud del proyecto: spi=0,78 cpi=1,04 hitos_vencidos=1» | Semáforo verde/amarillo/rojo con las reglas visibles |
| «kpi» / «kpi margen_bruto_pct ingreso=1000 costo=700» | Catálogo KPI, fórmula segura y semáforo vs meta |
| «pareto: cafe=80 panela=15 cacao=5» o CSV pegado | Pareto/ABC 80/20 |
| «rfm:» + CSV `cliente,fecha,monto` pegado | Recencia, frecuencia, monto y segmentos |
| «punto de equilibrio: fijos=1000 precio=50 variable=30» | Unidades de equilibrio y margen de contribución |
| «margen bruto: ingreso=1000 costo=700» | Margen en moneda y % |

Sin datos completos, Chase responde con el formato y un ejemplo en vez de improvisar la aritmética.

## Fórmulas tal cual

- **Valor ganado:** CPI = EV/AC, SPI = EV/PV, EAC = BAC/CPI (supuesto: la eficiencia de costo se mantiene), EAC alternativo = AC+(BAC−EV) (desviación atípica), VAC = BAC−EAC, TCPI = (BAC−EV)/(BAC−AC). Los dos EAC son escenarios declarados, no promesas.
- **PERT:** esperado = (O+4M+P)/6, desviación = (P−O)/6.
- **Salud de proyecto (reglas visibles):** rojo si SPI < 0,85 o CPI < 0,85 o hay hitos vencidos; amarillo si SPI < 0,95 o CPI < 0,95 o hay tareas bloqueadas o riesgos altos sin mitigación; verde solo si hay al menos una señal medida; sin señales, `sin_dato`.
- **KPI:** mini-lenguaje seguro (`+ - * /`, paréntesis, variables y `sum/avg/min/max/count/median` sobre series). Sin código arbitrario. Catálogo mínimo: margen bruto %, ticket promedio, conversión %, abandono %, días de cartera (DSO), rotación de inventario, SPI, CPI, entregas a tiempo % y retrabajo %. Las metas son puntos de partida editables, no verdades universales.
- **Pareto/ABC:** A acumula ~80 % del total, B hasta ~95 %, C el resto.
- **RFM:** puntajes 1–5 por quintiles del propio grupo; segmentos campeones, leales, en riesgo, nuevos/prometedores, dormidos y regulares. Con menos de 5 clientes los quintiles son gruesos y Chase lo avisa.
- **Equilibrio:** unidades = costos fijos / (precio − costo variable). Si el precio no supera el costo variable, no existe equilibrio y se dice así.

## CSV local

Pareto acepta filas `nombre,monto` y RFM filas `cliente,fecha,monto` (fechas `AAAA-MM-DD` o `DD/MM/AAAA`), con separador coma o punto y coma y números tipo `1.234,56`. Las filas ilegibles se cuentan como omitidas; nunca se rellenan. Tus datos no salen del equipo.

## Qué no entró todavía (y por qué)

- **Almacén SQLite, tablero HTML, Gantt SVG, vigilantes de carpeta y swarm de negocio:** fases siguientes del diseño; este núcleo es el cálculo probado sobre el que se montan.
- **Cohortes, embudo, cartera por antigüedad, flujo de caja 13 semanas, anomalías:** analítica posterior; Pareto y RFM entraron primero por ser los de mayor uso inmediato.
- **DuckDB:** anotado solo como módulo opcional descargable futuro. No se embebe por peso y CGO; el binario sigue siendo Go stdlib sin dependencias nuevas.
- **Premium:** pausado por decisión del autor. Nada de muros de pago en el código.

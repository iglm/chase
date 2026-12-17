# Chase 0.22.8 — Solo Chase, solo Linux

Autor: Lucas Mateo Tabares Franco · Licencia MIT

- **Forma de trabajo (Lucas, 2026-12-16 21:51):** centrarnos única y exclusivamente en mejorar Chase. Instaladores APK, .exe y demás se actualizan después, cuando Lucas pruebe que es perfecto; por ahora las mejoras llegan solo al instalador de Linux en uso. Sin OS/ISO esta noche.
- **Fallo cazado probando en vivo (M-329):** «lee el archivo seguimiento777.xlsx y dime qué dice» se partía en enjambre de 2 subagentes y ninguno leía el Excel. Ahora un mensaje sobre un archivo/documento es una sola tarea.
- **«Suma kilos en datos.csv»** sin «por» da el total directo (antes sugería otra frase). Verificado en servidor: 500.000 filas leídas en 0,48 s a 0 tokens, suma agrupada exacta, Excel de 777 entradas leído.
- **Sin premium:** la versión libre sigue completa y funcional.

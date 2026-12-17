# Chase 0.22.6 — Sin límites artificiales: Excel de 777 entradas y 500.000 filas

[English](version-0.22.6.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

- **Causa raíz (fallo en vivo 2026-12-16):** «SEGUIMIENTO
  INDICADORES 2026- DICIEMBRE 14.xlsx» trae 777 entradas dentro de
  su ZIP (hojas, dibujos, pivotes, ajustes de impresora…) y Chase
  tenía un tope artificial de 512 entradas: devolvía la tarea sin
  leer nada. Un archivo de campo real no es una amenaza; el tope
  estaba mal puesto.
- **Corrección (M-328):** entradas ZIP 512 → **8192** y solo se
  descomprimen las partes relevantes (libro, textos compartidos,
  hojas). Lectura en **streaming** de CSV/XLSX/ODS/DOCX/ODT: un
  archivo de **500.000 filas** se cuenta, se suma/promedia por
  columna y se busca en todas las filas a 0 tokens, guardando en
  RAM solo una muestra de 10.000 filas por hoja. La ficha dice qué
  leyó («leí 500.001 filas completas… muestra de 10.000»). Si se
  acaba el tiempo de lectura (5 minutos por defecto) entrega lo
  leído con aviso, nunca devuelve la tarea.
- **¿Por qué no quitar TODOS los límites?** Porque unos pocos sí
  protegen de daño real, y esos se quedan, altos y configurables
  por el dueño. Tabla en lenguaje claro:

  | Límite | Antes | Ahora | Por qué |
  |---|---|---|---|
  | Entradas ZIP (Excel/Word) | 512 | 8192 | el de 777 ya entra |
  | Filas que se leen | muestra 10.000 y totales solo de la muestra | todas (500.000 probadas), muestra 10.000 en RAM | totales reales sin cargar todo |
  | Tamaño documento en disco | 10 MiB | 512 MiB, en streaming | archivos de campo grandes |
  | Documento por Telegram | 10 MiB (y un tope escondido de 5 MiB) | 20 MiB | es el techo de la API de Telegram, no nuestro |
  | Nota de voz | 5 MiB / 3 min | 20 MiB / 15 min | idem |
  | Presupuesto API | 4.000/1.500 turno, 50.000 día | 16.000/4.000 turno, 200.000 día | duro y visible: es tu plata; configurable `CHASE_BUDGET_INPUT/OUTPUT/DAY` |
  | Filita (cola por chat) | 20 | 200 | tu avalancha no se devuelve |
  | Enjambre | 24 trabajos, 16 obreros | 64 trabajos, 32 obreros (tope 256) | cota de máquina |
  | Conversión/tablas | 100.000/50.000 filas | 1.000.000 filas | viven en RAM: cota de memoria honesta |
  | **Zip-bomb** | 50 MiB descomprimido | **2 GiB descomprimido + ratio 500:1** | seguridad real: una bomba de ceros comprime ~1027:1; una hoja repetitiva legítima ~400:1 |
  | Tiempo de lectura | — | 5 min, resultado parcial con aviso | que nunca se cuelgue en silencio |
  | Secretos / acciones consecuentes | confirmación | igual | eso no es un límite artificial, es tu control |

  Configurables por entorno: `CHASE_OFFICE_MAX_FILE_MB`,
  `CHASE_OFFICE_ZIP_ENTRIES`, `CHASE_OFFICE_UNCOMPRESSED_MB`,
  `CHASE_OFFICE_TIMEOUT_SECONDS`, `CHASE_OFFICE_ROWS_KEPT` y los
  `CHASE_BUDGET_*` de arriba.
- **Regresiones:** xlsx sintético de exactamente 777 entradas que
  antes fallaba y ahora lee; zip-bomb por ratio y por presupuesto
  sigue rechazada; CSV y XLSX sintéticos de 500.000 filas con
  totales exactos y búsqueda fuera de la muestra; timeout con
  resultado parcial declarado.
- **Sin premium:** la versión libre sigue completa y funcional.

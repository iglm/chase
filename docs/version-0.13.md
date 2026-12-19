# Chase 0.13 — Auditoría de goroutines aplicada: sin filas escondidas

Lucas Mateo Tabares Franco pidió a otra inteligencia artificial
auditar la concurrencia de Chase 0.12 (fases exploradora, diseño y
opositora, commit `2cf49d5`) y trajo el informe el 2026-12-19.
Cada hallazgo se contrastó contra el código real antes de
construir: lo externo es dato por verificar, no orden. Crédito a
esa auditoría por encontrar las filas escondidas; la construcción,
la medición y la verificación son de la casa.

Como en la finca en cosecha: la 0.12 puso la cuadrilla a recoger
en paralelo, pero al llegar al beneficiadero un solo trabajador
volvía a pesar cada bulto, la biblioteca despulpaba en fila india,
el capataz tocaba puerta por puerta en los motores locales y,
cuando un proveedor se quedaba callado, el mensajero se devolvía
dejando la llamada abierta. La 0.13 cierra esas cuatro filas y
endurece la cuadrilla estrenada.

## Qué se construyó, con medición antes/después (mismo caso)

- **Cerebro sin doble lectura.** `memory.Load` ya no vuelve a
  caminar y leer cada nota en fila con `ScanIncremental` solo para
  el manifiesto: la cuadrilla calcula la huella SHA-256 en memoria
  en la misma pasada (solo la nota truncada se hashea completa) y
  el manifiesto queda idéntico, probado contra `ScanIncremental`.
  400 notas: **antes 392 ms, después 303 ms**.
- **Biblioteca con ventana ordenada acotada.** Una cuadrilla de
  máximo 4 trabajadores lee, hashea y extrae documentos por
  adelantado con tope de bytes en vuelo, mientras la consolidación
  sigue estrictamente en orden: duplicados, alias y topes globales
  quedan idénticos a la fila. En la máquina de medición, con el
  procesador compartido y limitado, el caso de 60 documentos salió
  empatado (**857 ms antes y después**, sin regresión); la ventaja
  se siente donde hay espera de disco y núcleos reales.
- **Motores locales en paralelo y deduplicados.** El sondeo ya no
  toca puerta por puerta (hasta 9 × 700 ms) ni consulta dos veces
  la dirección compartida de llama.cpp/LocalAI: cada dirección
  única se sondea una sola vez y todas a la vez, en orden de
  catálogo. Caso medido: **antes 703 ms, después 350 ms**.
- **Cancelación hasta el socket del modelo.** El plazo del turno
  ahora propaga `context.Context` hasta la petición HTTP: al
  vencer, la conexión se corta y el proveedor no sigue generando
  ni cobrando una respuesta descartada, sin goroutine huérfana y
  sin penalizar al proveedor en el circuit breaker. La cadena
  sigue secuencial: jamás dos llamadas a modelos en paralelo por
  impaciencia. Probado con servidor que retiene la respuesta y ve
  el cierre.
- **Endurecimientos.** `FetchMany` usa pool fijo con despacho por
  dominio (sin una goroutine por URL y con cortesía de una
  petición en vuelo por host); `searchHedged` tiene guarda contra
  lista de proveedores vacía; el diagnóstico de carpetas acepta
  cancelación y se detiene si el dueño cierra o cancela.

## Lo que se descartó, con su razón

Paralelizar el grafo de notas (ganancia de pocos milisegundos con
sincronización nueva), Crossref por lotes contra el mismo dominio
(rompería la cortesía por host y arriesga bloqueos 429), llamadas
a modelos en paralelo (quemaría cuota: límite duro de gasto
intacto) y subir la concurrencia de la prueba de modelos por
encima de 4 (límites de tasa y falsos negativos).

Todo con límites de concurrencia según el equipo, cancelación
limpia y pruebas de concurrencia y de carrera (`-race`) en verde
en los paquetes tocados. Publicada en todas las plataformas:
Windows, Linux, macOS, Termux Android, APK Android y servidor.

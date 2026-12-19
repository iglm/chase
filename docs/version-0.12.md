# Chase 0.12 — Goroutines fortalecidas: la cuadrilla completa

Orden de Lucas Mateo Tabares Franco (2026-12-19): fortalecer esa y
todas las goroutines posibles, sacándole la mayor ventaja a Chase.

Como en una finca en cosecha: en vez de un trabajador que recoge,
pesa, empaca y lleva los bultos en fila, una cuadrilla hace cada
labor al mismo tiempo y se avisa por canales. Chase ya tenía
cuadrilla (filita, enjambre, servidores, titulares, modelos en
paralelo); la 0.12 la pone también donde todavía hacía fila.

## Qué se fortaleció, con medición antes/después (mismo caso)

- **Búsqueda web escalonada.** Si el primer motor tarda 400 ms,
  el siguiente motor gratis sale en paralelo; gana el primero con
  resultados buenos y el resto se cancela. Un motor pago (Brave,
  Tavily) jamás se lanza por impaciencia: solo entra si los
  anteriores ya fallaron, igual que antes. Cero gasto extra,
  cero tokens extra. Caso medido (primer buscador lento y vacío
  de 900 ms, segundo rápido): **antes 902 ms, después 402 ms**.
  Ajustable con `CHASE_WEB_HEDGE_MS` (negativo = fila clásica).
- **Fuentes de investigación en paralelo.** Las 3 páginas de una
  investigación se leen a la vez con cortesía de una petición en
  vuelo por dominio y límite de concurrencia.
- **Resumen del día en paralelo.** Clima, dólar y titulares son
  esperas independientes y salen a la vez, componiéndose en el
  mismo orden. Fuentes de 300 ms: **antes 1.205 ms, después
  603 ms**.
- **Carga del cerebro con cuadrilla.** Las notas se leen y
  tokenizan con trabajadores limitados por núcleos, ensamble en
  el orden original e índice idéntico, más compuertas baratas
  antes de los regex de secretos y cuarentena (el cuello real
  según el perfil). 400 notas: **antes 2.342 ms, después
  334 ms**.
- **Diagnóstico de carpetas en paralelo.** Cada carpeta grande
  se pesa en su goroutine (máx. 4), mismo plazo global: una
  carpeta lenta ya no se come el plazo de las demás.

## Lo que no se paralelizó, a propósito

Donde el orden importa (conversación, escritura de estado),
donde se quema cuota (motores pagos, modelos) y la descarga del
modelo local, que ya reanuda y verifica huella en un solo flujo
seguro. Paralelizar por paralelizar no es ventaja: es riesgo.

Todo con límites de concurrencia según el equipo, cancelación
limpia y pruebas de concurrencia y de carrera (`-race`) en verde
en los paquetes tocados. Publicada en todas las plataformas:
Windows, Linux, macOS, Termux Android, APK Android y servidor.

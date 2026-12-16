# Habilidades universales de Chase

Chase es un **agente personal universal** en Go (biblioteca estándar),
modular y offline-ready: herramientas locales determinísticas a **0 tokens**
antes de llamar a cualquier modelo. Trading es **una habilidad opcional
más** del catálogo, no el eje del producto.

## Catálogo de habilidades

1. **Núcleo agéntico** — 0 tokens locales, modo offline con modelos
   pequeños gestionados por Chase y modelos de frontera sin miedo.
2. **Graph Engineering local** — grafo de interconexiones tipo Obsidian
   en desktop/Android, código propio, 0 tokens.
3. **Conocimiento, documentos, cronologías y evidencias** — ver abajo.
4. **Ingeniería de software y repositorios** — tecnologías de otros
   repos del autor, con créditos (docs/tecnologias-del-autor.md).
5. **Trading y análisis técnico** — módulo opcional (docs/TRADING.md).
6. **Donaciones transparentes** — PayPal + Binance/cripto; Chase es y
   seguirá siendo libre y open source.

## Gestión de proyectos complejos (`internal/casework`, 0 tokens)

Patrones genéricos nacidos de necesidades reales, abstraídos sin ningún
dato privado (ejemplos 100 % sintéticos: «Proyecto Demo», «Documento A/B»):

| Capacidad genérica | Herramienta Go |
|---|---|
| Índice de carpeta/expediente con SHA y estado vivo | `casework.Scan` |
| Cruce documental: búsqueda con evidencia archivo:línea | `Index.Find` |
| Cronología verificable de hechos fechados | `Index.Timeline` |
| Control de plazos y vencimientos con días restantes | `Index.Deadlines` |
| Contradicciones entre documentos (nunca escoger en silencio) | `Index.Conflicts` |
| Montos cruzados con su fuente exacta | `Index.Amounts` |
| Continuidad: resumen de estado, vencimientos, vacíos | `Index.Summary` |

Seguridad: no sigue symlinks fuera de la carpeta autorizada, topes de
documentos/tamaño, sin shell, sin red. Cada afirmación enlaza a su
archivo y línea fuente para que el modelo no invente nada.

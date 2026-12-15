# Chase 0.17.1 — corrección del panic en Windows al abrir `chase`

[English](version-0.17.1.en.md)

- Corregido el `panic: slice bounds out of range [:-1]` en
  `sessionPath` al escribir `chase` en Windows: la ruta del
  ledger usa barras invertidas (`examples\cerebro\.ledger.jsonl`)
  y el código buscaba `/` a mano. Ahora usa `filepath`, el
  separador nativo de cada sistema, con prueba de regresión.
- Sin cambios de comportamiento en Linux/macOS/Android: las
  sesiones siguen guardándose junto al ledger, a 0 tokens.
- Actualiza con `/update` o repite el instalador de tu sistema.

# Chase v0.9.1 — parche estable

[Español](version-0.9.1.md) · [English](version-0.9.1.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Parche sobre la consolidación [v0.9.0](version-0.9.0.md)
(encadenamiento 25/25, memoria semántica/onboarding, medición de
14 días, voz y OCR empaquetado). Corrige lo que encontró el
verificador en uso real:

- **Totales en español sin ruido flotante**: un total como
  23.038.519,10 ya no se imprime «23.038.519,1000000015». El
  formato español usa la forma corta exacta y agrupa miles con
  punto y decimales con coma, también en el informe de ahorro
  (1.234.567 tokens; en inglés 1,234,567).
- **Seguro de crédito nunca ignorado**: «seguro de vida de 15000
  COP mensual» (fijo) o «seguro de 0,05% mensual sobre el saldo»
  (decreciente) entran en la cadena con seguro total, cuota con
  seguro y total pagado con seguro.
- **Delegados en la medición**: los turnos pasados a otro agente
  (delegate/GemBridge) se cuentan aparte en el informe de 14 días;
  nunca como turnos a 0 tokens ni como ahorro evitado.
- **`.gitignore` de secretos**: `.env`, `.env.*` y `*.env` quedan
  ignorados; solo entra la plantilla `.env.example`.

Verificado con `go vet ./...` y `go test ./...` (33 paquetes,
32 con pruebas en verde y `cmd/chase` sin archivos de prueba),
incluidas pruebas nuevas de seguro, totales en español, delegados
y formato del informe.

Descarga: [Releases](https://github.com/iglm/chase/releases/tag/v0.9.1).

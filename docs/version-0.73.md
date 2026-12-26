# Chase 0.73

Fecha: 2026-12-26

- **7 nuevas herramientas 0-tokens cableadas desde la ola de 20 módulos** (`internal/tools/wave20_suite.go`):
  - `sparkline-svg`, `area-svg`, `mann-whitney`, `saas-nrr`, `van-tir`, `var-paper` (solo análisis/*paper*) y `pine-plantilla` (`bollinger`, `macd`, `donchian`, `supertrend` + `ValidatePineV5`).
- **Conteo real verificable**: **163 entradas / 282 nombres invocables** locales a 0 tokens.
- **Seguridad y mantenimiento**:
  - `CheckAttachableText` en `crear_pdf` para evitar adjuntar secretos accidentales.
  - `salidasTTLFromEnv()` (`CHASE_OUTPUT_TTL_DAYS`, 1..365 días, defecto 7) en `carpetaSalidas()`.
- **Base lista en `internal/`** para siguientes olas: `export_pdf.go`, `docx_hf.go`, `apiladas.go`, `spark_confusion.go`, `png_extra.go`, `noparam.go`, `ab_mde.go`, `pivot_saas.go`, `fin_mc.go`, `cite.go`, `manifest.go`, `informe_eficiencia.go`, `resilience_go.go`, `text_polish_go.go`.

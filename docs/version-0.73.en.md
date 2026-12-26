# Chase 0.73

Date: 2026-12-26

- **7 new 0-token tools wired from the 20-module expansion** (`internal/tools/wave20_suite.go`):
  - `sparkline-svg`, `area-svg`, `mann-whitney`, `saas-nrr`, `van-tir`, `var-paper` (analysis/*paper* only), and `pine-plantilla` (`bollinger`, `macd`, `donchian`, `supertrend` + `ValidatePineV5`).
- **Verifiable real count**: **163 entries / 282 local invocable names** at 0 tokens.
- **Safety and maintenance**:
  - `CheckAttachableText` in `crear_pdf` to prevent accidental secret leaks in attachments.
  - `salidasTTLFromEnv()` (`CHASE_OUTPUT_TTL_DAYS`, 1..365 days, default 7) in `carpetaSalidas()`.
- **Base modules in `internal/`** ready for follow-up waves: `export_pdf.go`, `docx_hf.go`, `apiladas.go`, `spark_confusion.go`, `png_extra.go`, `noparam.go`, `ab_mde.go`, `pivot_saas.go`, `fin_mc.go`, `cite.go`, `manifest.go`, `informe_eficiencia.go`, `resilience_go.go`, `text_polish_go.go`.

package pdf

// Límites unificados de seguridad alineados con internal/pdfread.Limits
// para avanzar hacia un solo motor PDF puro en Go sin duplicación.
const (
	MaxPDFBytes       = 32 << 20 // 32 MiB archivo
	MaxPDFPages       = 2000     // tope de páginas procesadas
	MaxPDFTextBytes   = 4 << 20  // 4 MiB texto extraído
	MaxPDFStreamBytes = 32 << 20 // 32 MiB flujo descomprimido (anti zip-bomb)
)

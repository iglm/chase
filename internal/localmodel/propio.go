package localmodel

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Trae tu propio modelo (Lucas, 2026-12-24): cualquier modelo
// local, principal o auxiliar por clase, desde enlace https o
// ruta local, SIN puerta de licencia. Chase muestra la licencia
// declarada en español sencillo y decide la persona; el catálogo
// curado sí sigue con licencias permisivas porque eso es
// recomendación distribuida. Seguridad técnica intacta: tamaño
// y memoria estimada antes, confirmación previa del llamador,
// descarga reanudable, SHA-256 verificado cuando la fuente lo da
// y aviso si el equipo no lo aguanta. Nada se ejecuta sin
// confirmación.
func TextoModeloPropio(m Model, h Hardware) string {
	lic := m.License
	if lic == "" {
		lic = "(la fuente no declara licencia)"
	}
	aviso := ""
	if h.RAMGB > 0 && m.MinRAMGB > 0 && h.RAMGB+0.3 < m.MinRAMGB {
		aviso = fmt.Sprintf(" Ojo: este equipo tiene %.1f GB de RAM y el modelo pide unos %.0f GB; puede no caber o ir muy lento.", h.RAMGB, m.MinRAMGB)
	}
	return fmt.Sprintf("Modelo propio %s: licencia declarada %s. Chase no lo recomienda ni lo bloquea por licencia: la decisión es tuya. Descarga de %.0f MB, memoria estimada %.0f GB, huella SHA-256 %s.%s Nada se descarga ni se ejecuta sin tu confirmación.",
		m.Name, lic, float64(m.SizeBytes)/1e6, m.MinRAMGB,
		map[bool]string{true: "declarada y verificada antes de usarlo", false: "no declarada por la fuente"}[len(m.SHA256) == 64], aviso)
}

// DescargarPropio baja o copia un modelo propio ya confirmado.
func DescargarPropio(m Model, dir string, progress func(done, total int64)) (string, error) {
	m.Propio = true
	if strings.HasPrefix(m.URL, "/") || strings.HasPrefix(m.URL, "file://") {
		src := strings.TrimPrefix(m.URL, "file://")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", err
		}
		dst := filepath.Join(dir, m.File)
		if filepath.Clean(src) == filepath.Clean(dst) {
			return dst, verifyModelFile(dst, m)
		}
		in, err := os.Open(src)
		if err != nil {
			return "", err
		}
		defer in.Close()
		tmp := dst + ".part"
		out, err := os.Create(tmp)
		if err != nil {
			return "", err
		}
		if _, err := io.Copy(out, in); err != nil {
			out.Close()
			return "", err
		}
		if err := out.Close(); err != nil {
			return "", err
		}
		if m.SizeBytes > 0 {
			if err := verifyModelFile(tmp, m); err != nil {
				return "", err
			}
		}
		return dst, os.Rename(tmp, dst)
	}
	return Download(m, dir, progress)
}

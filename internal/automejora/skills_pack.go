package automejora

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Pack de skills de la casa, embebido en el binario: cubre las
// capacidades principales de Chase para cualquier persona y oficio
// (agricultura es un dominio más). Se instala en <cerebro>/skills/
// con manifiesto plásmido firmado por hash, para pasar la
// restricción de carga igual que cualquier skill transferida.
//
//go:embed skills/*/SKILL.md
var skillsFS embed.FS

// BundledSkills nombres del pack, ordenados.
func BundledSkills() []string {
	entries, _ := fs.ReadDir(skillsFS, "skills")
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out
}

// ValidatePack verifica cada skill: frontmatter completo, trigger
// presente, secciones Ejemplos y Límites, nombres únicos.
func ValidatePack() error {
	seen := map[string]bool{}
	for _, name := range BundledSkills() {
		b, err := skillsFS.ReadFile("skills/" + name + "/SKILL.md")
		if err != nil {
			return err
		}
		s := string(b)
		for _, req := range []string{"name: " + name, "description:", "trigger:", "## Ejemplos", "## Límites"} {
			if !strings.Contains(s, req) {
				return fmt.Errorf("skill %s sin %q", name, req)
			}
		}
		if seen[name] {
			return fmt.Errorf("skill duplicada %s", name)
		}
		seen[name] = true
	}
	if len(seen) == 0 {
		return fmt.Errorf("pack vacío")
	}
	return nil
}

// InstallBundled instala el pack en el cerebro del dueño. Sin
// overwrite nunca pisa una skill que el dueño haya editado.
func InstallBundled(cerebro string, overwrite bool) ([]string, error) {
	if err := ValidatePack(); err != nil {
		return nil, err
	}
	var installed []string
	for _, name := range BundledSkills() {
		dst := filepath.Join(cerebro, "skills", name)
		if _, err := os.Stat(filepath.Join(dst, "SKILL.md")); err == nil && !overwrite {
			continue
		}
		b, err := skillsFS.ReadFile("skills/" + name + "/SKILL.md")
		if err != nil {
			return installed, err
		}
		if err := os.MkdirAll(dst, 0o755); err != nil {
			return installed, err
		}
		if err := os.WriteFile(filepath.Join(dst, "SKILL.md"), b, 0o644); err != nil {
			return installed, err
		}
		sum := sha256.Sum256(b)
		manifest := map[string]any{
			"name": name, "version": "1.0",
			"capabilities": []string{"read-files", "notes", "documents", "web-read", "calculations", "memory-read"},
			"payload_hash": hex.EncodeToString(sum[:]),
		}
		mb, _ := json.MarshalIndent(manifest, "", "  ")
		if err := os.WriteFile(filepath.Join(dst, "plasmid.json"), mb, 0o644); err != nil {
			return installed, err
		}
		installed = append(installed, name)
	}
	return installed, nil
}

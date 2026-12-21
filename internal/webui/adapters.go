// Package webui es la puerta visual ligera de Chase en todo el
// sistema (Lucas, 2026-12-21, paquete de Gemini contrastado):
// panel local solo-loopback servido por el mismo binario Go, sin
// React ni Node. No duplica el desktop existente —que sigue
// siendo el centro completo— ni inventa paquetes doctor/telemetry:
// reutiliza campohibrido (DiffAudit, ResumenUsage, DoctorHardware)
// y el router genérico sobre el catálogo vivo de proveedores.
package webui

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/iglm/chase/internal/campohibrido"
)

const DefaultWebDiffMaxBytes int64 = 8 << 20 // 8 MiB

// Perfiles válidos del selector de motor. auto = híbrido libre
// según hardware/señal; ninguno bloquea proveedores: solo ordena
// la preferencia local/nube sobre el catálogo vivo completo.
var Perfiles = []string{"auto", "offline_only", "fast", "code", "long_context"}

func PerfilValido(p string) bool {
	p = strings.ToLower(strings.TrimSpace(p))
	for _, v := range Perfiles {
		if p == v {
			return true
		}
	}
	return false
}

// FileStore persiste el override de perfil (profile_override).
// auto borra el archivo: sin override manda la recomendación.
type FileStore struct{ ProfilePath string }

func (f FileStore) GetProfile() (string, error) {
	if strings.TrimSpace(f.ProfilePath) == "" {
		return "auto", nil
	}
	raw, err := os.ReadFile(filepath.Clean(f.ProfilePath))
	if errors.Is(err, os.ErrNotExist) {
		return "auto", nil
	}
	if err != nil {
		return "", err
	}
	p := strings.ToLower(strings.TrimSpace(string(raw)))
	if p == "" || !PerfilValido(p) {
		return "auto", nil
	}
	return p, nil
}

func (f FileStore) SetProfile(profile string) error {
	norm := strings.ToLower(strings.TrimSpace(profile))
	if norm == "" {
		norm = "auto"
	}
	if !PerfilValido(norm) {
		return fmt.Errorf("perfil no soportado: %q", profile)
	}
	if strings.TrimSpace(f.ProfilePath) == "" {
		return nil
	}
	clean := filepath.Clean(f.ProfilePath)
	if norm == "auto" {
		if err := os.Remove(clean); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(clean), 0o700); err != nil {
		return err
	}
	tmp := clean + ".tmp"
	if err := os.WriteFile(tmp, []byte(norm+"\n"), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, clean)
}

// DiffResult es el reporte determinista ya existente, con rutas
// base (sin filtrar rutas absolutas fuera de loopback).
type DiffResult struct {
	Base   string `json:"base"`
	Target string `json:"target"`
	Report string `json:"report"`
}

// MakeDiffAudit conecta el panel con campohibrido.DiffAudit con
// lectura acotada: nunca carga un archivo gigante en RAM.
func MakeDiffAudit(maxBytes int64) func(basePath, targetPath string) (any, error) {
	if maxBytes <= 0 {
		maxBytes = DefaultWebDiffMaxBytes
	}
	return func(basePath, targetPath string) (any, error) {
		baseClean := filepath.Clean(strings.TrimSpace(basePath))
		targetClean := filepath.Clean(strings.TrimSpace(targetPath))
		if baseClean == "." || targetClean == "." {
			return nil, errors.New("rutas base y target requeridas")
		}
		a, err := readBounded(baseClean, maxBytes)
		if err != nil {
			return nil, fmt.Errorf("leer base: %w", err)
		}
		b, err := readBounded(targetClean, maxBytes)
		if err != nil {
			return nil, fmt.Errorf("leer target: %w", err)
		}
		return DiffResult{
			Base:   filepath.Base(baseClean),
			Target: filepath.Base(targetClean),
			Report: campohibrido.DiffAudit(a, b),
		}, nil
	}
}

func readBounded(path string, maxBytes int64) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%s no es un archivo regular", filepath.Base(path))
	}
	if info.Size() > maxBytes {
		return "", fmt.Errorf("archivo excede %d bytes", maxBytes)
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	raw, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return "", err
	}
	if int64(len(raw)) > maxBytes {
		return "", fmt.Errorf("archivo excede %d bytes", maxBytes)
	}
	return string(raw), nil
}

// campohibridoDiff compara textos pegados sin tocar disco.
func campohibridoDiff(a, b string) string { return campohibrido.DiffAudit(a, b) }

// Package filetx hace transacciones de archivos con plan previo, vista
// previa, papelera recuperable y deshacer verificado por hash. Nada se
// borra de verdad: todo lo reemplazado/borrado va a la papelera de la
// transacción. Defensas: raíz allowlist, symlinks que escapan rechazados
// (anti-TOCTOU revalidando justo antes de aplicar) y extracción ZIP
// segura contra zip-slip y bomba de descompresión. Solo stdlib.
package filetx

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// OpKind es el tipo de operación.
type OpKind string

const (
	OpWrite  OpKind = "escribir"
	OpMove   OpKind = "mover"
	OpDelete OpKind = "borrar"
)

// Op es una operación del plan. Content solo para OpWrite.
type Op struct {
	Kind    OpKind
	Path    string // destino (o origen en mover/borrar)
	To      string // destino en mover
	Content []byte
}

// Tx es una transacción sobre una raíz permitida con papelera propia.
type Tx struct {
	Root     string
	TrashDir string
	ID       string
	ops      []Op
}

func New(root, trashDir, id string) (*Tx, error) {
	if id == "" || strings.ContainsAny(id, "/\\") {
		return nil, errors.New("filetx: id inválido")
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(absRoot, 0o750); err != nil {
		return nil, err
	}
	if resolved, err := filepath.EvalSymlinks(absRoot); err == nil {
		absRoot = resolved
	}
	return &Tx{Root: absRoot, TrashDir: trashDir, ID: id}, nil
}

func (t *Tx) Add(op Op) { t.ops = append(t.ops, op) }

// resolve valida que path quede dentro de la raíz, resolviendo symlinks
// del padre existente y rechazando si el destino mismo es un symlink
// (no se escribe a través de enlaces).
func (t *Tx) resolve(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if fi, err := os.Lstat(abs); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("filetx: destino es symlink, rechazado: %s", path)
	}
	parent := filepath.Dir(abs)
	if resolved, err := filepath.EvalSymlinks(parent); err == nil {
		abs = filepath.Join(resolved, filepath.Base(abs))
	}
	rel, err := filepath.Rel(t.Root, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("filetx: ruta fuera de la raíz permitida: %s", path)
	}
	return abs, nil
}

// Preview devuelve el plan legible sin tocar nada.
func (t *Tx) Preview() ([]string, error) {
	var lines []string
	for _, op := range t.ops {
		p, err := t.resolve(op.Path)
		if err != nil {
			return nil, err
		}
		switch op.Kind {
		case OpWrite:
			lines = append(lines, fmt.Sprintf("escribir %s (%d bytes)", p, len(op.Content)))
		case OpMove:
			to, err := t.resolve(op.To)
			if err != nil {
				return nil, err
			}
			lines = append(lines, fmt.Sprintf("mover %s -> %s", p, to))
		case OpDelete:
			lines = append(lines, fmt.Sprintf("borrar a papelera %s", p))
		default:
			return nil, fmt.Errorf("filetx: operación desconocida %q", op.Kind)
		}
	}
	return lines, nil
}

type manifestEntry struct {
	Kind       OpKind `json:"kind"`
	Path       string `json:"path"`
	To         string `json:"to,omitempty"`
	Backup     string `json:"backup,omitempty"` // ruta en papelera del original
	Existed    bool   `json:"existed"`
	BeforeHash string `json:"before_hash,omitempty"`
	AfterHash  string `json:"after_hash,omitempty"`
}

type manifest struct {
	ID      string          `json:"id"`
	Time    time.Time       `json:"time"`
	Entries []manifestEntry `json:"entries"`
}

func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// Apply ejecuta el plan revalidando cada ruta justo antes de tocarla
// (anti-TOCTOU) y guardando originales en la papelera con manifiesto.
func (t *Tx) Apply() error {
	if _, err := t.Preview(); err != nil {
		return err
	}
	txDir := filepath.Join(t.TrashDir, t.ID)
	if err := os.MkdirAll(txDir, 0o750); err != nil {
		return err
	}
	m := manifest{ID: t.ID, Time: time.Now().UTC()}
	for i, op := range t.ops {
		p, err := t.resolve(op.Path) // revalidación inmediata pre-escritura
		if err != nil {
			return err
		}
		e := manifestEntry{Kind: op.Kind, Path: p}
		if _, err := os.Lstat(p); err == nil {
			e.Existed = true
			if e.BeforeHash, err = hashFile(p); err != nil {
				return err
			}
			e.Backup = filepath.Join(txDir, fmt.Sprintf("%03d-%s", i, filepath.Base(p)))
			if err := copyFile(p, e.Backup); err != nil {
				return err
			}
		}
		switch op.Kind {
		case OpWrite:
			if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
				return err
			}
			tmp := p + ".tmp-" + t.ID
			if err := os.WriteFile(tmp, op.Content, 0o600); err != nil {
				return err
			}
			if err := os.Rename(tmp, p); err != nil { // escritura atómica
				os.Remove(tmp)
				return err
			}
			e.AfterHash, _ = hashFile(p)
		case OpMove:
			to, err := t.resolve(op.To)
			if err != nil {
				return err
			}
			e.To = to
			if err := os.MkdirAll(filepath.Dir(to), 0o750); err != nil {
				return err
			}
			if err := os.Rename(p, to); err != nil {
				return err
			}
			e.AfterHash, _ = hashFile(to)
		case OpDelete:
			if e.Existed {
				if err := os.Remove(p); err != nil {
					return err
				}
			}
		}
		m.Entries = append(m.Entries, e)
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(txDir, "manifest.json"), data, 0o600)
}

// Undo revierte la transacción desde el manifiesto y verifica hashes:
// lo creado se retira, lo borrado/reemplazado vuelve byte a byte.
func Undo(trashDir, id string) error {
	data, err := os.ReadFile(filepath.Join(trashDir, id, "manifest.json"))
	if err != nil {
		return err
	}
	var m manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return err
	}
	for i := len(m.Entries) - 1; i >= 0; i-- {
		e := m.Entries[i]
		switch e.Kind {
		case OpWrite, OpDelete:
			if e.Existed {
				if err := copyFileForce(e.Backup, e.Path); err != nil {
					return err
				}
				h, err := hashFile(e.Path)
				if err != nil || h != e.BeforeHash {
					return fmt.Errorf("filetx: hash no coincide al deshacer %s", e.Path)
				}
			} else {
				os.Remove(e.Path)
			}
		case OpMove:
			if err := os.Rename(e.To, e.Path); err != nil {
				return err
			}
			h, err := hashFile(e.Path)
			if err != nil || h != e.BeforeHash {
				return fmt.Errorf("filetx: hash no coincide al deshacer mover %s", e.Path)
			}
		}
	}
	return nil
}

func copyFileForce(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dst + ".undo-tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dst)
}

// ZipLimits acota la extracción segura.
type ZipLimits struct {
	MaxFiles      int
	MaxTotalBytes int64
	MaxRatio      float64 // descomprimido/comprimido máximo por archivo
}

// ExtractZip extrae rechazando zip-slip (../, absolutas), symlinks y
// bombas de descompresión. Primero valida todo el manifiesto; si algo
// falla, no escribe nada.
func ExtractZip(zipPath, destRoot string, limits ZipLimits) ([]string, error) {
	if limits.MaxFiles <= 0 {
		limits.MaxFiles = 1000
	}
	if limits.MaxTotalBytes <= 0 {
		limits.MaxTotalBytes = 200 << 20
	}
	if limits.MaxRatio <= 0 {
		limits.MaxRatio = 100
	}
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	if len(r.File) > limits.MaxFiles {
		return nil, fmt.Errorf("filetx: zip con %d archivos supera el límite %d", len(r.File), limits.MaxFiles)
	}
	absRoot, err := filepath.Abs(destRoot)
	if err != nil {
		return nil, err
	}
	var total int64
	type item struct {
		f    *zip.File
		dest string
	}
	var items []item
	for _, f := range r.File {
		if f.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("filetx: zip contiene symlink %q, rechazado", f.Name)
		}
		dest := filepath.Join(absRoot, filepath.Clean("/"+f.Name))
		rel, err := filepath.Rel(absRoot, dest)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return nil, fmt.Errorf("filetx: zip-slip detectado en %q", f.Name)
		}
		// filepath.Clean("/"+name) neutraliza ../; si el nombre original
		// intentaba escapar, se rechaza explícitamente en vez de sanear.
		if strings.Contains(f.Name, "..") || filepath.IsAbs(f.Name) {
			return nil, fmt.Errorf("filetx: zip-slip detectado en %q", f.Name)
		}
		if f.UncompressedSize64 > uint64(limits.MaxTotalBytes) {
			return nil, fmt.Errorf("filetx: %q descomprimido supera el límite total", f.Name)
		}
		total += int64(f.UncompressedSize64)
		if total > limits.MaxTotalBytes {
			return nil, errors.New("filetx: zip supera el límite total descomprimido (posible bomba)")
		}
		if f.CompressedSize64 > 0 && float64(f.UncompressedSize64)/float64(f.CompressedSize64) > limits.MaxRatio {
			return nil, fmt.Errorf("filetx: %q ratio de compresión sospechoso (posible bomba)", f.Name)
		}
		items = append(items, item{f, dest})
	}
	var written []string
	for _, it := range items {
		if it.f.FileInfo().IsDir() {
			if err := os.MkdirAll(it.dest, 0o750); err != nil {
				return written, err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(it.dest), 0o750); err != nil {
			return written, err
		}
		rc, err := it.f.Open()
		if err != nil {
			return written, err
		}
		out, err := os.OpenFile(it.dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err != nil {
			rc.Close()
			return written, err
		}
		_, copyErr := io.Copy(out, io.LimitReader(rc, limits.MaxTotalBytes+1))
		rc.Close()
		out.Close()
		if copyErr != nil {
			return written, copyErr
		}
		written = append(written, it.dest)
	}
	return written, nil
}

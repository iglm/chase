package gestion

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Backup escribe un zip con gestion.json y manifiesto sha256. Devuelve
// la ruta y el hash del archivo de datos respaldado.
func (s *Store) Backup(user, dest string) (string, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, err := s.path(user)
	if err != nil {
		return "", "", err
	}
	data, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		d := &db{}
		d.normalize()
		data, _ = json.MarshalIndent(d, "", "  ")
	} else if err != nil {
		return "", "", err
	}
	sum := sha256.Sum256(data)
	hash := hex.EncodeToString(sum[:])
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("gestion.json")
	if err != nil {
		return "", "", err
	}
	if _, err := w.Write(data); err != nil {
		return "", "", err
	}
	mw, err := zw.Create("manifiesto.json")
	if err != nil {
		return "", "", err
	}
	manifest, _ := json.MarshalIndent(map[string]any{
		"schema_version": SchemaVersion,
		"sha256":         hash,
		"bytes":          len(data),
		"creado":         s.now().Format("2006-01-02T15:04:05Z07:00"),
	}, "", "  ")
	if _, err := mw.Write(manifest); err != nil {
		return "", "", err
	}
	if err := zw.Close(); err != nil {
		return "", "", err
	}
	if dest == "" {
		dir, err := s.userDir(user)
		if err != nil {
			return "", "", err
		}
		dest = filepath.Join(dir, "respaldo-"+s.now().Format("20060102-150405")+".zip")
	}
	if err := writeAtomic(dest, buf.Bytes()); err != nil {
		return "", "", err
	}
	return dest, hash, nil
}

// Restore valida hash y esquema antes de tocar los datos vivos, y deja
// copia .antes-de-restaurar del estado anterior. Un respaldo corrupto
// no destruye nada.
func (s *Store) Restore(user, src string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	zr, err := zip.OpenReader(src)
	if err != nil {
		return "", fmt.Errorf("respaldo ilegible: %w", err)
	}
	defer zr.Close()
	var data, manifest []byte
	for _, f := range zr.File {
		if f.Name != "gestion.json" && f.Name != "manifiesto.json" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return "", err
		}
		b, err := io.ReadAll(io.LimitReader(rc, 256<<20))
		rc.Close()
		if err != nil {
			return "", err
		}
		if f.Name == "gestion.json" {
			data = b
		} else {
			manifest = b
		}
	}
	if data == nil || manifest == nil {
		return "", fmt.Errorf("%w: respaldo incompleto (faltan datos o manifiesto)", ErrInvalid)
	}
	var man struct {
		SHA256 string `json:"sha256"`
	}
	if err := json.Unmarshal(manifest, &man); err != nil {
		return "", fmt.Errorf("manifiesto corrupto: %w", err)
	}
	sum := sha256.Sum256(data)
	hash := hex.EncodeToString(sum[:])
	if !strings.EqualFold(hash, man.SHA256) {
		return "", fmt.Errorf("%w: el respaldo no coincide con su hash; no se restauró nada", ErrInvalid)
	}
	d := &db{}
	if err := json.Unmarshal(data, d); err != nil {
		return "", fmt.Errorf("datos del respaldo corruptos: %w", err)
	}
	if d.Version > SchemaVersion {
		return "", fmt.Errorf("%w: respaldo de versión más nueva (%d)", ErrInvalid, d.Version)
	}
	p, err := s.path(user)
	if err != nil {
		return "", err
	}
	if old, err := os.ReadFile(p); err == nil {
		_ = writeAtomic(p+".antes-de-restaurar", old)
	}
	if err := writeAtomic(p, data); err != nil {
		return "", err
	}
	return hash, nil
}

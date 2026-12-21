package tools

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

func InspectSafeFile(allowedRoot, relPath string) (string, error) {
	safePath, err := ResolveSafePath(allowedRoot, relPath)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(safePath)
	if err != nil {
		// Sin ruta absoluta en el mensaje: el error viaja al chat.
		return "", fmt.Errorf("no pude abrir «%s» dentro de la raíz autorizada", filepath.Base(safePath))
	}
	if info.IsDir() {
		return InspectSafeDirectory(allowedRoot, relPath)
	}

	f, err := os.Open(safePath)
	if err != nil {
		return "", fmt.Errorf("no pude abrir «%s» dentro de la raíz autorizada", filepath.Base(safePath))
	}
	defer f.Close()

	hasher := sha256.New()
	head := make([]byte, 512)
	nHead, _ := io.ReadFull(f, head)
	head = head[:nHead]
	hasher.Write(head)

	lines := strings.Count(string(head), "\n")
	buf := make([]byte, 32*1024)
	for {
		n, rErr := f.Read(buf)
		if n > 0 {
			hasher.Write(buf[:n])
			for _, b := range buf[:n] {
				if b == '\n' {
					lines++
				}
			}
		}
		if rErr == io.EOF {
			break
		}
		if rErr != nil {
			return "", rErr
		}
	}

	isUTF8 := utf8.Valid(head) && !strings.ContainsRune(string(head), '\x00')
	kind := "Binario"
	lineInfo := "N/A"
	if isUTF8 {
		kind = "Texto UTF-8"
		if info.Size() > 0 {
			lines++
		}
		lineInfo = fmt.Sprintf("%d", lines)
	}

	return fmt.Sprintf("Resultado — Ficha de archivo (%s)\n• Tamaño: %d bytes | Tipo: %s | Líneas: %s\n• Modificado: %s | Permisos: %s\n• SHA-256: %s",
		filepath.Base(safePath), info.Size(), kind, lineInfo,
		info.ModTime().Format("2006-01-02 15:04:05"), info.Mode().Perm().String(),
		hex.EncodeToString(hasher.Sum(nil))), nil
}

func InspectSafeDirectory(allowedRoot, relPath string) (string, error) {
	safeDir, err := ResolveSafePath(allowedRoot, relPath)
	if err != nil {
		return "", err
	}
	entries, err := os.ReadDir(safeDir)
	if err != nil {
		return "", fmt.Errorf("no pude leer la carpeta «%s» dentro de la raíz autorizada", filepath.Base(safeDir))
	}
	extCount := make(map[string]int)
	var totalBytes int64
	files, dirs := 0, 0
	for _, e := range entries {
		if e.IsDir() {
			dirs++
			continue
		}
		files++
		if inf, err := e.Info(); err == nil {
			totalBytes += inf.Size()
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if ext == "" {
			ext = "(sin extensión)"
		}
		extCount[ext]++
	}
	var exts []string
	for k, v := range extCount {
		exts = append(exts, fmt.Sprintf("%s: %d", k, v))
	}
	sort.Strings(exts)
	return fmt.Sprintf("Resultado — Resumen de directorio (%s)\n• Archivos: %d | Subcarpetas: %d | Tamaño inmediato: %d bytes\n• Por extensión: %s",
		filepath.Base(safeDir), files, dirs, totalBytes, joinOrNone(exts)), nil
}

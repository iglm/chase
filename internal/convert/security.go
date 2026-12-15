package convert

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"path"
	"regexp"
	"strings"
)

// --- Spreadsheet formula injection ---

var plainNumberRe = regexp.MustCompile(`^[+-]?(\d+([.,]\d*)?|[.,]\d+)%?$`)

// NeutralizeFormulaCell defuses a cell that a spreadsheet would
// execute as a formula when the CSV/TSV is opened (OWASP CSV
// injection): a leading =, +, -, @ (also full-width variants), even
// after leading spaces/tabs/control characters, gets a leading
// apostrophe so Excel/LibreOffice show it as text. Plain signed
// numbers ("-5", "+3,5", "-12%") are data, not formulas, and pass
// through untouched. It reports whether the cell was changed.
func NeutralizeFormulaCell(s string) (string, bool) {
	t := strings.TrimLeft(s, " \t\r\n\v\f\x00\x01\x02\x03\x04\x05\x06\x07\x08\x0e\x0f\x10\x11\x12\x13\x14\x15\x16\x17\x18\x19\x1a\x1b\x1c\x1d\x1e\x1f\x7f\ufeff")
	if t == "" {
		return s, false
	}
	switch []rune(t)[0] {
	case '=', '@', '＝', '＠':
		return "'" + t, true
	case '+', '-', '＋', '－':
		if plainNumberRe.MatchString(t) {
			return s, false
		}
		return "'" + t, true
	}
	return s, false
}

// --- XXE / entity expansion ---

// checkXXE rejects XML/XHTML that declares entities or a DOCTYPE
// internal subset — the vectors for XXE and billion-laughs. A bare
// external DTD identifier (<!DOCTYPE html PUBLIC "..." "...">, the
// norm in EPUB XHTML) is allowed but reported, because nothing in
// this package (or encoding/xml) ever fetches it.
func (c *converter) checkXXE(part string, data []byte) error {
	upper := strings.ToUpper(string(data))
	if strings.Contains(upper, "<!ENTITY") {
		return fmt.Errorf("%w: %s declara entidades XML (<!ENTITY>); posible XXE/expansión de entidades", ErrUnsafe, part)
	}
	// DOCTYPE with an internal subset: <!DOCTYPE ... [ ... ]>
	if i := strings.Index(upper, "<!DOCTYPE"); i >= 0 {
		rest := upper[i:]
		end := strings.Index(rest, ">")
		subset := strings.Index(rest, "[")
		if subset >= 0 && (end < 0 || subset < end) {
			return fmt.Errorf("%w: %s trae un DOCTYPE con subconjunto interno; posible XXE/expansión de entidades", ErrUnsafe, part)
		}
		if strings.Contains(rest[:max(end, 0)], "SYSTEM") || strings.Contains(rest[:max(end, 0)], "PUBLIC") {
			c.loss(LossExternalDTD, "DOCTYPE con DTD externo en "+part+": no se descarga ni se resuelve")
		}
	}
	return nil
}

// --- Zip bomb / hostile archive ---

// zipArchive is a pre-scanned, bounded view of a ZIP-based file
// (DOCX/ODT/EPUB). Scanning happens before any decompression and
// uses the declared sizes; read() then re-checks the actual bytes
// against the same budget, so a lying header gains nothing.
type zipArchive struct {
	files     map[string]*zip.File
	order     []string
	lim       Limits
	readBytes int64
}

func (c *converter) scanZip(data []byte) (*zipArchive, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("%w: no es un ZIP válido (%v)", ErrCorrupt, err)
	}
	if len(zr.File) > c.lim.MaxZipEntries {
		return nil, fmt.Errorf("%w: el ZIP trae %d entradas y el límite es %d", ErrTooLarge, len(zr.File), c.lim.MaxZipEntries)
	}
	z := &zipArchive{files: map[string]*zip.File{}, lim: c.lim}
	var totalDeclared uint64
	for _, f := range zr.File {
		name := f.Name
		if name == "" || strings.HasPrefix(name, "/") || strings.Contains(name, "\\") ||
			path.Clean(name) != strings.TrimSuffix(name, "/") && !strings.HasSuffix(name, "/") ||
			strings.HasPrefix(path.Clean(name), "../") || path.Clean(name) == ".." ||
			(len(name) >= 2 && name[1] == ':') {
			return nil, fmt.Errorf("%w: entrada ZIP con ruta peligrosa %q", ErrUnsafe, name)
		}
		if _, dup := z.files[name]; dup {
			return nil, fmt.Errorf("%w: entrada ZIP duplicada %q", ErrUnsafe, name)
		}
		if f.Flags&0x1 != 0 {
			return nil, fmt.Errorf("%w: la entrada %q está cifrada con contraseña", ErrUnsupported, name)
		}
		if f.Method != zip.Store && f.Method != zip.Deflate {
			return nil, fmt.Errorf("%w: la entrada %q usa un método de compresión no soportado (%d)", ErrUnsupported, name, f.Method)
		}
		if f.UncompressedSize64 > uint64(c.lim.MaxEntryBytes) {
			return nil, fmt.Errorf("%w: la entrada %q descomprime a %d bytes y el límite por entrada es %d (posible zip bomb)",
				ErrTooLarge, name, f.UncompressedSize64, c.lim.MaxEntryBytes)
		}
		totalDeclared += f.UncompressedSize64
		if totalDeclared > uint64(c.lim.MaxUncompressedBytes) {
			return nil, fmt.Errorf("%w: el ZIP descomprime a más de %d bytes en total (posible zip bomb)",
				ErrTooLarge, c.lim.MaxUncompressedBytes)
		}
		// Ratio guard for large entries: a small text file may
		// legitimately compress 200:1; a multi-MiB one may not.
		if f.CompressedSize64 > 0 && f.UncompressedSize64 > 1<<20 {
			ratio := float64(f.UncompressedSize64) / float64(f.CompressedSize64)
			if ratio > c.lim.MaxCompressionRatio {
				return nil, fmt.Errorf("%w: la entrada %q comprime %.0f:1, sobre el límite %.0f:1 (posible zip bomb)",
					ErrTooLarge, name, ratio, c.lim.MaxCompressionRatio)
			}
		}
		z.files[name] = f
		z.order = append(z.order, name)
	}
	return z, nil
}

// read returns one entry's decompressed bytes within the total
// budget. Missing entries are not an error: ok=false.
func (z *zipArchive) read(name string) (data []byte, ok bool, err error) {
	f, present := z.files[name]
	if !present {
		return nil, false, nil
	}
	remaining := z.lim.MaxUncompressedBytes - z.readBytes
	if remaining <= 0 {
		return nil, false, fmt.Errorf("%w: presupuesto de descompresión agotado", ErrTooLarge)
	}
	rc, err := f.Open()
	if err != nil {
		return nil, false, fmt.Errorf("%w: no pude abrir %q (%v)", ErrCorrupt, name, err)
	}
	defer rc.Close()
	data, err = io.ReadAll(io.LimitReader(rc, remaining+1))
	if err != nil {
		return nil, false, fmt.Errorf("%w: no pude leer %q (%v)", ErrCorrupt, name, err)
	}
	if int64(len(data)) > remaining || int64(len(data)) > z.lim.MaxEntryBytes {
		return nil, false, fmt.Errorf("%w: la entrada %q descomprimió más de lo declarado o del límite", ErrTooLarge, name)
	}
	z.readBytes += int64(len(data))
	return data, true, nil
}

// countPrefix counts entries under a prefix (images, embeddings...).
func (z *zipArchive) countPrefix(prefix string) int {
	n := 0
	for name := range z.files {
		if strings.HasPrefix(name, prefix) && !strings.HasSuffix(name, "/") {
			n++
		}
	}
	return n
}

// has reports whether an entry exists.
func (z *zipArchive) has(name string) bool {
	_, ok := z.files[name]
	return ok
}

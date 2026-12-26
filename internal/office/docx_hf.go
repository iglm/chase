package office

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"sort"
	"strings"
)

const (
	docxHFMaxEntries    = 8192
	docxHFMaxPartBytes  = 2 << 20  // 2 MiB por cada header/footer XML
	docxHFMaxTotalBytes = 16 << 20 // 16 MiB acumulados descomprimidos
)

// ReadDOCXHeadersFooters lee de forma segura y acotada el texto de las entradas
// word/header*.xml y word/footer*.xml de un archivo .docx.
func ReadDOCXHeadersFooters(path string) (headers, footers []string, err error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: no es un ZIP válido (%v)", ErrCorrupt, err)
	}
	defer zr.Close()

	if len(zr.File) > docxHFMaxEntries {
		return nil, nil, fmt.Errorf("%w: el ZIP trae %d entradas y el límite es %d", ErrTooLarge, len(zr.File), docxHFMaxEntries)
	}

	var headerFiles, footerFiles []string
	byName := make(map[string]*zip.File)
	for _, f := range zr.File {
		name := strings.TrimPrefix(f.Name, "/")
		switch {
		case isDOCXPart(name, "word/header", ".xml"):
			if _, seen := byName[name]; !seen {
				headerFiles = append(headerFiles, name)
				byName[name] = f
			}
		case isDOCXPart(name, "word/footer", ".xml"):
			if _, seen := byName[name]; !seen {
				footerFiles = append(footerFiles, name)
				byName[name] = f
			}
		}
	}

	sort.Strings(headerFiles)
	sort.Strings(footerFiles)

	var totalRead int64
	readAll := func(names []string) ([]string, error) {
		var out []string
		for _, name := range names {
			text, n, err := readDOCXHFPart(byName[name], name, docxHFMaxTotalBytes-totalRead)
			if err != nil {
				return nil, err
			}
			totalRead += n
			if text != "" {
				out = append(out, text)
			}
		}
		return out, nil
	}

	if headers, err = readAll(headerFiles); err != nil {
		return nil, nil, err
	}
	if footers, err = readAll(footerFiles); err != nil {
		return nil, nil, err
	}
	return headers, footers, nil
}

func isDOCXPart(name, prefix, suffix string) bool {
	if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, suffix) {
		return false
	}
	mid := name[len(prefix) : len(name)-len(suffix)]
	return !strings.Contains(mid, "/")
}

func readDOCXHFPart(f *zip.File, name string, remaining int64) (string, int64, error) {
	if f.Flags&0x1 != 0 {
		return "", 0, fmt.Errorf("%w: %s está cifrado con contraseña", ErrCorrupt, name)
	}
	limit := int64(docxHFMaxPartBytes)
	if remaining < limit {
		limit = remaining
	}
	if limit <= 0 {
		return "", 0, fmt.Errorf("%w: los encabezados/pies superan el límite total de %d bytes", ErrTooLarge, docxHFMaxTotalBytes)
	}
	if f.UncompressedSize64 > uint64(limit) {
		return "", 0, fmt.Errorf("%w: la entrada %q descomprime a %d bytes y el límite disponible es %d", ErrTooLarge, name, f.UncompressedSize64, limit)
	}

	rc, err := f.Open()
	if err != nil {
		return "", 0, fmt.Errorf("%w: no pude abrir %s (%v)", ErrCorrupt, name, err)
	}
	defer rc.Close()

	lr := &io.LimitedReader{R: rc, N: limit + 1}
	text, err := extractDOCXPartText(lr, name)
	consumed := (limit + 1) - lr.N
	if consumed > limit {
		return "", consumed, fmt.Errorf("%w: la entrada %q supera el límite de %d bytes descomprimidos", ErrTooLarge, name, limit)
	}
	if err != nil {
		return "", consumed, err
	}
	return text, consumed, nil
}

func extractDOCXPartText(r io.Reader, name string) (string, error) {
	dec := xmlDecoderReader(r)
	var (
		lines  []string
		para   *strings.Builder
		tDepth int
	)
	flushPara := func() {
		if para == nil {
			return
		}
		if s := strings.Join(strings.Fields(para.String()), " "); s != "" {
			lines = append(lines, s)
		}
		para = nil
	}
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", fmt.Errorf("%w: XML ilegible en %s (%v)", ErrCorrupt, name, err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "p":
				flushPara()
				para = &strings.Builder{}
			case "t":
				tDepth++
				if para == nil {
					para = &strings.Builder{}
				}
			case "tab", "br", "cr":
				if para != nil {
					para.WriteByte(' ')
				}
			}
		case xml.CharData:
			if tDepth > 0 && para != nil {
				para.Write([]byte(t))
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "t":
				if tDepth > 0 {
					tDepth--
				}
			case "p":
				flushPara()
			}
		}
	}
	flushPara()
	return strings.Join(lines, "\n"), nil
}

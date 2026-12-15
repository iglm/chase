package library

import (
	"fmt"
	"strings"

	"github.com/iglm/chase/internal/bookread"
	"github.com/iglm/chase/internal/office"
)

// Extraction routing: one file's bytes -> one Document skeleton
// (Paths/SHA filled by the scanner). Book formats keep their
// chapters/pages as units; office spreadsheets keep sheets with row
// ranges; JSON/HTML/LOG flatten to a single text unit. Every reader
// error propagates to the scanner, which records it per file and
// moves on — extraction itself never decides policy.

func extractDocument(name, format string, data []byte, lim Limits) (*Document, error) {
	if isBookFormat(format) {
		return extractBook(name, format, data, lim)
	}
	return extractOffice(name, format, data, lim)
}

func extractBook(name, format string, data []byte, lim Limits) (*Document, error) {
	book, err := bookread.OpenBytes(name, data, bookread.WithLimits(bookread.Limits{
		MaxFileBytes: lim.MaxFileBytes,
		MaxChapters:  lim.MaxUnitsPerDoc,
		MaxTextBytes: lim.MaxDocTextBytes,
		ChunkRunes:   lim.ChunkRunes,
	}))
	if err != nil {
		return nil, err
	}
	kind := UnitChapter
	if format == "pdf" {
		kind = UnitPage
	}
	doc := &Document{
		Title:       book.Title,
		Author:      book.Author,
		Language:    book.Language,
		Format:      format,
		SizeBytes:   int64(len(data)),
		Words:       book.Words(),
		Quality:     book.Quality.Level,
		Truncated:   book.Truncated,
		Notes:       append([]string(nil), book.Notes...),
		SourceFicha: book.Ficha(),
	}
	if len(book.Quality.Warnings) > 0 {
		doc.Notes = append(doc.Notes, book.Quality.Warnings...)
	}
	for _, c := range book.Chapters {
		doc.Units = append(doc.Units, Unit{Index: c.Index, Title: c.Title, Kind: kind, Words: c.Words})
	}
	inUnit := map[int]int{}
	for _, ch := range book.Chunks() {
		doc.Chunks = append(doc.Chunks, Chunk{
			Index:       len(doc.Chunks),
			Unit:        ch.Chapter,
			UnitTitle:   ch.ChapterTitle,
			UnitKind:    kind,
			IndexInUnit: inUnit[ch.Chapter],
			Text:        ch.Text,
		})
		inUnit[ch.Chapter]++
	}
	if doc.Title == "" {
		doc.Title = titleFromFilename(name)
	}
	return doc, nil
}

func extractOffice(name, format string, data []byte, lim Limits) (*Document, error) {
	maxSheets := lim.MaxUnitsPerDoc
	if maxSheets > 256 {
		maxSheets = 256
	}
	odoc, err := office.NewReader(office.Limits{
		MaxFileBytes: lim.MaxFileBytes,
		MaxTextBytes: lim.MaxDocTextBytes,
		MaxSheets:    maxSheets,
	}).ExtractBytes(name, data)
	if err != nil {
		return nil, err
	}
	doc := &Document{
		Title:       titleFromFilename(name),
		Format:      format,
		SizeBytes:   int64(len(data)),
		Truncated:   odoc.Info.Truncated,
		Notes:       append([]string(nil), odoc.Info.Notes...),
		SourceFicha: odoc.Ficha(),
	}
	sheetFormats := format == "csv" || format == "tsv" || format == "xlsx" || format == "ods"
	if sheetFormats && len(odoc.Sheets) > 0 {
		for i, sheet := range odoc.Sheets {
			unit := Unit{Index: i + 1, Title: sheet.Name, Kind: UnitSheet, Rows: len(sheet.Rows)}
			chunks := chunkSheet(sheet, unit, lim.ChunkRunes)
			for _, ch := range chunks {
				unit.Words += len(strings.Fields(ch.Text))
				ch.Index = len(doc.Chunks)
				doc.Chunks = append(doc.Chunks, ch)
			}
			doc.Units = append(doc.Units, unit)
		}
	} else {
		// JSON / HTML / LOG (and a sheet file that produced no
		// sheets): the flattened text is the content. One text unit;
		// chunks preserve lines so snippets stay readable.
		title := "Texto"
		switch format {
		case "json":
			title = "Datos"
		case "html":
			title = "Página web"
		}
		unit := Unit{Index: 1, Title: title, Kind: UnitText}
		for i, piece := range splitText(odoc.Text, lim.ChunkRunes) {
			unit.Words += len(strings.Fields(piece))
			doc.Chunks = append(doc.Chunks, Chunk{
				Index:       len(doc.Chunks),
				Unit:        1,
				UnitTitle:   title,
				UnitKind:    UnitText,
				IndexInUnit: i,
				Text:        piece,
			})
		}
		if len(doc.Chunks) > 0 || strings.TrimSpace(odoc.Text) != "" {
			doc.Units = append(doc.Units, unit)
		}
	}
	for _, u := range doc.Units {
		doc.Words += u.Words
	}
	switch {
	case doc.Words == 0:
		doc.Quality = "sin texto"
	case doc.Truncated:
		doc.Quality = "parcial"
	default:
		doc.Quality = "buena"
	}
	return doc, nil
}

// chunkSheet groups sheet rows into chunks of at most maxRunes,
// keeping the 1-based row range each chunk covers. The header row
// (when the first row looks like labels) is repeated at the top of
// later chunks so a hit deep in the sheet still shows its columns;
// RowStart still names the first data row of the chunk. A single row
// longer than the budget is split, keeping its row number.
func chunkSheet(sheet office.Sheet, unit Unit, maxRunes int) []Chunk {
	header := ""
	if len(sheet.Rows) > 1 && looksLikeHeader(sheet.Rows[0]) {
		header = rowLine(sheet.Rows[0])
	}
	var out []Chunk
	var lines []string
	curRunes, rowStart, rowEnd := 0, 0, 0
	flush := func() {
		if len(lines) == 0 {
			return
		}
		text := strings.Join(lines, "\n")
		if header != "" && rowStart > 1 {
			text = header + "\n" + text
		}
		out = append(out, Chunk{
			Unit:        unit.Index,
			UnitTitle:   unit.Title,
			UnitKind:    UnitSheet,
			IndexInUnit: len(out),
			RowStart:    rowStart,
			RowEnd:      rowEnd,
			Text:        text,
		})
		lines = nil
		curRunes, rowStart, rowEnd = 0, 0, 0
	}
	for i, row := range sheet.Rows {
		line := rowLine(row)
		if strings.TrimSpace(strings.ReplaceAll(line, "|", "")) == "" {
			continue // blank row: skipped, numbering of the rest stays true
		}
		rowNum := i + 1
		for _, piece := range splitLongText(line, maxRunes) {
			n := len([]rune(piece))
			if curRunes > 0 && curRunes+1+n > maxRunes {
				flush()
			}
			if len(lines) == 0 {
				rowStart = rowNum
			}
			lines = append(lines, piece)
			curRunes += n + 1
			rowEnd = rowNum
		}
	}
	flush()
	return out
}

func rowLine(row []string) string {
	cells := make([]string, len(row))
	for i, c := range row {
		cells[i] = strings.Join(strings.Fields(c), " ")
	}
	for len(cells) > 0 && cells[len(cells)-1] == "" {
		cells = cells[:len(cells)-1]
	}
	return strings.Join(cells, " | ")
}

func looksLikeHeader(row []string) bool {
	for _, c := range row {
		c = strings.TrimSpace(c)
		if c == "" {
			continue
		}
		if _, ok := office.ParseNumber(c); !ok {
			return true
		}
	}
	return false
}

// splitText splits flattened text into chunks of at most maxRunes,
// preferring line/paragraph boundaries (same approach as bookread's
// chapter splitter, kept local because that one is unexported).
func splitText(text string, maxRunes int) []string {
	text = strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n"))
	if text == "" {
		return nil
	}
	var out []string
	var cur strings.Builder
	curRunes := 0
	flush := func() {
		if s := strings.TrimSpace(cur.String()); s != "" {
			out = append(out, s)
		}
		cur.Reset()
		curRunes = 0
	}
	for _, para := range strings.Split(text, "\n") {
		para = strings.TrimSpace(para)
		if para == "" {
			continue
		}
		for _, piece := range splitLongText(para, maxRunes) {
			n := len([]rune(piece))
			if curRunes > 0 && curRunes+1+n > maxRunes {
				flush()
			}
			if curRunes > 0 {
				cur.WriteByte('\n')
				curRunes++
			}
			cur.WriteString(piece)
			curRunes += n
		}
	}
	flush()
	return out
}

// splitLongText breaks one line into pieces of at most maxRunes,
// preferring the last sentence/space boundary past 60% of the budget.
func splitLongText(s string, maxRunes int) []string {
	var out []string
	for len([]rune(s)) > maxRunes {
		r := []rune(s)
		cut := maxRunes
		floor := maxRunes * 3 / 5
		for k := maxRunes - 1; k >= floor; k-- {
			if r[k] == '.' || r[k] == ';' || r[k] == ' ' {
				cut = k + 1
				break
			}
		}
		out = append(out, strings.TrimSpace(string(r[:cut])))
		s = strings.TrimSpace(string(r[cut:]))
	}
	if s != "" {
		out = append(out, s)
	}
	return out
}

// where renders the citable location inside a document, Spanish:
// "p. 12", "cap. 3 «La siembra»", "hoja «Ventas», filas 4–9",
// "texto". Shared by search hits and summary sentences.
func where(unitKind string, unit int, unitTitle string, rowStart, rowEnd int) string {
	switch unitKind {
	case UnitPage:
		return fmt.Sprintf("p. %d", unit)
	case UnitSheet:
		if rowStart > 0 && rowEnd > rowStart {
			return fmt.Sprintf("hoja «%s», filas %d–%d", unitTitle, rowStart, rowEnd)
		}
		if rowStart > 0 {
			return fmt.Sprintf("hoja «%s», fila %d", unitTitle, rowStart)
		}
		return fmt.Sprintf("hoja «%s»", unitTitle)
	case UnitText:
		if unitTitle != "" {
			return strings.ToLower(unitTitle)
		}
		return "texto"
	default: // chapter
		if unitTitle != "" {
			return fmt.Sprintf("cap. %d «%s»", unit, unitTitle)
		}
		return fmt.Sprintf("cap. %d", unit)
	}
}

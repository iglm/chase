package desktopbackend

import (
	"archive/zip"
	"bytes"
	"compress/zlib"
	"encoding/csv"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// VistaPrevia es el resultado de previsualizar un archivo en el panel (D18),
// con cita de página/hoja/fila para poder referenciarlo en respuestas.
type VistaPrevia struct {
	Tipo    string   `json:"tipo"` // pdf, excel, gpx, csv, texto
	Resumen string   `json:"resumen"`
	Lineas  []string `json:"lineas"` // contenido citado, acotado
	Citas   []string `json:"citas"`  // p. ej. "hoja Datos fila 3", "página 1"
}

const maxLineasPreview = 200

// Previsualizar detecta el tipo por extensión y contenido y extrae una vista
// acotada sin cargar archivos enormes enteros en la UI (filas limitadas).
func Previsualizar(nombre string, datos []byte) (VistaPrevia, error) {
	ext := strings.ToLower(filepath.Ext(nombre))
	switch {
	case ext == ".pdf" || bytes.HasPrefix(datos, []byte("%PDF")):
		return previewPDF(datos)
	case ext == ".xlsx":
		return previewXLSX(datos)
	case ext == ".gpx":
		return previewGPX(datos)
	case ext == ".csv":
		return previewCSV(datos)
	case ext == ".md" || ext == ".txt" || ext == "":
		return previewTexto(datos), nil
	default:
		return VistaPrevia{}, fmt.Errorf("sin vista previa para %s", ext)
	}
}

func previewTexto(datos []byte) VistaPrevia {
	lineas := partirLineas(string(datos))
	total := len(lineas)
	if len(lineas) > maxLineasPreview {
		lineas = lineas[:maxLineasPreview]
	}
	return VistaPrevia{Tipo: "texto", Resumen: fmt.Sprintf("%d líneas", total), Lineas: lineas}
}

func previewCSV(datos []byte) (VistaPrevia, error) {
	r := csv.NewReader(bytes.NewReader(datos))
	var lineas, citas []string
	fila := 0
	for len(lineas) < maxLineasPreview {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return VistaPrevia{}, err
		}
		fila++
		lineas = append(lineas, strings.Join(rec, " | "))
		citas = append(citas, fmt.Sprintf("fila %d", fila))
	}
	return VistaPrevia{Tipo: "csv", Resumen: fmt.Sprintf("csv, %d filas mostradas", fila), Lineas: lineas, Citas: citas}, nil
}

var (
	rePaginasPDF = regexp.MustCompile(`/Type\s*/Page[^s]`)
	reTextoPDF   = regexp.MustCompile(`\(([^()]*)\)\s*Tj`)
	reStream     = regexp.MustCompile(`(?s)stream\r?\n(.*?)endstream`)
)

// previewPDF cuenta páginas y extrae texto de los streams (FlateDecode o
// planos) con operadores Tj. Es núcleo: no rinde la página como imagen.
func previewPDF(datos []byte) (VistaPrevia, error) {
	if !bytes.HasPrefix(datos, []byte("%PDF")) {
		return VistaPrevia{}, errors.New("no es un PDF")
	}
	paginas := len(rePaginasPDF.FindAll(datos, -1))
	var lineas, citas []string
	for i, m := range reStream.FindAllSubmatch(datos, -1) {
		contenido := m[1]
		if zr, err := zlib.NewReader(bytes.NewReader(bytes.TrimSpace(contenido))); err == nil {
			if dec, err := io.ReadAll(io.LimitReader(zr, 1<<20)); err == nil {
				contenido = dec
			}
			zr.Close()
		}
		for _, t := range reTextoPDF.FindAllSubmatch(contenido, -1) {
			if len(lineas) >= maxLineasPreview {
				break
			}
			lineas = append(lineas, string(t[1]))
			citas = append(citas, fmt.Sprintf("página %d", i+1))
		}
	}
	if paginas == 0 && len(lineas) > 0 {
		paginas = 1
	}
	return VistaPrevia{Tipo: "pdf", Resumen: fmt.Sprintf("PDF de %d páginas, %d líneas de texto extraídas", paginas, len(lineas)), Lineas: lineas, Citas: citas}, nil
}

// --- XLSX: zip con XML (sharedStrings + hojas), sin dependencias ---

type sst struct {
	Items []struct {
		T string `xml:"t"`
	} `xml:"si"`
}
type hojaXML struct {
	Filas []struct {
		Num    int `xml:"r,attr"`
		Celdas []struct {
			Ref  string `xml:"r,attr"`
			Tipo string `xml:"t,attr"`
			V    string `xml:"v"`
			IS   struct {
				T string `xml:"t"`
			} `xml:"is"`
		} `xml:"c"`
	} `xml:"sheetData>row"`
}
type workbookXML struct {
	Hojas []struct {
		Nombre string `xml:"name,attr"`
	} `xml:"sheets>sheet"`
}

func leerZip(z *zip.Reader, nombre string) ([]byte, bool) {
	for _, f := range z.File {
		if f.Name == nombre {
			rc, err := f.Open()
			if err != nil {
				return nil, false
			}
			defer rc.Close()
			b, err := io.ReadAll(io.LimitReader(rc, 64<<20))
			return b, err == nil
		}
	}
	return nil, false
}

// previewXLSX lee la primera hoja acotando filas (un Excel de 200.000 filas
// no se vuelca entero) y cita hoja y fila por línea (D18).
func previewXLSX(datos []byte) (VistaPrevia, error) {
	z, err := zip.NewReader(bytes.NewReader(datos), int64(len(datos)))
	if err != nil {
		return VistaPrevia{}, fmt.Errorf("xlsx ilegible: %w", err)
	}
	var compartidas []string
	if b, ok := leerZip(z, "xl/sharedStrings.xml"); ok {
		var s sst
		if xml.Unmarshal(b, &s) == nil {
			for _, it := range s.Items {
				compartidas = append(compartidas, it.T)
			}
		}
	}
	nombreHoja := "Hoja1"
	if b, ok := leerZip(z, "xl/workbook.xml"); ok {
		var wb workbookXML
		if xml.Unmarshal(b, &wb) == nil && len(wb.Hojas) > 0 {
			nombreHoja = wb.Hojas[0].Nombre
		}
	}
	b, ok := leerZip(z, "xl/worksheets/sheet1.xml")
	if !ok {
		return VistaPrevia{}, errors.New("xlsx sin hoja sheet1")
	}
	var hoja hojaXML
	if err := xml.Unmarshal(b, &hoja); err != nil {
		return VistaPrevia{}, err
	}
	var lineas, citas []string
	for _, fila := range hoja.Filas {
		if len(lineas) >= maxLineasPreview {
			break
		}
		var celdas []string
		for _, c := range fila.Celdas {
			v := c.V
			if c.Tipo == "s" {
				if idx, err := strconv.Atoi(v); err == nil && idx >= 0 && idx < len(compartidas) {
					v = compartidas[idx]
				}
			} else if c.Tipo == "inlineStr" {
				v = c.IS.T
			}
			celdas = append(celdas, v)
		}
		lineas = append(lineas, strings.Join(celdas, " | "))
		citas = append(citas, fmt.Sprintf("hoja %s fila %d", nombreHoja, fila.Num))
	}
	return VistaPrevia{Tipo: "excel", Resumen: fmt.Sprintf("hoja %s, %d filas en total, %d mostradas", nombreHoja, len(hoja.Filas), len(lineas)), Lineas: lineas, Citas: citas}, nil
}

// --- GPX ---

type gpxXML struct {
	Puntos []struct {
		Lat float64 `xml:"lat,attr"`
		Lon float64 `xml:"lon,attr"`
		Ele float64 `xml:"ele"`
	} `xml:"trk>trkseg>trkpt"`
	Nombre string `xml:"trk>name"`
}

func previewGPX(datos []byte) (VistaPrevia, error) {
	var g gpxXML
	if err := xml.Unmarshal(datos, &g); err != nil {
		return VistaPrevia{}, fmt.Errorf("gpx ilegible: %w", err)
	}
	if len(g.Puntos) == 0 {
		return VistaPrevia{}, errors.New("gpx sin puntos de track")
	}
	minEle, maxEle := g.Puntos[0].Ele, g.Puntos[0].Ele
	for _, p := range g.Puntos {
		if p.Ele < minEle {
			minEle = p.Ele
		}
		if p.Ele > maxEle {
			maxEle = p.Ele
		}
	}
	primero, ultimo := g.Puntos[0], g.Puntos[len(g.Puntos)-1]
	lineas := []string{
		fmt.Sprintf("inicio %.6f,%.6f elev %.0f m", primero.Lat, primero.Lon, primero.Ele),
		fmt.Sprintf("fin %.6f,%.6f elev %.0f m", ultimo.Lat, ultimo.Lon, ultimo.Ele),
	}
	return VistaPrevia{
		Tipo:    "gpx",
		Resumen: fmt.Sprintf("track %q: %d puntos, elevación %.0f–%.0f m", g.Nombre, len(g.Puntos), minEle, maxEle),
		Lineas:  lineas,
		Citas:   []string{"punto 1", fmt.Sprintf("punto %d", len(g.Puntos))},
	}, nil
}

package office

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

// PowerPoint .pptx básico (capacidad 8): diapositivas 16:9 con
// título y viñetas, lectura de título y texto por diapositiva en
// orden de presentación. Fuera: imágenes, formas, gráficos,
// animaciones, notas del orador y temas complejos (se escribe un
// tema mínimo propio).

type Diapositiva struct {
	Titulo  string
	Vinetas []string
}

type Presentacion struct {
	Titulo       string
	Diapositivas []Diapositiva
}

const (
	nsP = `xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main"`
	nsA = `xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"`
	nsR = `xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"`
)

func EscribirPresentacion(w io.Writer, pres Presentacion) error {
	if len(pres.Diapositivas) == 0 {
		return fmt.Errorf("pptx: sin diapositivas")
	}
	zw := zip.NewWriter(w)
	escribir := func(nombre, contenido string) error {
		f, err := zw.Create(nombre)
		if err != nil {
			return err
		}
		_, err = io.WriteString(f, contenido)
		return err
	}
	var tipos strings.Builder
	tipos.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
		`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
		`<Default Extension="xml" ContentType="application/xml"/>` +
		`<Override PartName="/ppt/presentation.xml" ContentType="application/vnd.openxmlformats-officedocument.presentationml.presentation.main+xml"/>` +
		`<Override PartName="/ppt/slideMasters/slideMaster1.xml" ContentType="application/vnd.openxmlformats-officedocument.presentationml.slideMaster+xml"/>` +
		`<Override PartName="/ppt/slideLayouts/slideLayout1.xml" ContentType="application/vnd.openxmlformats-officedocument.presentationml.slideLayout+xml"/>` +
		`<Override PartName="/ppt/theme/theme1.xml" ContentType="application/vnd.openxmlformats-officedocument.theme+xml"/>` +
		`<Override PartName="/docProps/core.xml" ContentType="application/vnd.openxmlformats-package.core-properties+xml"/>`)
	for i := range pres.Diapositivas {
		fmt.Fprintf(&tipos, `<Override PartName="/ppt/slides/slide%d.xml" ContentType="application/vnd.openxmlformats-officedocument.presentationml.slide+xml"/>`, i+1)
	}
	tipos.WriteString(`</Types>`)

	var presXML, presRels strings.Builder
	presXML.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?><p:presentation ` + nsP + ` ` + nsR + `>` +
		`<p:sldMasterIdLst><p:sldMasterId id="2147483648" r:id="rId1"/></p:sldMasterIdLst><p:sldIdLst>`)
	presRels.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
		`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/slideMaster" Target="slideMasters/slideMaster1.xml"/>`)
	for i := range pres.Diapositivas {
		fmt.Fprintf(&presXML, `<p:sldId id="%d" r:id="rId%d"/>`, 256+i, i+2)
		fmt.Fprintf(&presRels, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/slide" Target="slides/slide%d.xml"/>`, i+2, i+1)
	}
	presXML.WriteString(`</p:sldIdLst><p:sldSz cx="12192000" cy="6858000" type="screen16x9"/></p:presentation>`)
	presRels.WriteString(`</Relationships>`)

	partes := []struct{ nombre, contenido string }{
		{"[Content_Types].xml", tipos.String()},
		{"_rels/.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
			`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="ppt/presentation.xml"/>` +
			`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties" Target="docProps/core.xml"/></Relationships>`},
		{"docProps/core.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
			`<cp:coreProperties xmlns:cp="http://schemas.openxmlformats.org/package/2006/metadata/core-properties" xmlns:dc="http://purl.org/dc/elements/1.1/">` +
			`<dc:title>` + escaparXML(pres.Titulo) + `</dc:title></cp:coreProperties>`},
		{"ppt/presentation.xml", presXML.String()},
		{"ppt/_rels/presentation.xml.rels", presRels.String()},
		{"ppt/slideMasters/slideMaster1.xml", masterXML()},
		{"ppt/slideMasters/_rels/slideMaster1.xml.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
			`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/slideLayout" Target="../slideLayouts/slideLayout1.xml"/>` +
			`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/theme" Target="../theme/theme1.xml"/></Relationships>`},
		{"ppt/slideLayouts/slideLayout1.xml", layoutXML()},
		{"ppt/slideLayouts/_rels/slideLayout1.xml.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
			`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/slideMaster" Target="../slideMasters/slideMaster1.xml"/></Relationships>`},
		{"ppt/theme/theme1.xml", temaXML()},
	}
	for _, p := range partes {
		if err := escribir(p.nombre, p.contenido); err != nil {
			return err
		}
	}
	for i, d := range pres.Diapositivas {
		if err := escribir(fmt.Sprintf("ppt/slides/slide%d.xml", i+1), diapositivaXML(d)); err != nil {
			return err
		}
		if err := escribir(fmt.Sprintf("ppt/slides/_rels/slide%d.xml.rels", i+1),
			`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`+
				`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`+
				`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/slideLayout" Target="../slideLayouts/slideLayout1.xml"/></Relationships>`); err != nil {
			return err
		}
	}
	return zw.Close()
}

func formaTexto(id int, nombre, tipoPH string, idx int, x, y, cx, cy int, parrafos []string, tam int, negrita bool) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, `<p:sp><p:nvSpPr><p:cNvPr id="%d" name="%s"/><p:cNvSpPr/><p:nvPr>`, id, nombre)
	if tipoPH != "" {
		if idx >= 0 {
			fmt.Fprintf(&sb, `<p:ph type="%s" idx="%d"/>`, tipoPH, idx)
		} else {
			fmt.Fprintf(&sb, `<p:ph type="%s"/>`, tipoPH)
		}
	}
	sb.WriteString(`</p:nvPr></p:nvSpPr>`)
	fmt.Fprintf(&sb, `<p:spPr><a:xfrm><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/></a:xfrm>`+
		`<a:prstGeom prst="rect"><a:avLst/></a:prstGeom></p:spPr>`, x, y, cx, cy)
	sb.WriteString(`<p:txBody><a:bodyPr wrap="square"><a:normAutofit/></a:bodyPr><a:lstStyle/>`)
	if len(parrafos) == 0 {
		parrafos = []string{""}
	}
	for _, p := range parrafos {
		b := ""
		if negrita {
			b = ` b="1"`
		}
		fmt.Fprintf(&sb, `<a:p><a:r><a:rPr lang="es-CO" sz="%d"%s/><a:t>%s</a:t></a:r></a:p>`,
			tam, b, escaparXML(p))
	}
	sb.WriteString(`</p:txBody></p:sp>`)
	return sb.String()
}

func diapositivaXML(d Diapositiva) string {
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<p:sld ` + nsP + ` ` + nsA + ` ` + nsR + `><p:cSld><p:spTree>` +
		`<p:nvGrpSpPr><p:cNvPr id="1" name=""/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr>` +
		`<p:grpSpPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="0" cy="0"/><a:chOff x="0" y="0"/><a:chExt cx="0" cy="0"/></a:xfrm></p:grpSpPr>` +
		formaTexto(2, "Title", "title", -1, 685800, 457200, 10820400, 1143000, []string{d.Titulo}, 3200, true) +
		formaTexto(3, "Content", "body", 1, 685800, 1828800, 10820400, 4114800, d.Vinetas, 2000, false) +
		`</p:spTree></p:cSld></p:sld>`
}

func masterXML() string {
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<p:sldMaster ` + nsP + ` ` + nsA + ` ` + nsR + `><p:cSld><p:spTree>` +
		`<p:nvGrpSpPr><p:cNvPr id="1" name=""/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr>` +
		`<p:grpSpPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="0" cy="0"/><a:chOff x="0" y="0"/><a:chExt cx="0" cy="0"/></a:xfrm></p:grpSpPr>` +
		formaTexto(2, "Title", "title", -1, 685800, 457200, 10820400, 1143000, []string{"Título"}, 3200, true) +
		formaTexto(3, "Content", "body", 1, 685800, 1828800, 10820400, 4114800, []string{"Texto"}, 2000, false) +
		`</p:spTree></p:cSld>` +
		`<p:clrMap bg1="lt1" tx1="dk1" bg2="lt2" tx2="dk2" accent1="accent1" accent2="accent2" accent3="accent3" accent4="accent4" accent5="accent5" accent6="accent6" hlink="hlink" folHlink="folHlink"/>` +
		`<p:sldLayoutIdLst><p:sldLayoutId id="2147483649" r:id="rId1"/></p:sldLayoutIdLst>` +
		`<p:txStyles><p:titleStyle/><p:bodyStyle/><p:otherStyle/></p:txStyles></p:sldMaster>`
}

func layoutXML() string {
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<p:sldLayout ` + nsP + ` ` + nsA + ` ` + nsR + ` type="titleAndContent"><p:cSld name="Title and Content"><p:spTree>` +
		`<p:nvGrpSpPr><p:cNvPr id="1" name=""/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr>` +
		`<p:grpSpPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="0" cy="0"/><a:chOff x="0" y="0"/><a:chExt cx="0" cy="0"/></a:xfrm></p:grpSpPr>` +
		formaTexto(2, "Title", "title", -1, 685800, 457200, 10820400, 1143000, []string{"Título"}, 3200, true) +
		formaTexto(3, "Content", "body", 1, 685800, 1828800, 10820400, 4114800, []string{"Texto"}, 2000, false) +
		`</p:spTree></p:cSld></p:sldLayout>`
}

func temaXML() string {
	return `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
		`<a:theme ` + nsA + ` name="Chase"><a:themeElements>` +
		`<a:clrScheme name="Chase">` +
		`<a:dk1><a:sysClr val="windowText" lastClr="000000"/></a:dk1>` +
		`<a:lt1><a:sysClr val="window" lastClr="FFFFFF"/></a:lt1>` +
		`<a:dk2><a:srgbClr val="1F3864"/></a:dk2><a:lt2><a:srgbClr val="D9E2F3"/></a:lt2>` +
		`<a:accent1><a:srgbClr val="2E75B6"/></a:accent1><a:accent2><a:srgbClr val="548235"/></a:accent2>` +
		`<a:accent3><a:srgbClr val="BF8F00"/></a:accent3><a:accent4><a:srgbClr val="833C00"/></a:accent4>` +
		`<a:accent5><a:srgbClr val="375623"/></a:accent5><a:accent6><a:srgbClr val="7F6000"/></a:accent6>` +
		`<a:hlink><a:srgbClr val="0563C1"/></a:hlink><a:folHlink><a:srgbClr val="954F72"/></a:folHlink></a:clrScheme>` +
		`<a:fontScheme name="Chase"><a:majorFont><a:latin typeface="Calibri"/></a:majorFont>` +
		`<a:minorFont><a:latin typeface="Calibri"/></a:minorFont></a:fontScheme>` +
		`<a:fmtScheme name="Chase">` +
		`<a:fillStyleLst><a:solidFill><a:schemeClr val="phClr"/></a:solidFill>` +
		`<a:solidFill><a:schemeClr val="phClr"/></a:solidFill><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:fillStyleLst>` +
		`<a:lnStyleLst><a:ln w="9525"><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:ln>` +
		`<a:ln w="9525"><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:ln>` +
		`<a:ln w="9525"><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:ln></a:lnStyleLst>` +
		`<a:effectStyleLst><a:effectStyle><a:effectLst/></a:effectStyle>` +
		`<a:effectStyle><a:effectLst/></a:effectStyle><a:effectStyle><a:effectLst/></a:effectStyle></a:effectStyleLst>` +
		`<a:bgFillStyleLst><a:solidFill><a:schemeClr val="phClr"/></a:solidFill>` +
		`<a:solidFill><a:schemeClr val="phClr"/></a:solidFill><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:bgFillStyleLst>` +
		`</a:fmtScheme></a:themeElements></a:theme>`
}

// LeerPresentacion devuelve título y viñetas por diapositiva, en el
// orden declarado en presentation.xml (no el numérico de archivo).
func LeerPresentacion(datos []byte) (*Presentacion, error) {
	archivos, err := leerZip(datos)
	if err != nil {
		return nil, fmt.Errorf("pptx: %w", err)
	}
	rels := relaciones(archivos, "ppt/_rels/presentation.xml.rels", "ppt")
	var rutas []string
	if presXML, ok := archivos["ppt/presentation.xml"]; ok {
		dec := xml.NewDecoder(bytes.NewReader(presXML))
		enLista := false
		for {
			tok, err := dec.Token()
			if err != nil {
				break
			}
			switch t := tok.(type) {
			case xml.StartElement:
				if t.Name.Local == "sldIdLst" {
					enLista = true
				} else if t.Name.Local == "sldId" && enLista {
					// id="256" y r:id="rId2" comparten nombre local;
					// el de relación lleva espacio de nombres.
					rid := ""
					for _, a := range t.Attr {
						if a.Name.Local == "id" && a.Name.Space != "" {
							rid = a.Value
						}
					}
					if ruta, ok := rels[rid]; ok {
						rutas = append(rutas, ruta)
					}
				}
			case xml.EndElement:
				if t.Name.Local == "sldIdLst" {
					enLista = false
				}
			}
		}
	}
	if len(rutas) == 0 {
		for nombre := range archivos {
			if strings.HasPrefix(nombre, "ppt/slides/slide") && strings.HasSuffix(nombre, ".xml") {
				rutas = append(rutas, nombre)
			}
		}
		sort.Slice(rutas, func(i, j int) bool { return numeroSlide(rutas[i]) < numeroSlide(rutas[j]) })
	}
	if len(rutas) == 0 {
		return nil, fmt.Errorf("pptx: sin diapositivas")
	}
	pres := &Presentacion{}
	for _, ruta := range rutas {
		contenido, ok := archivos[ruta]
		if !ok {
			continue
		}
		pres.Diapositivas = append(pres.Diapositivas, leerDiapositiva(contenido))
	}
	if len(pres.Diapositivas) > 0 {
		pres.Titulo = pres.Diapositivas[0].Titulo
	}
	return pres, nil
}

func numeroSlide(ruta string) int {
	base := ruta[strings.LastIndex(ruta, "/")+1:]
	n, _ := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(base, "slide"), ".xml"))
	return n
}

func leerDiapositiva(contenido []byte) Diapositiva {
	var d Diapositiva
	dec := xml.NewDecoder(bytes.NewReader(contenido))
	// Forma actual: tipo de placeholder y sus párrafos.
	tipoPH := ""
	var parrafos []string
	enForma := 0
	var parrafo strings.Builder
	enParrafo, enTexto := false, false
	cerrarForma := func() {
		limpios := parrafos[:0]
		for _, p := range parrafos {
			if strings.TrimSpace(p) != "" {
				limpios = append(limpios, strings.TrimSpace(p))
			}
		}
		if tipoPH == "title" || tipoPH == "ctrTitle" {
			d.Titulo = strings.Join(limpios, " ")
		} else {
			d.Vinetas = append(d.Vinetas, limpios...)
		}
		parrafos = nil
		tipoPH = ""
	}
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "sp", "graphicFrame":
				if enForma == 0 {
					tipoPH = ""
					parrafos = nil
				}
				enForma++
			case "ph":
				tipoPH = atributo(t, "type")
			case "p":
				enParrafo = true
				parrafo.Reset()
			case "t":
				enTexto = true
			}
		case xml.CharData:
			if enTexto && enParrafo {
				parrafo.WriteString(string(t))
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "t":
				enTexto = false
			case "p":
				if enParrafo {
					parrafos = append(parrafos, parrafo.String())
				}
				enParrafo = false
			case "sp", "graphicFrame":
				enForma--
				if enForma == 0 {
					cerrarForma()
				}
			}
		}
	}
	return d
}

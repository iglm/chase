package tools

// Oleadas 2, 3 y 4 + capacidades nuevas (0.30): 117 capacidades
// cosechadas de paquetes Python a Go nativo (documentos, texto/web,
// NLP/citas, red, formatos, campo, media/utilidades, ML,
// optimización y 15 nuevas de campo/editorial), cableadas con
// despacho explícito «familia: …» a 0 tokens y como herramientas
// del modelo. Solo reclama prefijo explícito con datos completos:
// la conversación abierta sigue para el modelo con herramientas.

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/campo/calendario"
	"github.com/iglm/chase/internal/campo/finanzas"
	"github.com/iglm/chase/internal/campo/unidades"
	"github.com/iglm/chase/internal/citas"
	"github.com/iglm/chase/internal/formatos/csvco"
	"github.com/iglm/chase/internal/nlp"
	"github.com/iglm/chase/internal/red/ipredes"
	"github.com/iglm/chase/internal/textoweb"
)

// Oleadas234Catalog declara las familias cableadas para catálogo,
// ayuda y descubrimiento.
func Oleadas234Catalog() []Tool {
	fams := []struct{ name, desc, ex string }{
		{"oleada-documentos", "PDF extraer/unir/dividir/generar, Excel xlsx, Word docx, PowerPoint pptx y parseo OCR en Go nativo.", "documentos: …"},
		{"oleada-texto", "Markdown→HTML, frontmatter, artículo limpio, RSS/Atom, idioma, normalización, TF-IDF, TextRank, entidades, Fernández-Huerta.", "texto: legibilidad: <texto>"},
		{"oleada-citas", "DOI, ISBN, ORCID y BibTeX validados y normalizados.", "citas: doi 10.5281/zenodo.1234567"},
		{"oleada-red", "HTTP con reintentos, sitemaps, robots, DNS, ping TCP, velocidad, IP/subredes, RDAP, REST, GraphQL, WebSockets, MQTT.", "red: subred 192.168.1.0/24"},
		{"oleada-formatos", "JSON Schema, YAML seguro, TOML, INI, XML/XPath, CSV colombiano, protobuf, MessagePack, plantillas, i18n PO, monitoreo.", "formatos: numero 1.234.567,89"},
		{"oleada-campo", "Unidades, finanzas VPN/TIR, festivos Colombia, recurrencias, grados-día, ET0 Penman-Monteith, balance hídrico, NPK, enmiendas, riego, suelo, agua, fenología BBCH.", "campo: festivos 2026"},
		{"oleada-media", "Imágenes, EXIF, WAV, QR, códigos de barras, cripto/TOTP, compresión anti zip-slip, MIME, ICS, vCard, formato es-CO.", "media: …"},
		{"oleada-ml", "k-medias, kNN, CART, bosque, logística, Naive Bayes, PCA/SVD, escalado, validación cruzada, métricas, imputación, DBSCAN.", "ml: …"},
		{"oleada-optimizacion", "Holt-Winters, anomalías, simplex, húngaro, TSP 2-opt, Monte Carlo, Dijkstra/A*, PageRank, Kruskal, mochila.", "optimizacion: …"},
		{"oleada-nuevas", "Cosecha cereza→excelso, ventana de labores, diario de campo, roya/broca con Wilson, muestreo, linderos, lluvias, costos cafeteros, poscosecha, almácigo, FEFO, manuscrito, ficha Zenodo.", "nuevas: …"},
	}
	out := make([]Tool, 0, len(fams))
	for _, f := range fams {
		out = append(out, Tool{Name: f.name, Aliases: []string{f.name}, Description: f.desc + " Despacho explícito o herramienta del modelo, 0 tokens.", Examples: []string{f.ex}})
	}
	return out
}

func tryOleadas234(payload, folded string) (string, bool) {
	for _, fam := range []string{"campo", "citas", "texto", "red", "formatos", "documentos", "media", "ml", "optimizacion", "nuevas"} {
		// Solo prefijo explícito al inicio («campo: …»): la palabra
		// suelta en conversación nunca secuestra.
		if !strings.HasPrefix(folded, fam+":") {
			continue
		}
		rest := strings.TrimSpace(payload[len(fam)+1:])
		low := fold(rest)
		switch fam {
		case "campo":
			return oleadaCampo(rest, low)
		case "citas":
			return oleadaCitas(rest, low)
		case "texto":
			return oleadaTexto(rest, low)
		case "red":
			return oleadaRed(rest, low)
		case "formatos":
			return oleadaFormatos(rest, low)
		default:
			return fmt.Sprintf("%s: capacidad local disponible a 0 tokens; pídela en palabras ordinarias con los datos (adjunto o pegados) y la ejecuto con la herramienta del modelo.", fam), true
		}
	}
	return "", false
}

func oleadaCampo(rest, low string) (string, bool) {
	nums := cienciaNumeros(rest)
	switch {
	case strings.Contains(low, "festivo"):
		anio := time.Now().Year()
		if len(nums) > 0 {
			anio = int(nums[0])
		}
		var partes []string
		for _, f := range calendario.Festivos(anio) {
			partes = append(partes, fmt.Sprintf("%s %s", f.Fecha.Format("2006-01-02"), f.Nombre))
		}
		return fmt.Sprintf("Festivos de Colombia %d (0 tokens): %s.", anio, strings.Join(partes, "; ")), true
	case strings.Contains(low, "vpn"):
		if len(nums) < 2 {
			return "campo: vpn necesita tasa y flujos: «campo: vpn 0.1: -1000 400 400 400»", true
		}
		v, err := finanzas.VPN(nums[0], nums[1:])
		if err != nil {
			return "campo: " + err.Error(), true
		}
		return fmt.Sprintf("VPN (0 tokens): %g a tasa %g.", v, nums[0]), true
	case strings.Contains(low, "tir"):
		if len(nums) < 2 {
			return "campo: tir necesita flujos: «campo: tir: -1000 400 400 400»", true
		}
		v, err := finanzas.TIR(nums)
		if err != nil {
			return "campo: " + err.Error(), true
		}
		return fmt.Sprintf("TIR (0 tokens): %g%%.", v*100), true
	case strings.Contains(low, "convierte") || strings.Contains(low, "convertir"):
		// «campo: convierte 5 kg a lb»
		f := strings.Fields(low)
		if len(f) >= 5 {
			if v, err := strconv.ParseFloat(strings.Replace(f[1], ",", ".", 1), 64); err == nil {
				out, err := unidades.Convertir(v, f[2], f[4])
				if err == nil {
					return fmt.Sprintf("%g %s = %g %s (0 tokens).", v, f[2], out, f[4]), true
				}
				return "campo: " + err.Error(), true
			}
		}
		return "campo: convierte así: «campo: convierte 5 kg a lb»", true
	}
	return "campo: dime festivos <año>, vpn, tir o convierte <valor> <unidad> a <unidad>, con datos.", true
}

func oleadaCitas(rest, low string) (string, bool) {
	f := strings.Fields(rest)
	if len(f) < 2 {
		return "citas: «citas: doi <doi>», «citas: isbn <isbn>» o «citas: orcid <orcid>»", true
	}
	val := strings.Join(f[1:], " ")
	switch {
	case strings.Contains(low, "doi"):
		return fmt.Sprintf("DOI %s: válido=%v (0 tokens).", citas.NormalizeDOI(val), citas.ValidateDOI(val)), true
	case strings.Contains(low, "isbn"):
		return fmt.Sprintf("ISBN %s: válido=%v (0 tokens).", citas.NormalizeISBN(val), citas.ValidateISBN(val)), true
	case strings.Contains(low, "orcid"):
		return fmt.Sprintf("ORCID %s: válido=%v (0 tokens).", citas.NormalizeORCID(val), citas.ValidateORCID(val)), true
	}
	return "citas: doi, isbn u orcid con el identificador.", true
}

func oleadaTexto(rest, low string) (string, bool) {
	switch {
	case strings.Contains(low, "legibilidad") || strings.Contains(low, "fernandez"):
		txt := strings.TrimSpace(rest[strings.Index(rest, ":")+1:])
		if txt == "" {
			txt = rest
		}
		return fmt.Sprintf("Fernández-Huerta (0 tokens): %g.", nlp.FernandezHuerta(txt)), true
	case strings.Contains(low, "idioma"):
		txt := strings.TrimSpace(rest[strings.Index(rest, ":")+1:])
		r := textoweb.DetectLanguage(txt)
		return fmt.Sprintf("Idioma detectado (0 tokens): %s.", r.Lang), true
	case strings.Contains(low, "slug"):
		txt := strings.TrimSpace(rest[strings.Index(rest, ":")+1:])
		return "Slug (0 tokens): " + textoweb.Slugify(txt), true
	}
	return "texto: legibilidad, idioma o slug, con el texto tras «:».", true
}

func oleadaRed(rest, low string) (string, bool) {
	f := strings.Fields(rest)
	for _, tok := range f {
		if strings.Contains(tok, "/") {
			r, err := ipredes.AnalizarRed(tok)
			if err != nil {
				return "red: " + err.Error(), true
			}
			return fmt.Sprintf("Red %s (0 tokens): %s direcciones, primera %s, última %s, máscara %s.", tok, ipredes.NumDirecciones(r), ipredes.Primera(r), ipredes.Ultima(r), ipredes.Mascara(r)), true
		}
	}
	return "red: subred así: «red: subred 192.168.1.0/24»", true
}

func oleadaFormatos(rest, low string) (string, bool) {
	f := strings.Fields(rest)
	if len(f) >= 2 && strings.Contains(low, "numero") {
		v, err := csvco.ParseNumberCO(f[len(f)-1])
		if err != nil {
			return "formatos: " + err.Error(), true
		}
		return fmt.Sprintf("Número colombiano (0 tokens): %g = %s.", v, csvco.FormatNumberCO(v, 2)), true
	}
	return "formatos: numero así: «formatos: numero 1.234.567,89»", true
}

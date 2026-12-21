package tools

// Oleada 8 — datos, GIS y editorial pesada, general todo dominio
// (0.31): Parquet/Arrow, COG/GeoTIFF con NDVI zonal y DEM, SQL
// espacial propio con WKT/WKB/GeoPackage, tablas PDF a CSV,
// plásmidos firmados Typst/Graphviz/qpdf, pipeline editorial con
// compuertas, bibliografía con contradicciones, finanzas operativas
// por centro libre, plugins Wasm firmados revocables, espacios
// multiusuario y Vega-Lite/Mermaid. Condicionales (DuckDB, GDAL,
// FFmpeg, LibreOffice, Pandoc…) solo puerta declarada. La
// agricultura es un caso de uso más. Despacho «datosgis: …» y
// herramienta_datosgis, 0 tokens.

import (
	"fmt"
	"strings"
	"time"

	"github.com/iglm/chase/internal/datosgis/bibliografia"
	"github.com/iglm/chase/internal/datosgis/condicionales"
	"github.com/iglm/chase/internal/datosgis/desktopassets"
	"github.com/iglm/chase/internal/datosgis/finanzas"
	"github.com/iglm/chase/internal/datosgis/geosql"
)

// Oleada8Catalog declara la familia datos/GIS para catálogo y ayuda.
func Oleada8Catalog() []Tool {
	return []Tool{{
		Name:        "oleada-datosgis",
		Aliases:     []string{"oleada-datosgis", "datosgis"},
		Description: "Datos, GIS y editorial general todo dominio (oleada 8): Parquet lectura/escritura y Arrow IPC, GeoTIFF/COG acotado con NDVI zonal, pendiente/aspecto, flujo D8 y TWI, SQL espacial propio (ST_Intersects/Within/DWithin, WKT/WKB/GeoPackage), tablas PDF a CSV por geometría, plásmidos firmados Typst/Graphviz/qpdf, pipeline editorial verificable con revisión en frío de otro actor y depósito con DOI, bibliografía que se abstiene sin fuente y declara contradicciones, finanzas operativas por centro libre con flujo y saldo proyectado en centavos, plugins Wasm firmados revocables, espacios multiusuario con auditoría y especificaciones Vega-Lite/Mermaid. Condicionales DuckDB/GDAL/FFmpeg/LibreOffice/Pandoc solo puerta. Despacho «datosgis: …» o herramienta del modelo, 0 tokens.",
		Examples: []string{
			"datosgis: area POLYGON((0 0, 100 0, 100 50, 0 50, 0 0))",
			"datosgis: finanzas: tienda:ventas 1000000; tienda:arriendo -400000",
			"datosgis: condicionales",
		},
	}}
}

func tryOleada8(payload, folded string) (string, bool) {
	if !strings.HasPrefix(folded, "datosgis:") {
		return "", false
	}
	rest := strings.TrimSpace(payload[len("datosgis:"):])
	low := fold(rest)
	switch {
	case strings.HasPrefix(low, "area") || strings.HasPrefix(low, "longitud"):
		wkt := rest
		if i := strings.Index(fold(wkt), "polygon"); i >= 0 {
			wkt = wkt[i:]
		} else if i := strings.Index(fold(wkt), "linestring"); i >= 0 {
			wkt = wkt[i:]
		} else if i := strings.Index(fold(wkt), "point"); i >= 0 {
			wkt = wkt[i:]
		}
		g, err := geosql.ParseWKT(wkt)
		if err != nil {
			return "datosgis: " + err.Error() + " (ejemplo: «datosgis: area POLYGON((0 0, 100 0, 100 50, 0 50, 0 0))»)", true
		}
		return fmt.Sprintf("Geometría %s (0 tokens): área %g, longitud/perímetro %g (unidades de las coordenadas dadas).", g.Tipo, g.Area(), g.Longitud()), true
	case strings.HasPrefix(low, "finanzas"):
		return oleada8Finanzas(rest)
	case strings.Contains(low, "contradiccion"):
		// «datosgis: contradiccion: precio cafe 10000 fuente A ;; 12000 fuente B»
		nums := cienciaNumeros(rest)
		if len(nums) < 2 {
			return "datosgis: contradiccion así: «datosgis: contradiccion: 10000 ;; 12000» (dos valores del mismo dato con fuentes distintas)", true
		}
		c := bibliografia.Nuevo()
		_ = c.AgregarFuente(bibliografia.Fuente{DOI: "10.0000/fuente-a", Titulo: "Fuente A"})
		_ = c.AgregarFuente(bibliografia.Fuente{DOI: "10.0000/fuente-b", Titulo: "Fuente B"})
		_ = c.AgregarAfirmacion(bibliografia.Afirmacion{Sujeto: "dato", Predicado: "valor", Valor: nums[0], TieneValor: true, FuenteDOI: "10.0000/fuente-a"})
		_ = c.AgregarAfirmacion(bibliografia.Afirmacion{Sujeto: "dato", Predicado: "valor", Valor: nums[1], TieneValor: true, FuenteDOI: "10.0000/fuente-b"})
		contra := c.Contradicciones(0.05)
		if len(contra) == 0 {
			return "Bibliografía (0 tokens): sin contradicción fuera de tolerancia 5%; ambas fuentes quedan citadas.", true
		}
		return fmt.Sprintf("Bibliografía (0 tokens): contradicción declarada entre fuentes (%v); nunca se resuelve en silencio.", contra), true
	case strings.Contains(low, "mermaid"):
		txt := trasDosPuntos(rest)
		nodos := strings.FieldsFunc(txt, func(r rune) bool { return r == ',' || r == ';' })
		for i := range nodos {
			nodos[i] = strings.TrimSpace(nodos[i])
		}
		var aristas [][2]string
		for i := 0; i+1 < len(nodos); i++ {
			aristas = append(aristas, [2]string{nodos[i], nodos[i+1]})
		}
		return "Mermaid (0 tokens):\n" + desktopassets.MermaidFlujo(nodos, aristas), true
	case strings.Contains(low, "condicional") || strings.Contains(low, "puertas"):
		var nombres []string
		for _, p := range condicionales.Puertas() {
			nombres = append(nombres, p.Capacidad+" ("+p.Motor+")")
		}
		return fmt.Sprintf("Condicionales oleada 8 (0 tokens): %s. Motor fuera en servidor/desktop sin activo firmado verificado; con él, puerta autorizada. No se finge.", strings.Join(nombres, ", ")), true
	}
	return "datosgis: area <WKT>, finanzas, contradiccion, mermaid o condicionales, con datos. Ejemplo: «datosgis: area POLYGON((0 0, 100 0, 100 50, 0 50, 0 0))».", true
}

func oleada8Finanzas(rest string) (string, bool) {
	// «datosgis: finanzas: tienda:ventas 1000000; hogar:mercado -300000»
	cuerpo := trasDosPuntos(rest)
	libro := &finanzas.Libro{}
	hoy := time.Now()
	for _, trozo := range strings.Split(cuerpo, ";") {
		f := strings.Fields(strings.TrimSpace(trozo))
		if len(f) < 2 {
			continue
		}
		nums := cienciaNumeros(f[len(f)-1])
		if len(nums) == 0 {
			continue
		}
		centro := f[0]
		if i := strings.Index(centro, ":"); i > 0 {
			centro = centro[:i]
		}
		libro.Agregar(finanzas.Movimiento{Fecha: hoy, Centro: centro, Concepto: strings.Join(f[:len(f)-1], " "), Monto: int64(nums[0] * 100)})
	}
	if len(libro.Movs) == 0 {
		return "datosgis: finanzas así: «datosgis: finanzas: tienda:ventas 1000000; tienda:arriendo -400000» (centro libre: tienda, hogar, proyecto, lote…)", true
	}
	var partes []string
	for centro, total := range libro.ResultadoPorCentro() {
		partes = append(partes, fmt.Sprintf("%s %s", centro, finanzas.FormatoCOP(total)))
	}
	return fmt.Sprintf("Finanzas operativas (0 tokens, centavos enteros): saldo %s; por centro: %s.", finanzas.FormatoCOP(libro.Saldo("", hoy)), strings.Join(partes, "; ")), true
}

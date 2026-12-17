package cosecha

import (
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// --- Cola offline ---

func TestCampoColaPersistenteDedupYEstados(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "cola.json")
	cola, err := CampoAbrirCola(ruta)
	if err != nil {
		t.Fatal(err)
	}
	reg := CampoRegistro{Tipo: "cosecha", Lat: 6.5, Lon: -75.9, CreadoUnix: 1000, Datos: "cafe 12 kg"}
	agregado, err := cola.CampoAgregar(reg)
	if err != nil || !agregado {
		t.Fatalf("agregar: agregado=%v err=%v", agregado, err)
	}
	// Dedup: mismo contenido sin ID -> mismo hash -> no duplica.
	agregado, err = cola.CampoAgregar(reg)
	if err != nil || agregado {
		t.Fatalf("dedup falló: agregado=%v err=%v", agregado, err)
	}
	if _, err := cola.CampoAgregar(CampoRegistro{ID: "manual-1", Tipo: "nota", Lat: 6.51, Lon: -75.91, CreadoUnix: 1001}); err != nil {
		t.Fatal(err)
	}
	if _, err := cola.CampoAgregar(CampoRegistro{ID: "manual-1", Tipo: "nota", Lat: 6.51, Lon: -75.91, CreadoUnix: 1002}); err != nil {
		t.Fatal(err)
	}
	if conteo := cola.CampoConteo(); conteo[CampoGuardado] != 2 {
		t.Fatalf("conteo guardado=%d, esperado 2 (%v)", conteo[CampoGuardado], conteo)
	}
	if _, err := cola.CampoAgregar(CampoRegistro{Tipo: "x", Lat: 91, Lon: 0}); err == nil {
		t.Fatal("latitud 91 debió rechazarse")
	}

	// Persistencia: reabrir y ver los mismos registros.
	reabierta, err := CampoAbrirCola(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if len(reabierta.CampoRegistros()) != 2 {
		t.Fatalf("reabierta con %d registros, esperado 2", len(reabierta.CampoRegistros()))
	}

	// Flujo guardado -> enviado -> confirmado -> poda.
	listos := reabierta.CampoListosParaEnviar(2000, 0)
	if len(listos) != 2 {
		t.Fatalf("listos=%d, esperado 2", len(listos))
	}
	if err := reabierta.CampoMarcarEnviado("manual-1", 2000); err != nil {
		t.Fatal(err)
	}
	if err := reabierta.CampoMarcarConfirmado("manual-1"); err != nil {
		t.Fatal(err)
	}
	if err := reabierta.CampoMarcarConfirmado("no-existe"); err == nil {
		t.Fatal("confirmar ID inexistente debió fallar")
	}
	quitados, err := reabierta.CampoPodarConfirmados()
	if err != nil || quitados != 1 {
		t.Fatalf("poda: quitados=%d err=%v", quitados, err)
	}
	if conteo := reabierta.CampoConteo(); conteo[CampoGuardado] != 1 || conteo[CampoConfirmado] != 0 {
		t.Fatalf("conteo tras poda: %v", conteo)
	}
}

func TestCampoColaFalloReintentoConEspera(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "cola.json")
	cola, err := CampoAbrirCola(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cola.CampoAgregar(CampoRegistro{ID: "r1", Tipo: "nota", Lat: 6.5, Lon: -75.9, CreadoUnix: 100}); err != nil {
		t.Fatal(err)
	}
	if err := cola.CampoMarcarFallo("r1", "sin señal", 1000); err != nil {
		t.Fatal(err)
	}
	regs := cola.CampoRegistros()
	if regs[0].Estado != CampoFallo || regs[0].Intentos != 1 || regs[0].ProximoIntentoUnix != 1030 {
		t.Fatalf("tras fallo: %+v", regs[0])
	}
	// Antes de vencer la espera no se reactiva ni está listo.
	if n, _ := cola.CampoReintentarFallos(1029, 3); n != 0 {
		t.Fatalf("reactivados antes de tiempo: %d", n)
	}
	if n, _ := cola.CampoReintentarFallos(1030, 3); n != 1 {
		t.Fatalf("reactivados al vencer: %d", n)
	}
	if listos := cola.CampoListosParaEnviar(1030, 0); len(listos) != 1 {
		t.Fatalf("listos tras reintento: %d", len(listos))
	}
	// Segundo fallo: espera se duplica a 60 s; con maxIntentos=2 no revive.
	if err := cola.CampoMarcarFallo("r1", "sin señal", 2000); err != nil {
		t.Fatal(err)
	}
	if got := cola.CampoRegistros()[0].ProximoIntentoUnix; got != 2060 {
		t.Fatalf("segunda espera: proximo=%d, esperado 2060", got)
	}
	if n, _ := cola.CampoReintentarFallos(9999, 2); n != 0 {
		t.Fatalf("con intentos agotados no debe reactivar: %d", n)
	}
	if cola.CampoConteo()[CampoFallo] != 1 {
		t.Fatal("debe quedar en fallo")
	}
}

// --- LoRa ---

func TestLoRaCodificarDecodificar(t *testing.T) {
	original := LoRaPaquete{
		ID: 42, Secuencia: 1001, Tipo: LoRaTipoPosicion,
		Lat: 6.1234567, Lon: -75.7654321, AlturaM: 1850,
		BateriaPct: 87, PrecisionM: 4, Saltos: 2,
	}
	buf, err := LoRaCodificar(original)
	if err != nil {
		t.Fatal(err)
	}
	if len(buf) != LoRaTamanoPaquete {
		t.Fatalf("tamaño %d, esperado %d", len(buf), LoRaTamanoPaquete)
	}
	leido, err := LoRaDecodificar(buf)
	if err != nil {
		t.Fatal(err)
	}
	if leido.ID != 42 || leido.Secuencia != 1001 || leido.Tipo != LoRaTipoPosicion ||
		leido.AlturaM != 1850 || leido.BateriaPct != 87 || leido.PrecisionM != 4 || leido.Saltos != 2 {
		t.Fatalf("campos no coinciden: %+v", leido)
	}
	if math.Abs(leido.Lat-original.Lat) > 1e-7 || math.Abs(leido.Lon-original.Lon) > 1e-7 {
		t.Fatalf("coordenadas: %v,%v vs %v,%v", leido.Lat, leido.Lon, original.Lat, original.Lon)
	}
	// Corrupción de un byte -> CRC lo caza.
	buf[12] ^= 0xFF
	if _, err := LoRaDecodificar(buf); err == nil {
		t.Fatal("paquete corrupto debió rechazarse por CRC")
	}
	if _, err := LoRaDecodificar(buf[:10]); err == nil {
		t.Fatal("paquete truncado debió rechazarse")
	}
	if _, err := LoRaCodificar(LoRaPaquete{Lat: 100, Lon: 0}); err == nil {
		t.Fatal("latitud inválida debió rechazarse")
	}
	if _, err := LoRaCodificar(LoRaPaquete{Lat: 6, Lon: -75, BateriaPct: 150}); err == nil {
		t.Fatal("batería 150 debió rechazarse")
	}
	// Batería desconocida sí vale.
	if _, err := LoRaCodificar(LoRaPaquete{Lat: 6, Lon: -75, BateriaPct: LoRaBateriaDesconocida}); err != nil {
		t.Fatal(err)
	}
}

func TestLoRaDedupYReenvio(t *testing.T) {
	dedup := LoRaNuevoDedup(3)
	p := LoRaPaquete{ID: 7, Secuencia: 1}
	if dedup.LoRaVisto(p) {
		t.Fatal("primera vez no es repetición")
	}
	if !dedup.LoRaVisto(p) {
		t.Fatal("segunda vez sí es repetición")
	}
	// Misma secuencia, otro nodo: no es repetición.
	if dedup.LoRaVisto(LoRaPaquete{ID: 8, Secuencia: 1}) {
		t.Fatal("otro nodo no es repetición")
	}
	// Expulsión FIFO al superar capacidad 3: el más viejo se olvida.
	dedup.LoRaVisto(LoRaPaquete{ID: 9, Secuencia: 1})
	dedup.LoRaVisto(LoRaPaquete{ID: 10, Secuencia: 1})
	if dedup.LoRaVisto(p) {
		t.Fatal("el paquete expulsado ya no debe contar como visto")
	}

	reenvio, ok := LoRaReenviar(LoRaPaquete{Saltos: 1}, 3)
	if !ok || reenvio.Saltos != 2 {
		t.Fatalf("reenvío: %+v ok=%v", reenvio, ok)
	}
	if _, ok := LoRaReenviar(LoRaPaquete{Saltos: 3}, 3); ok {
		t.Fatal("con saltos al máximo no se reenvía")
	}
}

func TestLoRaDecidirEnvioMovimientoYTiempo(t *testing.T) {
	umbrales := LoRaUmbrales{DistanciaMinM: 100, IntervaloMaxSeg: 900, IntervaloMinSeg: 30}
	base := LoRaPaquete{ID: 1, Lat: 6.5, Lon: -75.9}

	if d := LoRaDecidirEnvio(nil, 0, base, 1000, umbrales); !d.Enviar {
		t.Fatal("primer paquete siempre se envía")
	}
	// Quieto y poco tiempo: no.
	quieto := LoRaPaquete{ID: 1, Lat: 6.5001, Lon: -75.9} // ~11 m
	if d := LoRaDecidirEnvio(&base, 1000, quieto, 1100, umbrales); d.Enviar {
		t.Fatalf("quieto no debió enviar: %+v", d)
	}
	// Movido ~1,1 km tras el intervalo mínimo: sí por movimiento.
	lejos := LoRaPaquete{ID: 1, Lat: 6.51, Lon: -75.9}
	d := LoRaDecidirEnvio(&base, 1000, lejos, 1100, umbrales)
	if !d.Enviar || d.DistanciaM < 1000 {
		t.Fatalf("movimiento debió enviar: %+v", d)
	}
	// Quieto pero venció el intervalo máximo: sí por tiempo.
	if d := LoRaDecidirEnvio(&base, 1000, quieto, 1000+900, umbrales); !d.Enviar {
		t.Fatalf("intervalo vencido debió enviar: %+v", d)
	}
	// Ráfaga: movimiento moderado antes del intervalo mínimo: no.
	moderado := LoRaPaquete{ID: 1, Lat: 6.5015, Lon: -75.9} // ~167 m
	if d := LoRaDecidirEnvio(&base, 1000, moderado, 1010, umbrales); d.Enviar {
		t.Fatalf("antes del intervalo mínimo no debió enviar: %+v", d)
	}
	// Pero un salto enorme rompe el intervalo mínimo.
	if d := LoRaDecidirEnvio(&base, 1000, lejos, 1010, umbrales); !d.Enviar {
		t.Fatalf("salto grande debió romper el intervalo mínimo: %+v", d)
	}
}

// --- SRTM ---

func srtmSintetico(t *testing.T, n int, fn func(fila, col int) int16) []byte {
	t.Helper()
	datos := make([]byte, n*n*2)
	for fila := 0; fila < n; fila++ {
		for col := 0; col < n; col++ {
			binary.BigEndian.PutUint16(datos[(fila*n+col)*2:], uint16(fn(fila, col)))
		}
	}
	return datos
}

func TestSRTMNombreYAltitud(t *testing.T) {
	lat, lon, err := SRTMParsearNombre("N06W076.hgt")
	if err != nil || lat != 6 || lon != -76 {
		t.Fatalf("N06W076 -> %v,%v err=%v", lat, lon, err)
	}
	lat, lon, err = SRTMParsearNombre("S03E045.hgt")
	if err != nil || lat != -3 || lon != 45 {
		t.Fatalf("S03E045 -> %v,%v err=%v", lat, lon, err)
	}
	if _, _, err := SRTMParsearNombre("basura.hgt"); err == nil {
		t.Fatal("nombre inválido debió fallar")
	}

	// Plano inclinado: altitud = 1000 + col - fila.
	datos := srtmSintetico(t, 1201, func(fila, col int) int16 {
		return int16(1000 + col - fila)
	})
	modelo, err := SRTMDesdeBytes("N06W076.hgt", datos)
	if err != nil {
		t.Fatal(err)
	}
	if modelo.N != 1201 || modelo.LatSur != 6 || modelo.LonOeste != -76 {
		t.Fatalf("modelo: %+v", modelo)
	}
	// Centro exacto (6.5, -75.5): col=600, fila=600 -> 1000.
	if alt, ok := modelo.SRTMAltitud(6.5, -75.5); !ok || math.Abs(alt-1000) > 0.01 {
		t.Fatalf("altitud centro: %v ok=%v", alt, ok)
	}
	if alt, ok := modelo.SRTMAltitudCercana(6.5, -75.5); !ok || alt != 1000 {
		t.Fatalf("altitud cercana centro: %v ok=%v", alt, ok)
	}
	// Bilineal entre muestras: media celda al este suma 0,5 m.
	mediaCelda := 0.5 / 1200.0
	if alt, ok := modelo.SRTMAltitud(6.5, -75.5+mediaCelda); !ok || math.Abs(alt-1000.5) > 0.01 {
		t.Fatalf("altitud bilineal: %v ok=%v", alt, ok)
	}
	// Fuera de la tesela: ok=false, sin inventar.
	if _, ok := modelo.SRTMAltitud(7.5, -75.5); ok {
		t.Fatal("fuera de tesela debió dar ok=false")
	}
	// Pendiente del plano: ~1,53 % (~0,88°).
	grados, porcentaje, ok := modelo.SRTMPendiente(6.5, -75.5)
	if !ok || porcentaje < 1.4 || porcentaje > 1.7 || grados < 0.8 || grados > 1.0 {
		t.Fatalf("pendiente: %.3f° %.3f%% ok=%v", grados, porcentaje, ok)
	}
	if res := modelo.SRTMResolucionM(); res < 90 || res > 95 {
		t.Fatalf("resolución SRTM3: %v m", res)
	}
	if _, err := SRTMDesdeBytes("N06W076.hgt", []byte{1, 2, 3}); err == nil {
		t.Fatal("tamaño inválido debió fallar")
	}
}

func TestSRTMVacioYArchivo(t *testing.T) {
	datos := srtmSintetico(t, 1201, func(fila, col int) int16 {
		if fila == 600 && col == 600 {
			return SRTMVacio
		}
		return 1500
	})
	ruta := filepath.Join(t.TempDir(), "N06W076.hgt")
	if err := os.WriteFile(ruta, datos, 0o644); err != nil {
		t.Fatal(err)
	}
	modelo, err := SRTMAbrir(ruta)
	if err != nil {
		t.Fatal(err)
	}
	// Muestra vacía en el centro: cercana da ok=false...
	if _, ok := modelo.SRTMAltitudCercana(6.5, -75.5); ok {
		t.Fatal("vacío debió dar ok=false en cercana")
	}
	// ...y bilineal cae a cercana, también sin dato ahí.
	if _, ok := modelo.SRTMAltitud(6.5, -75.5); ok {
		t.Fatal("vacío debió dar ok=false en bilineal")
	}
	// Lejos del vacío sí hay dato.
	if alt, ok := modelo.SRTMAltitud(6.6, -75.4); !ok || alt != 1500 {
		t.Fatalf("altitud válida: %v ok=%v", alt, ok)
	}
}

// --- Inspector MBTiles / GeoPackage ---

func sqliteSintetico(appID uint32, cadenas ...string) []byte {
	datos := make([]byte, 8192)
	copy(datos, "SQLite format 3\x00")
	binary.BigEndian.PutUint16(datos[16:18], 4096)
	binary.BigEndian.PutUint32(datos[60:64], 3) // user_version
	binary.BigEndian.PutUint32(datos[68:72], appID)
	pos := 1000
	for _, s := range cadenas {
		copy(datos[pos:], s)
		pos += len(s) + 16 // ceros separan las cadenas
	}
	return datos
}

func TestMapaInspeccionarGeoPackageYMBTiles(t *testing.T) {
	gpkg := sqliteSintetico(0x47504B47, "gpkg_contents", "gpkg_spatial_ref_sys", "srs_id")
	insp := MapaInspeccionarBytes("finca.gpkg", gpkg, 123456)
	if insp.Formato != "geopackage" || !insp.EsSQLite || insp.PaginaBytes != 4096 || insp.TamanoBytes != 123456 {
		t.Fatalf("gpkg: %+v", insp)
	}
	if !strings.Contains(insp.Honestidad, "sin driver SQLite") {
		t.Fatalf("honestidad sin declarar límite: %q", insp.Honestidad)
	}
	if len(insp.Metadatos) == 0 {
		t.Fatal("debió hallar metadatos visibles gpkg_*")
	}

	mbtiles := sqliteSintetico(0, "minzoom", "maxzoom", "attribution", "name")
	insp = MapaInspeccionarBytes("sevilla.mbtiles", mbtiles, 999)
	if insp.Formato != "mbtiles" || !strings.Contains(insp.Honestidad, "inferido solo por extensión") {
		t.Fatalf("mbtiles: %+v", insp)
	}
	halladas := strings.Join(insp.Metadatos, ",")
	if !strings.Contains(halladas, "minzoom") || !strings.Contains(halladas, "attribution") {
		t.Fatalf("metadatos mbtiles: %v", insp.Metadatos)
	}

	// No SQLite: se dice claro, no se disfraza de mapa.
	insp = MapaInspeccionarBytes("foto.mbtiles", []byte("esto no es sqlite ni de lejos, relleno relleno relleno relleno relleno relleno relleno relleno relleno"), 90)
	if insp.Formato != "desconocido" || insp.EsSQLite {
		t.Fatalf("no-sqlite: %+v", insp)
	}

	// Desde archivo real.
	ruta := filepath.Join(t.TempDir(), "finca.gpkg")
	if err := os.WriteFile(ruta, gpkg, 0o644); err != nil {
		t.Fatal(err)
	}
	insp, err := MapaInspeccionar(ruta)
	if err != nil || insp.Formato != "geopackage" || insp.TamanoBytes != int64(len(gpkg)) {
		t.Fatalf("desde archivo: %+v err=%v", insp, err)
	}
}

// --- Catálogo de fuentes ---

func TestMapaCatalogoPermitidoYRechazado(t *testing.T) {
	catalogo := MapaCatalogo()
	if len(catalogo) < 6 {
		t.Fatalf("catálogo pobre: %d fuentes", len(catalogo))
	}
	for _, f := range catalogo {
		if f.Licencia == "" || f.Atribucion == "" || f.Motivo == "" || f.ZoomMax < f.ZoomMin {
			t.Fatalf("fuente incompleta: %+v", f)
		}
	}
	if ok, motivo := MapaValidarDescargaOffline("osm-extracto-geofabrik", 16); !ok {
		t.Fatalf("extracto OSM debió permitirse: %s", motivo)
	}
	if ok, motivo := MapaValidarDescargaOffline("osm-teselas-publicas", 16); ok || !strings.Contains(motivo, "rechazado") {
		t.Fatalf("teselas públicas OSM debieron rechazarse: ok=%v %s", ok, motivo)
	}
	if ok, _ := MapaValidarDescargaOffline("google-maps-teselas", 16); ok {
		t.Fatal("Google debió rechazarse")
	}
	if ok, motivo := MapaValidarDescargaOffline("natural-earth", 18); ok || !strings.Contains(motivo, "zoom") {
		t.Fatalf("zoom fuera de rango debió rechazarse: ok=%v %s", ok, motivo)
	}
	if ok, _ := MapaValidarDescargaOffline("no-existe", 10); ok {
		t.Fatal("fuente desconocida debió rechazarse")
	}
	for _, f := range MapaFuentesPermitidas() {
		if !f.PermitidoOffline {
			t.Fatalf("permitidas incluye rechazada: %+v", f)
		}
	}
	if len(MapaFuentesPermitidas()) == 0 {
		t.Fatal("debe haber fuentes permitidas")
	}
}

// --- Manifiesto de salida ---

func TestCampoManifiestoIdaYVuelta(t *testing.T) {
	capas := []CampoCapa{
		{Nombre: "elevacion", Tipo: "elevacion", Ruta: "N06W076.hgt", Formato: "hgt",
			Licencia: "Dominio público (NASA)", Atribucion: "NASA SRTM"},
		{Nombre: "base", Tipo: "mapa", Ruta: "sevilla.mbtiles", Formato: "mbtiles",
			Licencia: "ODbL 1.0", Atribucion: "© OpenStreetMap contributors", ZoomMin: 10, ZoomMax: 17},
	}
	manifiesto := CampoCrearManifiesto("salida-sevilla", capas, 1700000000)
	if manifiesto.Capas[0].Nombre != "base" {
		t.Fatalf("capas sin ordenar: %+v", manifiesto.Capas)
	}
	if problemas := CampoValidarManifiesto(manifiesto); len(problemas) != 0 {
		t.Fatalf("manifiesto válido con problemas: %v", problemas)
	}
	ruta := filepath.Join(t.TempDir(), "manifiesto.json")
	if err := CampoEscribirManifiesto(ruta, manifiesto); err != nil {
		t.Fatal(err)
	}
	leido, err := CampoLeerManifiesto(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if leido.Nombre != "salida-sevilla" || len(leido.Capas) != 2 || leido.Capas[1].Formato != "hgt" {
		t.Fatalf("manifiesto leído: %+v", leido)
	}

	// Inválidos: sin licencia, duplicada, zoom roto.
	roto := CampoCrearManifiesto("", []CampoCapa{
		{Nombre: "base", Ruta: "a.mbtiles", ZoomMin: 18, ZoomMax: 10},
		{Nombre: "base", Ruta: "b.mbtiles", Licencia: "ODbL", Atribucion: "OSM"},
	}, 0)
	problemas := CampoValidarManifiesto(roto)
	if len(problemas) < 4 {
		t.Fatalf("problemas detectados: %v", problemas)
	}
	if err := CampoEscribirManifiesto(filepath.Join(t.TempDir(), "x.json"), roto); err == nil {
		t.Fatal("escribir manifiesto inválido debió fallar")
	}
}

func TestCampoDistanciaM(t *testing.T) {
	// Un grado de latitud ≈ 111,2 km.
	d := CampoDistanciaM(6, -76, 7, -76)
	if d < 110000 || d > 112500 {
		t.Fatalf("grado de latitud: %.0f m", d)
	}
	if d := CampoDistanciaM(6.5, -75.9, 6.5, -75.9); d != 0 {
		t.Fatalf("mismo punto: %v", d)
	}
}

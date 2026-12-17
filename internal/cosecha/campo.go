// Package cosecha reúne piezas cosechadas y adaptadas para Chase.
//
// Este archivo (chunk CAMPO) cubre el trabajo de campo sin conexión:
// cola offline persistente, paquete LoRa propio, lector SRTM .hgt,
// inspector de MBTiles/GeoPackage sin driver SQLite, catálogo de
// fuentes de mapa offline y manifiesto de paquete de salida.
// Solo biblioteca estándar de Go 1.23.
package cosecha

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// ---------------------------------------------------------------------
// Utilidades internas
// ---------------------------------------------------------------------

func campoEscribirAtomico(ruta string, datos []byte) error {
	dir := filepath.Dir(ruta)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp := ruta + ".tmp"
	if err := os.WriteFile(tmp, datos, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, ruta)
}

func campoLatLonValidos(lat, lon float64) bool {
	return !math.IsNaN(lat) && !math.IsNaN(lon) &&
		lat >= -90 && lat <= 90 && lon >= -180 && lon <= 180
}

// CampoDistanciaM devuelve la distancia haversiana en metros entre dos
// puntos dados en grados decimales.
func CampoDistanciaM(lat1, lon1, lat2, lon2 float64) float64 {
	const radioTierraM = 6371008.8
	rad := math.Pi / 180
	dLat := (lat2 - lat1) * rad
	dLon := (lon2 - lon1) * rad
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*rad)*math.Cos(lat2*rad)*math.Sin(dLon/2)*math.Sin(dLon/2)
	if a > 1 {
		a = 1
	}
	return 2 * radioTierraM * math.Asin(math.Sqrt(a))
}

// ---------------------------------------------------------------------
// Cola offline persistente (JSON)
// ---------------------------------------------------------------------

// CampoEstado es el estado de un registro en la cola offline.
type CampoEstado string

const (
	CampoGuardado   CampoEstado = "guardado"
	CampoEnviado    CampoEstado = "enviado"
	CampoConfirmado CampoEstado = "confirmado"
	CampoFallo      CampoEstado = "fallo"
)

// CampoRegistro es una observación de campo pendiente de sincronizar.
type CampoRegistro struct {
	ID                 string      `json:"id"`
	Tipo               string      `json:"tipo"`
	Lat                float64     `json:"lat"`
	Lon                float64     `json:"lon"`
	AlturaM            float64     `json:"altura_m,omitempty"`
	BateriaPct         int         `json:"bateria_pct,omitempty"` // -1 o ausente: desconocida
	PrecisionM         float64     `json:"precision_m,omitempty"`
	Datos              string      `json:"datos,omitempty"`
	CreadoUnix         int64       `json:"creado_unix"`
	Estado             CampoEstado `json:"estado"`
	Intentos           int         `json:"intentos"`
	UltimoIntentoUnix  int64       `json:"ultimo_intento_unix,omitempty"`
	ProximoIntentoUnix int64       `json:"proximo_intento_unix,omitempty"`
	Error              string      `json:"error,omitempty"`
}

type campoColaArchivo struct {
	Version   int             `json:"version"`
	Registros []CampoRegistro `json:"registros"`
}

// CampoCola es una cola offline persistente en un archivo JSON.
// Cada mutación se guarda de forma atómica (temporal + rename).
// No es segura para uso concurrente desde varias goroutines.
type CampoCola struct {
	ruta      string
	registros []CampoRegistro
}

// CampoAbrirCola abre la cola en ruta; si el archivo no existe crea una
// cola vacía (el archivo se escribe en la primera mutación).
func CampoAbrirCola(ruta string) (*CampoCola, error) {
	c := &CampoCola{ruta: ruta}
	datos, err := os.ReadFile(ruta)
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return nil, err
	}
	if len(strings.TrimSpace(string(datos))) == 0 {
		return c, nil
	}
	var arch campoColaArchivo
	if err := json.Unmarshal(datos, &arch); err != nil {
		return nil, fmt.Errorf("cola campo corrupta en %s: %w", ruta, err)
	}
	c.registros = arch.Registros
	return c, nil
}

// CampoGuardar persiste la cola completa en su archivo JSON.
func (c *CampoCola) CampoGuardar() error {
	arch := campoColaArchivo{Version: 1, Registros: c.registros}
	if arch.Registros == nil {
		arch.Registros = []CampoRegistro{}
	}
	datos, err := json.MarshalIndent(arch, "", "  ")
	if err != nil {
		return err
	}
	return campoEscribirAtomico(c.ruta, append(datos, '\n'))
}

// CampoIDParaRegistro calcula un ID determinista (hash del contenido)
// para deduplicar registros sin ID propio.
func CampoIDParaRegistro(r CampoRegistro) string {
	base := fmt.Sprintf("%s|%.7f|%.7f|%d|%s", r.Tipo, r.Lat, r.Lon, r.CreadoUnix, r.Datos)
	suma := sha256.Sum256([]byte(base))
	return hex.EncodeToString(suma[:8])
}

// CampoAgregar añade un registro en estado guardado. Si ya existe un
// registro con el mismo ID (explícito o calculado) no lo duplica y
// devuelve agregado=false. Persiste antes de devolver.
func (c *CampoCola) CampoAgregar(r CampoRegistro) (agregado bool, err error) {
	if !campoLatLonValidos(r.Lat, r.Lon) {
		return false, fmt.Errorf("coordenadas fuera de rango: %v, %v", r.Lat, r.Lon)
	}
	if r.ID == "" {
		r.ID = CampoIDParaRegistro(r)
	}
	for _, existente := range c.registros {
		if existente.ID == r.ID {
			return false, nil
		}
	}
	r.Estado = CampoGuardado
	r.Intentos = 0
	r.Error = ""
	r.ProximoIntentoUnix = 0
	c.registros = append(c.registros, r)
	if err := c.CampoGuardar(); err != nil {
		c.registros = c.registros[:len(c.registros)-1]
		return false, err
	}
	return true, nil
}

// CampoRegistros devuelve una copia de todos los registros.
func (c *CampoCola) CampoRegistros() []CampoRegistro {
	copia := make([]CampoRegistro, len(c.registros))
	copy(copia, c.registros)
	return copia
}

// CampoConteo cuenta registros por estado.
func (c *CampoCola) CampoConteo() map[CampoEstado]int {
	conteo := map[CampoEstado]int{
		CampoGuardado: 0, CampoEnviado: 0, CampoConfirmado: 0, CampoFallo: 0,
	}
	for _, r := range c.registros {
		conteo[r.Estado]++
	}
	return conteo
}

// CampoListosParaEnviar devuelve hasta limite registros en estado
// guardado cuyo próximo intento ya venció, en orden de creación.
// limite <= 0 significa sin límite.
func (c *CampoCola) CampoListosParaEnviar(ahoraUnix int64, limite int) []CampoRegistro {
	var listos []CampoRegistro
	for _, r := range c.registros {
		if r.Estado != CampoGuardado || r.ProximoIntentoUnix > ahoraUnix {
			continue
		}
		listos = append(listos, r)
		if limite > 0 && len(listos) >= limite {
			break
		}
	}
	return listos
}

func (c *CampoCola) campoBuscar(id string) int {
	for i, r := range c.registros {
		if r.ID == id {
			return i
		}
	}
	return -1
}

func (c *CampoCola) campoMutar(id string, fn func(*CampoRegistro)) error {
	i := c.campoBuscar(id)
	if i < 0 {
		return fmt.Errorf("registro no encontrado: %s", id)
	}
	antes := c.registros[i]
	fn(&c.registros[i])
	if err := c.CampoGuardar(); err != nil {
		c.registros[i] = antes
		return err
	}
	return nil
}

// CampoMarcarEnviado pasa un registro a enviado (salió, falta acuse).
func (c *CampoCola) CampoMarcarEnviado(id string, ahoraUnix int64) error {
	return c.campoMutar(id, func(r *CampoRegistro) {
		r.Estado = CampoEnviado
		r.Intentos++
		r.UltimoIntentoUnix = ahoraUnix
		r.Error = ""
	})
}

// CampoMarcarConfirmado pasa un registro a confirmado (acuse recibido).
func (c *CampoCola) CampoMarcarConfirmado(id string) error {
	return c.campoMutar(id, func(r *CampoRegistro) {
		r.Estado = CampoConfirmado
		r.Error = ""
		r.ProximoIntentoUnix = 0
	})
}

// CampoMarcarFallo pasa un registro a fallo, suma un intento y programa
// el reintento con espera exponencial: 30 s, 60 s, 120 s… tope 1 h.
func (c *CampoCola) CampoMarcarFallo(id, mensaje string, ahoraUnix int64) error {
	return c.campoMutar(id, func(r *CampoRegistro) {
		r.Estado = CampoFallo
		r.Intentos++
		r.UltimoIntentoUnix = ahoraUnix
		r.Error = mensaje
		espera := int64(30) << min(r.Intentos-1, 7)
		if espera > 3600 {
			espera = 3600
		}
		r.ProximoIntentoUnix = ahoraUnix + espera
	})
}

// CampoReintentarFallos devuelve a guardado los registros en fallo cuyo
// reintento ya venció y que no agotaron maxIntentos (<=0: sin tope).
// Devuelve cuántos reactivó. Los que agotaron intentos quedan en fallo.
func (c *CampoCola) CampoReintentarFallos(ahoraUnix int64, maxIntentos int) (int, error) {
	reactivados := 0
	for i := range c.registros {
		r := &c.registros[i]
		if r.Estado != CampoFallo || r.ProximoIntentoUnix > ahoraUnix {
			continue
		}
		if maxIntentos > 0 && r.Intentos >= maxIntentos {
			continue
		}
		r.Estado = CampoGuardado
		reactivados++
	}
	if reactivados > 0 {
		if err := c.CampoGuardar(); err != nil {
			return 0, err
		}
	}
	return reactivados, nil
}

// CampoPodarConfirmados elimina los registros confirmados (ya están en
// el servidor) y devuelve cuántos quitó.
func (c *CampoCola) CampoPodarConfirmados() (int, error) {
	quedan := c.registros[:0]
	quitados := 0
	for _, r := range c.registros {
		if r.Estado == CampoConfirmado {
			quitados++
			continue
		}
		quedan = append(quedan, r)
	}
	c.registros = quedan
	if quitados > 0 {
		if err := c.CampoGuardar(); err != nil {
			return 0, err
		}
	}
	return quitados, nil
}

// ---------------------------------------------------------------------
// Paquete LoRa propio (binario, 28 bytes)
// ---------------------------------------------------------------------
//
// Formato v1, todo big-endian:
//   0-1   magia "CH"
//   2     versión (1)
//   3     tipo
//   4-7   ID de nodo uint32
//   8-11  secuencia uint32
//   12-15 latitud int32 (grados * 1e7)
//   16-19 longitud int32 (grados * 1e7)
//   20-21 altura int16 (metros)
//   22    batería uint8 (0-100, 255 desconocida)
//   23-24 precisión uint16 (metros, 0xFFFF desconocida)
//   25    saltos uint8 (reenvíos en malla)
//   26-27 CRC-16/CCITT-FALSE de los bytes 0-25

const (
	LoRaTipoPosicion uint8 = 1
	LoRaTipoAlerta   uint8 = 2
	LoRaTipoAcuse    uint8 = 3
	LoRaTipoDato     uint8 = 4

	LoRaBateriaDesconocida   uint8  = 255
	LoRaPrecisionDesconocida uint16 = 0xFFFF
	LoRaTamanoPaquete               = 28
)

// LoRaPaquete es un mensaje de posición/dato para radio LoRa.
type LoRaPaquete struct {
	ID         uint32
	Secuencia  uint32
	Tipo       uint8
	Lat        float64
	Lon        float64
	AlturaM    int16
	BateriaPct uint8
	PrecisionM uint16
	Saltos     uint8
}

func loraCRC16(datos []byte) uint16 {
	crc := uint16(0xFFFF)
	for _, b := range datos {
		crc ^= uint16(b) << 8
		for i := 0; i < 8; i++ {
			if crc&0x8000 != 0 {
				crc = crc<<1 ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}

// LoRaCodificar serializa el paquete en 28 bytes listos para radio.
func LoRaCodificar(p LoRaPaquete) ([]byte, error) {
	if !campoLatLonValidos(p.Lat, p.Lon) {
		return nil, fmt.Errorf("coordenadas fuera de rango: %v, %v", p.Lat, p.Lon)
	}
	if p.BateriaPct > 100 && p.BateriaPct != LoRaBateriaDesconocida {
		return nil, fmt.Errorf("batería fuera de rango: %d", p.BateriaPct)
	}
	buf := make([]byte, LoRaTamanoPaquete)
	buf[0], buf[1] = 'C', 'H'
	buf[2] = 1
	buf[3] = p.Tipo
	binary.BigEndian.PutUint32(buf[4:8], p.ID)
	binary.BigEndian.PutUint32(buf[8:12], p.Secuencia)
	binary.BigEndian.PutUint32(buf[12:16], uint32(int32(math.Round(p.Lat*1e7))))
	binary.BigEndian.PutUint32(buf[16:20], uint32(int32(math.Round(p.Lon*1e7))))
	binary.BigEndian.PutUint16(buf[20:22], uint16(p.AlturaM))
	buf[22] = p.BateriaPct
	binary.BigEndian.PutUint16(buf[23:25], p.PrecisionM)
	buf[25] = p.Saltos
	binary.BigEndian.PutUint16(buf[26:28], loraCRC16(buf[:26]))
	return buf, nil
}

// LoRaDecodificar valida magia, versión y CRC, y reconstruye el paquete.
func LoRaDecodificar(buf []byte) (LoRaPaquete, error) {
	var p LoRaPaquete
	if len(buf) != LoRaTamanoPaquete {
		return p, fmt.Errorf("tamaño inválido: %d bytes, esperado %d", len(buf), LoRaTamanoPaquete)
	}
	if buf[0] != 'C' || buf[1] != 'H' {
		return p, errors.New("magia inválida: no es un paquete Chase")
	}
	if buf[2] != 1 {
		return p, fmt.Errorf("versión de paquete no soportada: %d", buf[2])
	}
	if crc := binary.BigEndian.Uint16(buf[26:28]); crc != loraCRC16(buf[:26]) {
		return p, errors.New("CRC inválido: paquete corrupto o truncado en el aire")
	}
	p.Tipo = buf[3]
	p.ID = binary.BigEndian.Uint32(buf[4:8])
	p.Secuencia = binary.BigEndian.Uint32(buf[8:12])
	p.Lat = float64(int32(binary.BigEndian.Uint32(buf[12:16]))) / 1e7
	p.Lon = float64(int32(binary.BigEndian.Uint32(buf[16:20]))) / 1e7
	p.AlturaM = int16(binary.BigEndian.Uint16(buf[20:22]))
	p.BateriaPct = buf[22]
	p.PrecisionM = binary.BigEndian.Uint16(buf[23:25])
	p.Saltos = buf[25]
	if !campoLatLonValidos(p.Lat, p.Lon) {
		return LoRaPaquete{}, fmt.Errorf("coordenadas decodificadas fuera de rango: %v, %v", p.Lat, p.Lon)
	}
	return p, nil
}

// LoRaDedup recuerda pares (ID, secuencia) ya vistos para descartar
// repeticiones de la malla. Capacidad acotada con expulsión FIFO.
type LoRaDedup struct {
	capacidad int
	vistos    map[uint64]struct{}
	orden     []uint64
}

// LoRaNuevoDedup crea el filtro; capacidad <= 0 usa 512.
func LoRaNuevoDedup(capacidad int) *LoRaDedup {
	if capacidad <= 0 {
		capacidad = 512
	}
	return &LoRaDedup{capacidad: capacidad, vistos: make(map[uint64]struct{})}
}

// LoRaVisto devuelve true si el paquete ya se había visto (repetición,
// descartar). Si es nuevo lo registra y devuelve false.
func (d *LoRaDedup) LoRaVisto(p LoRaPaquete) bool {
	clave := uint64(p.ID)<<32 | uint64(p.Secuencia)
	if _, ok := d.vistos[clave]; ok {
		return true
	}
	d.vistos[clave] = struct{}{}
	d.orden = append(d.orden, clave)
	for len(d.orden) > d.capacidad {
		delete(d.vistos, d.orden[0])
		d.orden = d.orden[1:]
	}
	return false
}

// LoRaReenviar prepara el reenvío en malla: suma un salto si no se
// alcanzó maxSaltos. Devuelve el paquete y si debe reenviarse.
func LoRaReenviar(p LoRaPaquete, maxSaltos uint8) (LoRaPaquete, bool) {
	if p.Saltos >= maxSaltos {
		return p, false
	}
	p.Saltos++
	return p, true
}

// LoRaUmbrales gobierna cuándo vale la pena gastar aire y batería.
type LoRaUmbrales struct {
	DistanciaMinM   float64 // enviar si se movió al menos esto
	IntervaloMaxSeg int64   // enviar aunque quieto si pasó este tiempo
	IntervaloMinSeg int64   // no enviar antes de esto (anti-ráfaga)
}

// LoRaDecision es el veredicto de envío con su motivo legible.
type LoRaDecision struct {
	Enviar     bool
	Motivo     string
	DistanciaM float64
	Segundos   int64
}

// LoRaDecidirEnvio decide por movimiento/tiempo: primer paquete siempre,
// luego si se movió DistanciaMinM o venció IntervaloMaxSeg, respetando
// IntervaloMinSeg salvo movimiento de 5 veces la distancia mínima.
func LoRaDecidirEnvio(ultimo *LoRaPaquete, ultimoUnix int64, actual LoRaPaquete, ahoraUnix int64, u LoRaUmbrales) LoRaDecision {
	if ultimo == nil {
		return LoRaDecision{Enviar: true, Motivo: "primer paquete"}
	}
	dist := CampoDistanciaM(ultimo.Lat, ultimo.Lon, actual.Lat, actual.Lon)
	seg := ahoraUnix - ultimoUnix
	if seg < 0 {
		seg = 0
	}
	d := LoRaDecision{DistanciaM: dist, Segundos: seg}
	movio := u.DistanciaMinM > 0 && dist >= u.DistanciaMinM
	vencio := u.IntervaloMaxSeg > 0 && seg >= u.IntervaloMaxSeg
	if seg < u.IntervaloMinSeg && !(u.DistanciaMinM > 0 && dist >= 5*u.DistanciaMinM) {
		d.Motivo = "intervalo mínimo no cumplido"
		return d
	}
	switch {
	case movio:
		d.Enviar, d.Motivo = true, "movimiento suficiente"
	case vencio:
		d.Enviar, d.Motivo = true, "intervalo máximo vencido"
	default:
		d.Motivo = "quieto y dentro del intervalo"
	}
	return d
}

// ---------------------------------------------------------------------
// Lector SRTM .hgt
// ---------------------------------------------------------------------

// SRTMVacio es el valor de «sin dato» en archivos SRTM.
const SRTMVacio int16 = -32768

// SRTMModelo es una tesela SRTM de 1°×1° (1201×1201 SRTM3 o
// 3601×3601 SRTM1), int16 big-endian, fila 0 = borde norte.
type SRTMModelo struct {
	N        int     // lado en muestras (1201 o 3601)
	LatSur   float64 // latitud del borde sur
	LonOeste float64 // longitud del borde oeste
	Nombre   string
	datos    []int16
}

// SRTMParsearNombre extrae la esquina suroeste de un nombre tipo
// N06W076.hgt o S03E045.hgt.
func SRTMParsearNombre(nombre string) (latSur, lonOeste float64, err error) {
	base := strings.ToUpper(filepath.Base(nombre))
	base = strings.TrimSuffix(base, ".HGT")
	if len(base) != 7 {
		return 0, 0, fmt.Errorf("nombre SRTM inválido: %s", nombre)
	}
	lat, errLat := strconv.Atoi(base[1:3])
	lon, errLon := strconv.Atoi(base[4:7])
	if errLat != nil || errLon != nil {
		return 0, 0, fmt.Errorf("nombre SRTM inválido: %s", nombre)
	}
	switch base[0] {
	case 'N':
		latSur = float64(lat)
	case 'S':
		latSur = -float64(lat)
	default:
		return 0, 0, fmt.Errorf("hemisferio latitudinal inválido en %s", nombre)
	}
	switch base[3] {
	case 'E':
		lonOeste = float64(lon)
	case 'W':
		lonOeste = -float64(lon)
	default:
		return 0, 0, fmt.Errorf("hemisferio longitudinal inválido en %s", nombre)
	}
	return latSur, lonOeste, nil
}

// SRTMDesdeBytes construye el modelo desde el contenido .hgt en memoria.
// El nombre define la esquina suroeste (ver SRTMParsearNombre).
func SRTMDesdeBytes(nombre string, datos []byte) (*SRTMModelo, error) {
	latSur, lonOeste, err := SRTMParsearNombre(nombre)
	if err != nil {
		return nil, err
	}
	var n int
	switch len(datos) {
	case 1201 * 1201 * 2:
		n = 1201
	case 3601 * 3601 * 2:
		n = 3601
	default:
		return nil, fmt.Errorf("tamaño .hgt inválido: %d bytes (esperado %d o %d)",
			len(datos), 1201*1201*2, 3601*3601*2)
	}
	m := &SRTMModelo{N: n, LatSur: latSur, LonOeste: lonOeste, Nombre: filepath.Base(nombre)}
	m.datos = make([]int16, n*n)
	for i := range m.datos {
		m.datos[i] = int16(binary.BigEndian.Uint16(datos[i*2 : i*2+2]))
	}
	return m, nil
}

// SRTMAbrir lee un archivo .hgt del disco.
func SRTMAbrir(ruta string) (*SRTMModelo, error) {
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return nil, err
	}
	return SRTMDesdeBytes(ruta, datos)
}

// SRTMContiene indica si el punto cae dentro de la tesela.
func (m *SRTMModelo) SRTMContiene(lat, lon float64) bool {
	return lat >= m.LatSur && lat <= m.LatSur+1 && lon >= m.LonOeste && lon <= m.LonOeste+1
}

func (m *SRTMModelo) muestra(fila, col int) int16 {
	return m.datos[fila*m.N+col]
}

// SRTMAltitudCercana devuelve la altitud de la muestra más cercana.
// ok=false fuera de la tesela o si la muestra es vacío (sin dato).
func (m *SRTMModelo) SRTMAltitudCercana(lat, lon float64) (float64, bool) {
	if !m.SRTMContiene(lat, lon) {
		return 0, false
	}
	col := int(math.Round((lon - m.LonOeste) * float64(m.N-1)))
	fila := int(math.Round((m.LatSur + 1 - lat) * float64(m.N-1)))
	v := m.muestra(fila, col)
	if v == SRTMVacio {
		return 0, false
	}
	return float64(v), true
}

// SRTMAltitud devuelve la altitud interpolada bilinealmente entre las
// 4 muestras vecinas. Si alguna es vacío cae a la muestra más cercana
// (y ok=false si también es vacío o el punto está fuera).
func (m *SRTMModelo) SRTMAltitud(lat, lon float64) (float64, bool) {
	if !m.SRTMContiene(lat, lon) {
		return 0, false
	}
	x := (lon - m.LonOeste) * float64(m.N-1)
	y := (m.LatSur + 1 - lat) * float64(m.N-1)
	col0 := min(int(math.Floor(x)), m.N-2)
	fila0 := min(int(math.Floor(y)), m.N-2)
	fx, fy := x-float64(col0), y-float64(fila0)
	v00 := m.muestra(fila0, col0)
	v01 := m.muestra(fila0, col0+1)
	v10 := m.muestra(fila0+1, col0)
	v11 := m.muestra(fila0+1, col0+1)
	if v00 == SRTMVacio || v01 == SRTMVacio || v10 == SRTMVacio || v11 == SRTMVacio {
		return m.SRTMAltitudCercana(lat, lon)
	}
	arriba := float64(v00)*(1-fx) + float64(v01)*fx
	abajo := float64(v10)*(1-fx) + float64(v11)*fx
	return arriba*(1-fy) + abajo*fy, true
}

// SRTMPendiente aproxima la pendiente en el punto por diferencias
// centrales sobre una celda: devuelve grados y porcentaje (100*tan).
// ok=false si falta alguna altitud vecina.
func (m *SRTMModelo) SRTMPendiente(lat, lon float64) (grados, porcentaje float64, ok bool) {
	paso := 1.0 / float64(m.N-1) // grados por celda
	este, okE := m.SRTMAltitud(lat, lon+paso)
	oeste, okO := m.SRTMAltitud(lat, lon-paso)
	norte, okN := m.SRTMAltitud(lat+paso, lon)
	sur, okS := m.SRTMAltitud(lat-paso, lon)
	if !okE || !okO || !okN || !okS {
		return 0, 0, false
	}
	const metrosPorGradoLat = 111320.0
	dxM := 2 * paso * metrosPorGradoLat * math.Cos(lat*math.Pi/180)
	dyM := 2 * paso * metrosPorGradoLat
	if dxM <= 0 {
		return 0, 0, false
	}
	gradX := (este - oeste) / dxM
	gradY := (norte - sur) / dyM
	magnitud := math.Hypot(gradX, gradY)
	return math.Atan(magnitud) * 180 / math.Pi, magnitud * 100, true
}

// SRTMResolucionM aproxima el tamaño de celda en metros (norte-sur).
func (m *SRTMModelo) SRTMResolucionM() float64 {
	return 111320.0 / float64(m.N-1)
}

// ---------------------------------------------------------------------
// Inspector MBTiles / GeoPackage sin driver SQLite
// ---------------------------------------------------------------------

// MapaInspeccion resume lo que se puede saber de un archivo de mapa
// leyendo solo su cabecera y cadenas visibles, sin driver SQLite.
type MapaInspeccion struct {
	Ruta           string
	Formato        string // "mbtiles", "geopackage", "sqlite", "desconocido"
	TamanoBytes    int64
	EsSQLite       bool
	PaginaBytes    int
	VersionUsuario uint32
	IDAplicacion   uint32
	Metadatos      []string // cadenas visibles acotadas (clave=valor o nombres)
	Honestidad     string   // qué NO se verificó y por qué
}

const mapaMaxLectura = 512 * 1024 // tope de lectura para inspeccionar

var mapaClavesVisibles = []string{
	"name", "format", "bounds", "center", "minzoom", "maxzoom",
	"attribution", "description", "type", "version", "gpkg_",
	"tiles", "metadata", "srs_id", "geometry_type",
}

func mapaCadenasVisibles(datos []byte, maxCadenas int) []string {
	var halladas []string
	vistas := map[string]bool{}
	inicio := -1
	registrar := func(fin int) {
		if inicio < 0 || fin-inicio < 4 {
			return
		}
		s := string(datos[inicio:fin])
		baja := strings.ToLower(s)
		for _, clave := range mapaClavesVisibles {
			if strings.Contains(baja, clave) {
				if len(s) > 120 {
					s = s[:120]
				}
				if !vistas[s] {
					vistas[s] = true
					halladas = append(halladas, s)
				}
				return
			}
		}
	}
	for i, b := range datos {
		if b >= 32 && b < 127 {
			if inicio < 0 {
				inicio = i
			}
		} else {
			registrar(i)
			inicio = -1
			if len(halladas) >= maxCadenas {
				return halladas
			}
		}
	}
	registrar(len(datos))
	if len(halladas) > maxCadenas {
		halladas = halladas[:maxCadenas]
	}
	return halladas
}

// MapaInspeccionarBytes inspecciona el contenido (o su primer tramo) de
// un archivo de mapa. tamanoTotal es el tamaño real del archivo.
func MapaInspeccionarBytes(nombre string, datos []byte, tamanoTotal int64) MapaInspeccion {
	insp := MapaInspeccion{
		Ruta:        nombre,
		Formato:     "desconocido",
		TamanoBytes: tamanoTotal,
		Honestidad: "sin driver SQLite: no se leyeron tablas ni teselas; " +
			"el formato se infiere de cabecera/extensión y los metadatos " +
			"son cadenas visibles en los primeros 512 KiB, sin verificar",
	}
	if len(datos) < 100 || string(datos[:16]) != "SQLite format 3\x00" {
		insp.Honestidad = "no es SQLite (sin cabecera 'SQLite format 3'): " +
			"no es MBTiles ni GeoPackage válido; " + insp.Honestidad
		return insp
	}
	insp.EsSQLite = true
	pagina := int(binary.BigEndian.Uint16(datos[16:18]))
	if pagina == 1 {
		pagina = 65536
	}
	insp.PaginaBytes = pagina
	insp.VersionUsuario = binary.BigEndian.Uint32(datos[60:64])
	insp.IDAplicacion = binary.BigEndian.Uint32(datos[68:72])
	ext := strings.ToLower(filepath.Ext(nombre))
	switch {
	case insp.IDAplicacion == 0x47504B47: // "GPKG"
		insp.Formato = "geopackage"
	case ext == ".gpkg":
		insp.Formato = "geopackage"
		insp.Honestidad += "; GeoPackage inferido solo por extensión (application_id no es GPKG)"
	case ext == ".mbtiles":
		insp.Formato = "mbtiles"
		insp.Honestidad += "; MBTiles inferido solo por extensión (no se confirmó la tabla tiles/metadata)"
	default:
		insp.Formato = "sqlite"
	}
	insp.Metadatos = mapaCadenasVisibles(datos, 20)
	return insp
}

// MapaInspeccionar lee la cabecera y un tramo acotado del archivo.
func MapaInspeccionar(ruta string) (MapaInspeccion, error) {
	info, err := os.Stat(ruta)
	if err != nil {
		return MapaInspeccion{}, err
	}
	f, err := os.Open(ruta)
	if err != nil {
		return MapaInspeccion{}, err
	}
	defer f.Close()
	leer := min(info.Size(), int64(mapaMaxLectura))
	datos := make([]byte, leer)
	if _, err := f.ReadAt(datos, 0); err != nil && leer > 0 {
		// ReadAt devuelve EOF si leyó menos; se acepta lo leído.
		if len(datos) == 0 {
			return MapaInspeccion{}, err
		}
	}
	return MapaInspeccionarBytes(ruta, datos, info.Size()), nil
}

// ---------------------------------------------------------------------
// Catálogo de fuentes de mapa offline
// ---------------------------------------------------------------------

// MapaFuente describe una fuente y si su descarga offline está permitida.
type MapaFuente struct {
	ID               string
	Nombre           string
	URL              string
	Licencia         string
	Atribucion       string
	ZoomMin          int
	ZoomMax          int
	PermitidoOffline bool
	Motivo           string
}

// MapaCatalogo devuelve las fuentes conocidas con su veredicto offline.
// La descarga masiva de teselas de servicios públicos suele estar
// prohibida por sus políticas de uso aunque el mapa sea libre: lo
// permitido es bajar extractos/datos y generar las teselas en casa.
func MapaCatalogo() []MapaFuente {
	return []MapaFuente{
		{
			ID: "osm-extracto-geofabrik", Nombre: "Extracto OpenStreetMap (Geofabrik)",
			URL: "https://download.geofabrik.de/", Licencia: "ODbL 1.0",
			Atribucion: "© OpenStreetMap contributors", ZoomMin: 0, ZoomMax: 18,
			PermitidoOffline: true,
			Motivo:           "extracto de datos para generar teselas propias (Tilemaker/Planetiler)",
		},
		{
			ID: "mbtiles-propio-osm", Nombre: "MBTiles propio desde datos OSM",
			URL: "", Licencia: "ODbL 1.0 (datos) / estilo según su licencia",
			Atribucion: "© OpenStreetMap contributors", ZoomMin: 0, ZoomMax: 18,
			PermitidoOffline: true,
			Motivo:           "teselas generadas en casa desde extracto permitido",
		},
		{
			ID: "natural-earth", Nombre: "Natural Earth",
			URL: "https://www.naturalearthdata.com/", Licencia: "Dominio público",
			Atribucion: "Natural Earth (atribución no exigida, recomendada)",
			ZoomMin:    0, ZoomMax: 10, PermitidoOffline: true,
			Motivo: "datos vectoriales/raster de dominio público",
		},
		{
			ID: "srtm-nasa", Nombre: "SRTM (NASA/USGS)",
			URL: "https://earthexplorer.usgs.gov/", Licencia: "Dominio público (NASA)",
			Atribucion: "NASA SRTM", ZoomMin: 0, ZoomMax: 14,
			PermitidoOffline: true, Motivo: "modelo de elevación de dominio público",
		},
		{
			ID: "copernicus-dem", Nombre: "Copernicus DEM GLO-30",
			URL: "https://dataspace.copernicus.eu/", Licencia: "Uso libre con atribución (Copernicus)",
			Atribucion: "© Copernicus / ESA", ZoomMin: 0, ZoomMax: 15,
			PermitidoOffline: true, Motivo: "DEM de acceso libre y gratuito con atribución",
		},
		{
			ID: "osm-teselas-publicas", Nombre: "Teselas tile.openstreetmap.org",
			URL: "https://tile.openstreetmap.org/{z}/{x}/{y}.png", Licencia: "ODbL 1.0 (datos)",
			Atribucion: "© OpenStreetMap contributors", ZoomMin: 0, ZoomMax: 19,
			PermitidoOffline: false,
			Motivo:           "la política de uso de teselas de OSM prohíbe la descarga masiva/offline; usar extracto",
		},
		{
			ID: "google-maps-teselas", Nombre: "Teselas Google Maps",
			URL: "", Licencia: "Propietaria Google",
			Atribucion: "© Google", ZoomMin: 0, ZoomMax: 21,
			PermitidoOffline: false,
			Motivo:           "términos de Google prohíben descargar/cachear teselas fuera de sus SDK",
		},
		{
			ID: "mapbox-teselas", Nombre: "Teselas Mapbox sin plan offline",
			URL: "", Licencia: "Propietaria Mapbox",
			Atribucion: "© Mapbox © OpenStreetMap contributors", ZoomMin: 0, ZoomMax: 22,
			PermitidoOffline: false,
			Motivo:           "offline solo dentro de sus SDK/planes; no descargar teselas sueltas",
		},
		{
			ID: "esri-imagenes", Nombre: "Esri World Imagery (descarga masiva)",
			URL: "", Licencia: "Propietaria Esri y proveedores",
			Atribucion: "Esri, Maxar, Earthstar Geographics", ZoomMin: 0, ZoomMax: 19,
			PermitidoOffline: false,
			Motivo:           "uso permitido vía servicios ArcGIS con atribución, no descarga masiva de teselas",
		},
	}
}

// MapaBuscarFuente busca una fuente por ID.
func MapaBuscarFuente(id string) (MapaFuente, bool) {
	for _, f := range MapaCatalogo() {
		if f.ID == id {
			return f, true
		}
	}
	return MapaFuente{}, false
}

// MapaFuentesPermitidas devuelve solo las fuentes offline permitidas.
func MapaFuentesPermitidas() []MapaFuente {
	var permitidas []MapaFuente
	for _, f := range MapaCatalogo() {
		if f.PermitidoOffline {
			permitidas = append(permitidas, f)
		}
	}
	return permitidas
}

// MapaValidarDescargaOffline dice si bajar/generar esa fuente a ese
// zoom está permitido, con el motivo en lenguaje claro.
func MapaValidarDescargaOffline(id string, zoom int) (bool, string) {
	f, ok := MapaBuscarFuente(id)
	if !ok {
		return false, "fuente desconocida: " + id
	}
	if !f.PermitidoOffline {
		return false, "rechazado: " + f.Motivo
	}
	if zoom < f.ZoomMin || zoom > f.ZoomMax {
		return false, fmt.Sprintf("zoom %d fuera del rango %d-%d de %s", zoom, f.ZoomMin, f.ZoomMax, f.Nombre)
	}
	return true, "permitido: " + f.Motivo + "; licencia " + f.Licencia + "; atribución: " + f.Atribucion
}

// ---------------------------------------------------------------------
// Paquete de salida de campo: manifiesto de capas
// ---------------------------------------------------------------------

// CampoCapa es una capa del paquete de salida (mapa, elevación, datos).
type CampoCapa struct {
	Nombre      string `json:"nombre"`
	Tipo        string `json:"tipo"` // mapa, elevacion, vector, datos
	Ruta        string `json:"ruta"`
	Formato     string `json:"formato"` // mbtiles, gpkg, hgt, geojson, json…
	Licencia    string `json:"licencia"`
	Atribucion  string `json:"atribucion"`
	ZoomMin     int    `json:"zoom_min,omitempty"`
	ZoomMax     int    `json:"zoom_max,omitempty"`
	TamanoBytes int64  `json:"tamano_bytes,omitempty"`
}

// CampoManifiesto describe un paquete de salida de campo completo.
type CampoManifiesto struct {
	Version             int         `json:"version"`
	Nombre              string      `json:"nombre"`
	CreadoUnix          int64       `json:"creado_unix"`
	Capas               []CampoCapa `json:"capas"`
	RegistrosPendientes int         `json:"registros_pendientes,omitempty"`
	Notas               []string    `json:"notas,omitempty"`
}

// CampoCrearManifiesto arma el manifiesto ordenando capas por nombre.
func CampoCrearManifiesto(nombre string, capas []CampoCapa, creadoUnix int64) CampoManifiesto {
	ordenadas := make([]CampoCapa, len(capas))
	copy(ordenadas, capas)
	sort.Slice(ordenadas, func(i, j int) bool { return ordenadas[i].Nombre < ordenadas[j].Nombre })
	return CampoManifiesto{Version: 1, Nombre: nombre, CreadoUnix: creadoUnix, Capas: ordenadas}
}

// CampoValidarManifiesto devuelve la lista de problemas (vacía = válido):
// nombre, capas duplicadas, rutas, licencia/atribución y rangos zoom.
func CampoValidarManifiesto(m CampoManifiesto) []string {
	var problemas []string
	if strings.TrimSpace(m.Nombre) == "" {
		problemas = append(problemas, "manifiesto sin nombre")
	}
	if len(m.Capas) == 0 {
		problemas = append(problemas, "manifiesto sin capas")
	}
	vistas := map[string]bool{}
	for _, capa := range m.Capas {
		if vistas[capa.Nombre] {
			problemas = append(problemas, "capa duplicada: "+capa.Nombre)
		}
		vistas[capa.Nombre] = true
		if strings.TrimSpace(capa.Ruta) == "" {
			problemas = append(problemas, "capa sin ruta: "+capa.Nombre)
		}
		if strings.TrimSpace(capa.Licencia) == "" {
			problemas = append(problemas, "capa sin licencia: "+capa.Nombre)
		}
		if strings.TrimSpace(capa.Atribucion) == "" {
			problemas = append(problemas, "capa sin atribución: "+capa.Nombre)
		}
		if capa.ZoomMin < 0 || capa.ZoomMax < capa.ZoomMin || capa.ZoomMax > 24 {
			problemas = append(problemas, fmt.Sprintf("zoom inválido en %s: %d-%d", capa.Nombre, capa.ZoomMin, capa.ZoomMax))
		}
	}
	return problemas
}

// CampoEscribirManifiesto valida y escribe el manifiesto JSON atómico.
func CampoEscribirManifiesto(ruta string, m CampoManifiesto) error {
	if problemas := CampoValidarManifiesto(m); len(problemas) > 0 {
		return fmt.Errorf("manifiesto inválido: %s", strings.Join(problemas, "; "))
	}
	datos, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return campoEscribirAtomico(ruta, append(datos, '\n'))
}

// CampoLeerManifiesto lee y valida un manifiesto JSON.
func CampoLeerManifiesto(ruta string) (CampoManifiesto, error) {
	var m CampoManifiesto
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return m, err
	}
	if err := json.Unmarshal(datos, &m); err != nil {
		return m, fmt.Errorf("manifiesto corrupto en %s: %w", ruta, err)
	}
	if problemas := CampoValidarManifiesto(m); len(problemas) > 0 {
		return m, fmt.Errorf("manifiesto inválido: %s", strings.Join(problemas, "; "))
	}
	return m, nil
}

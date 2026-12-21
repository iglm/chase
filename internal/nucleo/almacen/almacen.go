// Package almacen es el almacén durable propio que sustituye a SQLite+FTS5
// sin cgo ni dependencias: log append-only + índice invertido BM25 en disco.
//
// Formato del log (<ruta>.log), documentado y estable:
//
//	cabecera: 8 bytes "CHS5ALM1"
//	registro*: uvarint(longitud) | crc32-IEEE(4B BE) | payload JSON del Doc
//
// Formato del índice (<ruta>.idx), lectura bajo demanda (mmap-like por
// ReadAt; nada residente al arrancar, carga perezosa al primer consultar):
//
//	cabecera JSON de una línea: {"ndocs":N,"avgdl":F,"dirOff":O,"dirLen":L}\n
//	postings: por término, blob JSON [[docIdx,tf],...] en su offset
//	directorio JSON en dirOff: términos->{off,len,df}, docs->metadatos
//	  (id, colección, usuario, fuente, doi, página, fragmento, dl,
//	   offset/longitud del registro en el log, vector opcional)
//
// Solo se leen de disco los postings de los términos consultados y los
// documentos del top-k. La caché de blobs tiene techo en bytes
// (presupuesto.Declarado.CacheTechoBytes) y DescargarSiIdle la vacía junto
// al directorio tras el idle declarado. Un *Almacen es el inmutable
// compartido entre sesiones; Sesion es estado ligero por sesión.
package almacen

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"math"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/iglm/chase/internal/nucleo/presupuesto"
)

const magia = "CHS5ALM1"

// Doc es un fragmento indexable con procedencia completa.
type Doc struct {
	ID         string    `json:"id"`
	Coleccion  string    `json:"coleccion"`
	Usuario    string    `json:"usuario"`
	Fuente     string    `json:"fuente"` // ruta, URL o nota
	DOI        string    `json:"doi,omitempty"`
	Pagina     int       `json:"pagina,omitempty"`
	Fragmento  int       `json:"fragmento"` // nº de trozo dentro de la fuente
	Inicio     int       `json:"inicio"`    // offset en runas en la fuente
	Titulo     string    `json:"titulo,omitempty"`
	Texto      string    `json:"texto"`
	Vector     []float32 `json:"vector,omitempty"`
	IngeridoEn time.Time `json:"ingerido_en,omitempty"`
}

// Resultado es un acierto BM25 (y/o vectorial) con su documento.
type Resultado struct {
	Doc     Doc
	Puntaje float64
}

type metaDoc struct {
	ID, Coleccion, Usuario, Fuente, DOI, Titulo string
	Pagina, Fragmento, Inicio, DL               int
	Off, Len                                    int64
	Vector                                      []float32 `json:",omitempty"`
}
type entradaTermino struct {
	Off int64 `json:"o"`
	Len int64 `json:"l"`
	DF  int   `json:"df"`
}
type directorio struct {
	Terminos map[string]entradaTermino `json:"terminos"`
	Docs     []metaDoc                 `json:"docs"`
}
type cabeceraIdx struct {
	NDocs  int     `json:"ndocs"`
	AvgDL  float64 `json:"avgdl"`
	DirOff int64   `json:"dirOff"`
	DirLen int64   `json:"dirLen"`
}

// Almacen es el inmutable compartido entre sesiones.
type Almacen struct {
	rutaLog, rutaIdx string
	cache            *presupuesto.CacheAcotada
	idle             time.Duration

	mu        sync.Mutex
	log       *os.File
	idx       *os.File
	dir       *directorio // nil hasta la primera consulta (perezoso)
	cab       cabeceraIdx
	ultimoUso time.Time
	reloj     func() time.Time
}

// Abrir abre (o crea) el log. NO lee el índice ni el corpus: nada residente.
func Abrir(ruta string) (*Almacen, error) {
	a := &Almacen{rutaLog: ruta + ".log", rutaIdx: ruta + ".idx",
		cache: presupuesto.NuevaCache(0), idle: presupuesto.Declarado.IdleDescarga,
		reloj: time.Now}
	f, err := os.OpenFile(a.rutaLog, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	if st.Size() == 0 {
		if _, err := f.WriteString(magia); err != nil {
			f.Close()
			return nil, err
		}
	} else {
		buf := make([]byte, len(magia))
		if _, err := f.ReadAt(buf, 0); err != nil || string(buf) != magia {
			f.Close()
			return nil, errors.New("almacen: magia inválida, no es un log CHS5ALM1")
		}
	}
	a.log = f
	return a, nil
}

// Cargado dice si el directorio del índice está residente.
func (a *Almacen) Cargado() bool { a.mu.Lock(); defer a.mu.Unlock(); return a.dir != nil }

// CacheUsada expone bytes de caché para la compuerta RAM.
func (a *Almacen) CacheUsada() int64 { return a.cache.Usado() }

// Agregar anexa un documento al log (append-only, con CRC) y marca el
// índice como obsoleto en memoria; ReconstruirIndice lo regenera en disco.
func (a *Almacen) Agregar(d Doc) error {
	if d.ID == "" || d.Coleccion == "" || d.Usuario == "" {
		return errors.New("almacen: doc sin id/colección/usuario")
	}
	payload, err := json.Marshal(d)
	if err != nil {
		return err
	}
	var cab [binary.MaxVarintLen64 + 4]byte
	n := binary.PutUvarint(cab[:], uint64(len(payload)))
	binary.BigEndian.PutUint32(cab[n:], crc32.ChecksumIEEE(payload))
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, err := a.log.Write(cab[:n+4]); err != nil {
		return err
	}
	if _, err := a.log.Write(payload); err != nil {
		return err
	}
	return a.log.Sync()
}

// escanear recorre el log verificando CRC; devuelve docs y sus offsets.
// Un registro truncado/corrupto al final (caída a mitad de append) se
// descarta sin perder los anteriores: esa es la garantía append-only.
func (a *Almacen) escanear() ([]Doc, []int64, []int64, error) {
	f, err := os.Open(a.rutaLog)
	if err != nil {
		return nil, nil, nil, err
	}
	defer f.Close()
	if _, err := f.Seek(int64(len(magia)), io.SeekStart); err != nil {
		return nil, nil, nil, err
	}
	r := bufio.NewReader(f)
	off := int64(len(magia))
	var docs []Doc
	var offs, lens []int64
	for {
		inicio := off
		long, err := binary.ReadUvarint(r)
		if err != nil {
			break // EOF o cola truncada
		}
		off += int64(uvarintLen(long))
		crcBuf := make([]byte, 4)
		if _, err := io.ReadFull(r, crcBuf); err != nil {
			break
		}
		off += 4
		payload := make([]byte, long)
		if _, err := io.ReadFull(r, payload); err != nil {
			break
		}
		off += int64(long)
		if crc32.ChecksumIEEE(payload) != binary.BigEndian.Uint32(crcBuf) {
			break // corrupción: se conserva lo íntegro anterior
		}
		var d Doc
		if err := json.Unmarshal(payload, &d); err != nil {
			break
		}
		docs = append(docs, d)
		offs = append(offs, inicio)
		lens = append(lens, off-inicio)
	}
	return docs, offs, lens, nil
}

func uvarintLen(v uint64) int {
	n := 1
	for v >= 0x80 {
		v >>= 7
		n++
	}
	return n
}

// Tokenizar: minúsculas, pliega acentos latinos comunes, separa por
// no-alfanumérico. Determinista; el oráculo Python usa la misma regla.
func Tokenizar(s string) []string {
	var out []string
	var cur []rune
	flush := func() {
		if len(cur) > 0 {
			out = append(out, string(cur))
			cur = cur[:0]
		}
	}
	for _, r := range strings.ToLower(s) {
		r = plegar(r)
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			cur = append(cur, r)
		} else {
			flush()
		}
	}
	flush()
	return out
}

func plegar(r rune) rune {
	switch r {
	case 'á', 'à', 'ä', 'â':
		return 'a'
	case 'é', 'è', 'ë', 'ê':
		return 'e'
	case 'í', 'ì', 'ï', 'î':
		return 'i'
	case 'ó', 'ò', 'ö', 'ô':
		return 'o'
	case 'ú', 'ù', 'ü', 'û':
		return 'u'
	case 'ñ':
		return 'n'
	}
	return r
}

// ReconstruirIndice genera el .idx en disco (postings + directorio).
// El último doc con un ID gana (actualización por append).
func (a *Almacen) ReconstruirIndice() error {
	docs, offs, lens, err := a.escanear()
	if err != nil {
		return err
	}
	ultimo := map[string]int{}
	for i, d := range docs {
		ultimo[d.Coleccion+"\x00"+d.ID] = i
	}
	dir := directorio{Terminos: map[string]entradaTermino{}}
	postings := map[string][][2]int{}
	totalDL := 0
	for i, d := range docs {
		if ultimo[d.Coleccion+"\x00"+d.ID] != i {
			continue
		}
		toks := Tokenizar(d.Titulo + " " + d.Texto)
		idx := len(dir.Docs)
		dir.Docs = append(dir.Docs, metaDoc{ID: d.ID, Coleccion: d.Coleccion,
			Usuario: d.Usuario, Fuente: d.Fuente, DOI: d.DOI, Titulo: d.Titulo,
			Pagina: d.Pagina, Fragmento: d.Fragmento, Inicio: d.Inicio,
			DL: len(toks), Off: offs[i], Len: lens[i], Vector: d.Vector})
		totalDL += len(toks)
		tf := map[string]int{}
		for _, t := range toks {
			tf[t]++
		}
		for t, c := range tf {
			postings[t] = append(postings[t], [2]int{idx, c})
		}
	}
	avg := 0.0
	if len(dir.Docs) > 0 {
		avg = float64(totalDL) / float64(len(dir.Docs))
	}
	// Escribir: cabecera provisional, postings, directorio, reescribir cabecera.
	tmp := a.rutaIdx + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	// La cabecera es una línea JSON; reservamos espacio fijo rellenando.
	const reserva = 256
	if _, err := f.Write(bytes.Repeat([]byte{' '}, reserva-1)); err != nil {
		f.Close()
		return err
	}
	if _, err := f.Write([]byte{'\n'}); err != nil {
		f.Close()
		return err
	}
	terminos := make([]string, 0, len(postings))
	for t := range postings {
		terminos = append(terminos, t)
	}
	sort.Strings(terminos)
	pos := int64(reserva)
	for _, t := range terminos {
		blob, _ := json.Marshal(postings[t])
		if _, err := f.Write(blob); err != nil {
			f.Close()
			return err
		}
		dir.Terminos[t] = entradaTermino{Off: pos, Len: int64(len(blob)), DF: len(postings[t])}
		pos += int64(len(blob))
	}
	dirBlob, _ := json.Marshal(dir)
	if _, err := f.Write(dirBlob); err != nil {
		f.Close()
		return err
	}
	cab := cabeceraIdx{NDocs: len(dir.Docs), AvgDL: avg, DirOff: pos, DirLen: int64(len(dirBlob))}
	cabBlob, _ := json.Marshal(cab)
	if len(cabBlob) > reserva-1 {
		f.Close()
		return fmt.Errorf("almacen: cabecera idx demasiado larga")
	}
	if _, err := f.WriteAt(append(cabBlob, bytes.Repeat([]byte{' '}, reserva-1-len(cabBlob))...), 0); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp, a.rutaIdx); err != nil {
		return err
	}
	a.mu.Lock()
	a.dir = nil // fuerza recarga perezosa del índice nuevo
	if a.idx != nil {
		a.idx.Close()
		a.idx = nil
	}
	a.mu.Unlock()
	a.cache.Vaciar()
	return nil
}

// cargarIndice lee cabecera+directorio. Solo se llama al consultar.
func (a *Almacen) cargarIndice() error {
	if a.dir != nil {
		return nil
	}
	f, err := os.Open(a.rutaIdx)
	if err != nil {
		return fmt.Errorf("almacen: índice no construido (ReconstruirIndice): %w", err)
	}
	r := bufio.NewReader(f)
	linea, err := r.ReadBytes('\n')
	if err != nil {
		f.Close()
		return err
	}
	var cab cabeceraIdx
	if err := json.Unmarshal(bytes.TrimSpace(linea), &cab); err != nil {
		f.Close()
		return err
	}
	dirBlob := make([]byte, cab.DirLen)
	if _, err := f.ReadAt(dirBlob, cab.DirOff); err != nil {
		f.Close()
		return err
	}
	var dir directorio
	if err := json.Unmarshal(dirBlob, &dir); err != nil {
		f.Close()
		return err
	}
	a.idx, a.cab, a.dir = f, cab, &dir
	return nil
}

// Descargar suelta directorio y caché (tras idle o a petición).
func (a *Almacen) Descargar() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.dir = nil
	if a.idx != nil {
		a.idx.Close()
		a.idx = nil
	}
	a.cache.Vaciar()
}

// DescargarSiIdle descarga si pasó el idle declarado desde el último uso.
// Devuelve true si descargó. El integrador lo llama en su tick.
func (a *Almacen) DescargarSiIdle() bool {
	a.mu.Lock()
	idle := a.dir != nil && a.reloj().Sub(a.ultimoUso) >= a.idle
	a.mu.Unlock()
	if idle {
		a.Descargar()
	}
	return idle
}

// Filtro acota la búsqueda a una colección (aislamiento multiusuario).
type Filtro struct {
	Coleccion string // obligatorio en RAG; vacío = todas (solo uso interno)
}

// BM25 estándar k1=1.2, b=0.75, idf de Robertson con +0.5.
func puntajeBM25(tf, dl int, avgdl float64, df, n int) float64 {
	const k1, b = 1.2, 0.75
	idf := math.Log(1 + (float64(n-df)+0.5)/(float64(df)+0.5))
	return idf * float64(tf) * (k1 + 1) / (float64(tf) + k1*(1-b+b*float64(dl)/avgdl))
}

// BuscarBM25 carga el índice perezoso, lee solo postings de los términos
// de la consulta y solo los documentos del top-k.
func (a *Almacen) BuscarBM25(consulta string, filtro Filtro, topK int) ([]Resultado, error) {
	if topK <= 0 {
		topK = 10
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.cargarIndice(); err != nil {
		return nil, err
	}
	a.ultimoUso = a.reloj()
	puntajes := map[int]float64{}
	vistos := map[string]bool{}
	for _, t := range Tokenizar(consulta) {
		if vistos[t] {
			continue
		}
		vistos[t] = true
		ent, ok := a.dir.Terminos[t]
		if !ok {
			continue
		}
		blob, ok := a.cache.Obtener("p:" + t)
		if !ok {
			blob = make([]byte, ent.Len)
			if _, err := a.idx.ReadAt(blob, ent.Off); err != nil {
				return nil, err
			}
			a.cache.Poner("p:"+t, blob)
		}
		var posts [][2]int
		if err := json.Unmarshal(blob, &posts); err != nil {
			return nil, err
		}
		for _, p := range posts {
			m := a.dir.Docs[p[0]]
			if filtro.Coleccion != "" && m.Coleccion != filtro.Coleccion {
				continue
			}
			puntajes[p[0]] += puntajeBM25(p[1], m.DL, a.cab.AvgDL, ent.DF, a.cab.NDocs)
		}
	}
	return a.materializar(puntajes, topK)
}

// BuscarVector coseno sobre vectores guardados en el directorio
// (metadatos; el texto solo se lee para el top-k).
func (a *Almacen) BuscarVector(vec []float32, filtro Filtro, topK int) ([]Resultado, error) {
	if topK <= 0 {
		topK = 10
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.cargarIndice(); err != nil {
		return nil, err
	}
	a.ultimoUso = a.reloj()
	puntajes := map[int]float64{}
	for i, m := range a.dir.Docs {
		if len(m.Vector) == 0 || (filtro.Coleccion != "" && m.Coleccion != filtro.Coleccion) {
			continue
		}
		if c, ok := Coseno(vec, m.Vector); ok && c > 0 {
			puntajes[i] = c
		}
	}
	return a.materializar(puntajes, topK)
}

// Coseno entre vectores; ok=false si dimensiones distintas o norma cero.
func Coseno(x, y []float32) (float64, bool) {
	if len(x) != len(y) || len(x) == 0 {
		return 0, false
	}
	var dot, nx, ny float64
	for i := range x {
		dot += float64(x[i]) * float64(y[i])
		nx += float64(x[i]) * float64(x[i])
		ny += float64(y[i]) * float64(y[i])
	}
	if nx == 0 || ny == 0 {
		return 0, false
	}
	return dot / (math.Sqrt(nx) * math.Sqrt(ny)), true
}

func (a *Almacen) materializar(puntajes map[int]float64, topK int) ([]Resultado, error) {
	type par struct {
		idx int
		p   float64
	}
	var pares []par
	for i, p := range puntajes {
		pares = append(pares, par{i, p})
	}
	sort.Slice(pares, func(i, j int) bool {
		if pares[i].p != pares[j].p {
			return pares[i].p > pares[j].p
		}
		return a.dir.Docs[pares[i].idx].ID < a.dir.Docs[pares[j].idx].ID
	})
	if len(pares) > topK {
		pares = pares[:topK]
	}
	out := make([]Resultado, 0, len(pares))
	for _, pr := range pares {
		m := a.dir.Docs[pr.idx]
		doc, err := a.leerDoc(m)
		if err != nil {
			return nil, err
		}
		out = append(out, Resultado{Doc: doc, Puntaje: pr.p})
	}
	return out, nil
}

func (a *Almacen) leerDoc(m metaDoc) (Doc, error) {
	clave := fmt.Sprintf("d:%d", m.Off)
	if blob, ok := a.cache.Obtener(clave); ok {
		var d Doc
		err := json.Unmarshal(blob, &d)
		return d, err
	}
	raw := make([]byte, m.Len)
	if _, err := a.log.ReadAt(raw, m.Off); err != nil {
		return Doc{}, err
	}
	long, n := binary.Uvarint(raw)
	payload := raw[n+4 : n+4+int(long)]
	if crc32.ChecksumIEEE(payload) != binary.BigEndian.Uint32(raw[n:]) {
		return Doc{}, errors.New("almacen: CRC inválido al leer documento")
	}
	a.cache.Poner(clave, payload)
	var d Doc
	err := json.Unmarshal(payload, &d)
	return d, err
}

// Sesion es el estado ligero por sesión: comparte el Almacen inmutable,
// solo guarda identidad y última colección. Coste marginal ~cientos de B.
type Sesion struct {
	almacen   *Almacen
	Usuario   string
	Coleccion string
}

// NuevaSesion crea una sesión ligera sobre el inmutable compartido.
func (a *Almacen) NuevaSesion(usuario, coleccion string) *Sesion {
	return &Sesion{almacen: a, Usuario: usuario, Coleccion: coleccion}
}

// Buscar en la colección de la sesión (aislamiento por construcción).
func (s *Sesion) Buscar(consulta string, topK int) ([]Resultado, error) {
	return s.almacen.BuscarBM25(consulta, Filtro{Coleccion: s.Coleccion}, topK)
}

// Cerrar libera ficheros.
func (a *Almacen) Cerrar() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.idx != nil {
		a.idx.Close()
	}
	return a.log.Close()
}

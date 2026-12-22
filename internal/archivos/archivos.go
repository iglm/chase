// Package archivos es el explorador seguro de Chase: patrones
// cosechados de la auditoria RustyFiles (2026-12-22) reimplementados
// en Go con solo biblioteca estandar. Nada aqui ejecuta archivos,
// sigue enlaces peligrosos ni borra de forma irreversible: toda
// operacion destructiva pasa por plan, recibo y cuarentena.
package archivos

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// Entrada es una fila de listado sin cargar contenido.
type Entrada struct {
	Nombre  string    `json:"nombre"`
	Ruta    string    `json:"ruta"`
	Dir     bool      `json:"dir"`
	Enlace  bool      `json:"enlace,omitempty"`
	Tamano  int64     `json:"tamano"`
	ModTime time.Time `json:"modificado"`
}

// Pagina es una ventana de enumeracion con cursor opaco simple:
// el indice siguiente. Total=-1 cuando no se conto todo.
type Pagina struct {
	Entradas  []Entrada `json:"entradas"`
	Siguiente int       `json:"siguiente"`
	Total     int       `json:"total"`
	Completo  bool      `json:"completo"`
}

// Listar enumera una carpeta por paginas, cancelable por contexto.
// No sigue enlaces: los marca. Orden estable por nombre.
func Listar(ctx context.Context, dir string, desde, limite int) (Pagina, error) {
	if limite <= 0 {
		limite = 500
	}
	if desde < 0 {
		desde = 0
	}
	f, err := os.Open(dir)
	if err != nil {
		return Pagina{}, err
	}
	defer f.Close()
	var todas []Entrada
	for {
		if err := ctx.Err(); err != nil {
			return Pagina{}, err
		}
		lote, err := f.ReadDir(1024)
		for _, e := range lote {
			info, ierr := e.Info()
			ent := Entrada{Nombre: e.Name(), Ruta: filepath.Join(dir, e.Name()), Dir: e.IsDir(), Enlace: e.Type()&fs.ModeSymlink != 0}
			if ierr == nil {
				ent.Tamano = info.Size()
				ent.ModTime = info.ModTime()
			}
			todas = append(todas, ent)
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return Pagina{}, err
		}
	}
	sort.Slice(todas, func(i, j int) bool { return todas[i].Nombre < todas[j].Nombre })
	total := len(todas)
	if desde > total {
		desde = total
	}
	fin := desde + limite
	if fin > total {
		fin = total
	}
	return Pagina{Entradas: todas[desde:fin], Siguiente: fin, Total: total, Completo: fin >= total}, nil
}

// VistaPrevia lee como maximo maxBytes y declara truncamiento.
// Rechaza binarios evidentes salvo que se pida forzar.
type Previa struct {
	Ruta     string `json:"ruta"`
	Texto    string `json:"texto"`
	Bytes    int    `json:"bytes"`
	Tamano   int64  `json:"tamano"`
	Truncado bool   `json:"truncado"`
	Binario  bool   `json:"binario"`
	SHA256   string `json:"sha256,omitempty"`
}

func VistaPrevia(ruta string, maxBytes int) (Previa, error) {
	if maxBytes <= 0 {
		maxBytes = 8192
	}
	if maxBytes > 1<<20 {
		maxBytes = 1 << 20
	}
	info, err := os.Lstat(ruta)
	if err != nil {
		return Previa{}, err
	}
	if info.IsDir() {
		return Previa{}, fmt.Errorf("es una carpeta: %s", ruta)
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		return Previa{}, fmt.Errorf("enlace simbolico no seguido en vista previa: %s", ruta)
	}
	f, err := os.Open(ruta)
	if err != nil {
		return Previa{}, err
	}
	defer f.Close()
	buf := make([]byte, maxBytes)
	n, err := io.ReadFull(f, buf)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return Previa{}, err
	}
	buf = buf[:n]
	binario := false
	for _, b := range buf {
		if b == 0 {
			binario = true
			break
		}
	}
	texto := string(buf)
	if !utf8.ValidString(texto) {
		texto = strings.ToValidUTF8(texto, "�")
		binario = true
	}
	sum := sha256.Sum256(buf)
	return Previa{Ruta: ruta, Texto: texto, Bytes: n, Tamano: info.Size(), Truncado: info.Size() > int64(n), Binario: binario, SHA256: hex.EncodeToString(sum[:])}, nil
}

// EntradaArchivo es una fila dentro de ZIP/tar de solo lectura.
type EntradaArchivo struct {
	Nombre string `json:"nombre"`
	Dir    bool   `json:"dir"`
	Tamano int64  `json:"tamano"`
	Enlace bool   `json:"enlace,omitempty"`
}

const (
	maxEntradasArchivo = 100000
	maxBytesArchivo    = 2 << 30 // 2 GiB declarados
	maxRatioArchivo    = 200
)

func rutaSeguraArchivo(nombre string) bool {
	if nombre == "" || strings.Contains(nombre, "\\") {
		// Se acepta separador Windows solo si no escapa; se normaliza.
		nombre = strings.ReplaceAll(nombre, "\\", "/")
	}
	limpio := path.Clean("/" + nombre)
	return limpio != "/" && !strings.HasPrefix(nombre, "/") && !strings.Contains(nombre, "../") && nombre != ".." && !strings.HasSuffix(nombre, "/..")
}

// ListarArchivo lista ZIP o tar/tar.gz sin extraer nada. Rechaza
// rutas que escapan, enlaces y bombas por conteo/tamano/ratio.
func ListarArchivo(ruta string) ([]EntradaArchivo, error) {
	lower := strings.ToLower(ruta)
	switch {
	case strings.HasSuffix(lower, ".zip"):
		r, err := zip.OpenReader(ruta)
		if err != nil {
			return nil, err
		}
		defer r.Close()
		if len(r.File) > maxEntradasArchivo {
			return nil, fmt.Errorf("archivo con demasiadas entradas: %d", len(r.File))
		}
		var total, comprimido int64
		out := make([]EntradaArchivo, 0, len(r.File))
		for _, f := range r.File {
			if !rutaSeguraArchivo(f.Name) {
				return nil, fmt.Errorf("ruta peligrosa en archivo: %q", f.Name)
			}
			if f.Mode()&fs.ModeSymlink != 0 {
				return nil, fmt.Errorf("enlace simbolico en archivo: %q", f.Name)
			}
			total += int64(f.UncompressedSize64)
			comprimido += int64(f.CompressedSize64)
			if total > maxBytesArchivo {
				return nil, fmt.Errorf("archivo declara demasiado tamano: %d", total)
			}
			out = append(out, EntradaArchivo{Nombre: f.Name, Dir: strings.HasSuffix(f.Name, "/"), Tamano: int64(f.UncompressedSize64)})
		}
		if comprimido > 0 && total/comprimido > maxRatioArchivo && total > 10<<20 {
			return nil, fmt.Errorf("posible bomba de descompresion: ratio %d", total/comprimido)
		}
		return out, nil
	case strings.HasSuffix(lower, ".tar"), strings.HasSuffix(lower, ".tar.gz"), strings.HasSuffix(lower, ".tgz"):
		f, err := os.Open(ruta)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		var lector io.Reader = f
		if strings.HasSuffix(lower, ".gz") || strings.HasSuffix(lower, ".tgz") {
			gz, err := gzip.NewReader(f)
			if err != nil {
				return nil, err
			}
			defer gz.Close()
			lector = gz
		}
		tr := tar.NewReader(lector)
		var out []EntradaArchivo
		var total int64
		for {
			h, err := tr.Next()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				return nil, err
			}
			if len(out) >= maxEntradasArchivo {
				return nil, fmt.Errorf("archivo con demasiadas entradas")
			}
			if !rutaSeguraArchivo(h.Name) {
				return nil, fmt.Errorf("ruta peligrosa en archivo: %q", h.Name)
			}
			if h.Typeflag == tar.TypeSymlink || h.Typeflag == tar.TypeLink {
				return nil, fmt.Errorf("enlace en archivo: %q", h.Name)
			}
			total += h.Size
			if total > maxBytesArchivo {
				return nil, fmt.Errorf("archivo declara demasiado tamano: %d", total)
			}
			out = append(out, EntradaArchivo{Nombre: h.Name, Dir: h.Typeflag == tar.TypeDir, Tamano: h.Size})
		}
		return out, nil
	default:
		return nil, fmt.Errorf("formato no soportado en solo lectura: %s", ruta)
	}
}

// Efecto registra una operacion para el verificador.
type Efecto struct {
	Tipo    string    `json:"tipo"`
	Origen  string    `json:"origen,omitempty"`
	Destino string    `json:"destino,omitempty"`
	SHA256  string    `json:"sha256,omitempty"`
	Bytes   int64     `json:"bytes,omitempty"`
	Cuando  time.Time `json:"cuando"`
}

// Recibo es la evidencia de una operacion aplicada o planeada.
type Recibo struct {
	Operacion string   `json:"operacion"`
	Aplicado  bool     `json:"aplicado"`
	Efectos   []Efecto `json:"efectos"`
	Avisos    []string `json:"avisos,omitempty"`
}

func hashArchivo(ruta string) (string, int64, error) {
	f, err := os.Open(ruta)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	return hex.EncodeToString(h.Sum(nil)), n, err
}

// PlanCopia describe copiar/mover sin tocar nada todavia.
type PlanCopia struct {
	Origen    string `json:"origen"`
	Destino   string `json:"destino"`
	Mover     bool   `json:"mover"`
	Conflicto bool   `json:"conflicto"`
	Tamano    int64  `json:"tamano"`
	SHA256    string `json:"sha256"`
}

func PlanearCopia(origen, destino string, mover bool) (PlanCopia, error) {
	info, err := os.Lstat(origen)
	if err != nil {
		return PlanCopia{}, err
	}
	if info.IsDir() || info.Mode()&fs.ModeSymlink != 0 {
		return PlanCopia{}, fmt.Errorf("solo archivos regulares, no carpetas ni enlaces: %s", origen)
	}
	sum, n, err := hashArchivo(origen)
	if err != nil {
		return PlanCopia{}, err
	}
	_, derr := os.Lstat(destino)
	return PlanCopia{Origen: origen, Destino: destino, Mover: mover, Conflicto: derr == nil, Tamano: n, SHA256: sum}, nil
}

// AplicarCopia ejecuta el plan sin sobrescribir salvo permiso
// explicito. Escribe temporal en destino y renombra atomico.
func AplicarCopia(ctx context.Context, plan PlanCopia, sobrescribir bool) (Recibo, error) {
	if err := ctx.Err(); err != nil {
		return Recibo{}, err
	}
	if plan.Conflicto && !sobrescribir {
		return Recibo{Operacion: "copia", Avisos: []string{"conflicto: destino existe y no se sobrescribe"}}, fmt.Errorf("destino existe: %s", plan.Destino)
	}
	if err := os.MkdirAll(filepath.Dir(plan.Destino), 0o755); err != nil {
		return Recibo{}, err
	}
	in, err := os.Open(plan.Origen)
	if err != nil {
		return Recibo{}, err
	}
	defer in.Close()
	tmp, err := os.CreateTemp(filepath.Dir(plan.Destino), ".chase-archivos-*")
	if err != nil {
		return Recibo{}, err
	}
	tmpRuta := tmp.Name()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, h), in)
	if err != nil {
		tmp.Close()
		os.Remove(tmpRuta)
		return Recibo{}, err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpRuta)
		return Recibo{}, err
	}
	if hex.EncodeToString(h.Sum(nil)) != plan.SHA256 {
		os.Remove(tmpRuta)
		return Recibo{}, fmt.Errorf("hash cambio durante la copia")
	}
	if err := os.Rename(tmpRuta, plan.Destino); err != nil {
		os.Remove(tmpRuta)
		return Recibo{}, err
	}
	rec := Recibo{Operacion: "copia", Aplicado: true, Efectos: []Efecto{{Tipo: "copiar", Origen: plan.Origen, Destino: plan.Destino, SHA256: plan.SHA256, Bytes: n, Cuando: time.Now().UTC()}}}
	if plan.Mover {
		if err := os.Remove(plan.Origen); err != nil {
			rec.Avisos = append(rec.Avisos, "copia hecha pero no se pudo retirar origen: "+err.Error())
		} else {
			rec.Efectos = append(rec.Efectos, Efecto{Tipo: "retirar-origen", Origen: plan.Origen, Cuando: time.Now().UTC()})
		}
	}
	return rec, nil
}

// Cuarentena mueve a una carpeta de cuarentena con manifiesto JSON.
func Cuarentena(ruta, dirCuarentena string) (Recibo, error) {
	info, err := os.Lstat(ruta)
	if err != nil {
		return Recibo{}, err
	}
	if info.IsDir() {
		return Recibo{}, fmt.Errorf("cuarentena de carpetas no en esta version: %s", ruta)
	}
	if err := os.MkdirAll(dirCuarentena, 0o700); err != nil {
		return Recibo{}, err
	}
	sum, n, _ := hashArchivo(ruta)
	destino := filepath.Join(dirCuarentena, time.Now().UTC().Format("20060102T150405")+"-"+filepath.Base(ruta))
	plan, err := PlanearCopia(ruta, destino, true)
	if err != nil {
		return Recibo{}, err
	}
	rec, err := AplicarCopia(context.Background(), plan, false)
	if err != nil {
		return rec, err
	}
	manifiesto := map[string]any{"origen": ruta, "cuarentena": destino, "sha256": sum, "bytes": n, "cuando": time.Now().UTC()}
	b, _ := json.MarshalIndent(manifiesto, "", "  ")
	_ = os.WriteFile(destino+".json", b, 0o600)
	rec.Operacion = "cuarentena"
	return rec, nil
}

// Restaurar devuelve un archivo de cuarentena a su origen del manifiesto.
func Restaurar(rutaCuarentena string) (Recibo, error) {
	b, err := os.ReadFile(rutaCuarentena + ".json")
	if err != nil {
		return Recibo{}, err
	}
	var m struct {
		Origen string `json:"origen"`
		SHA256 string `json:"sha256"`
	}
	if err := json.Unmarshal(b, &m); err != nil {
		return Recibo{}, err
	}
	plan, err := PlanearCopia(rutaCuarentena, m.Origen, true)
	if err != nil {
		return Recibo{}, err
	}
	if m.SHA256 != "" && plan.SHA256 != m.SHA256 {
		return Recibo{}, fmt.Errorf("hash de cuarentena no coincide con manifiesto")
	}
	rec, err := AplicarCopia(context.Background(), plan, false)
	if err == nil {
		os.Remove(rutaCuarentena + ".json")
		rec.Operacion = "restaurar"
	}
	return rec, err
}

// Renombre es un cambio planeado con deshacer por recibo.
type Renombre struct {
	Origen    string `json:"origen"`
	Destino   string `json:"destino"`
	Conflicto bool   `json:"conflicto"`
}

// PlanRenombradoMasivo aplica prefijo/sufijo/reemplazo solo al nombre.
func PlanRenombradoMasivo(rutas []string, buscar, reemplazar, prefijo, sufijo string) []Renombre {
	out := make([]Renombre, 0, len(rutas))
	for _, r := range rutas {
		dir, nombre := filepath.Split(r)
		ext := filepath.Ext(nombre)
		base := strings.TrimSuffix(nombre, ext)
		if buscar != "" {
			base = strings.ReplaceAll(base, buscar, reemplazar)
		}
		nuevo := prefijo + base + sufijo + ext
		destino := filepath.Join(dir, nuevo)
		_, err := os.Lstat(destino)
		out = append(out, Renombre{Origen: r, Destino: destino, Conflicto: err == nil && destino != r})
	}
	return out
}

func AplicarRenombrado(plan []Renombre) (Recibo, error) {
	rec := Recibo{Operacion: "renombrado-masivo", Aplicado: true}
	for _, r := range plan {
		if r.Conflicto {
			return rec, fmt.Errorf("conflicto de renombrado: %s", r.Destino)
		}
	}
	for _, r := range plan {
		if r.Origen == r.Destino {
			continue
		}
		if err := os.Rename(r.Origen, r.Destino); err != nil {
			return rec, err
		}
		rec.Efectos = append(rec.Efectos, Efecto{Tipo: "renombrar", Origen: r.Origen, Destino: r.Destino, Cuando: time.Now().UTC()})
	}
	return rec, nil
}

// DeshacerRenombrado revierte un recibo de renombrado en orden inverso.
func DeshacerRenombrado(rec Recibo) (Recibo, error) {
	out := Recibo{Operacion: "deshacer-renombrado", Aplicado: true}
	for i := len(rec.Efectos) - 1; i >= 0; i-- {
		e := rec.Efectos[i]
		if e.Tipo != "renombrar" {
			continue
		}
		if err := os.Rename(e.Destino, e.Origen); err != nil {
			return out, err
		}
		out.Efectos = append(out.Efectos, Efecto{Tipo: "renombrar", Origen: e.Destino, Destino: e.Origen, Cuando: time.Now().UTC()})
	}
	return out, nil
}

// ResultadoBusqueda declara cobertura: cuantos se miraron y si corto.
type ResultadoBusqueda struct {
	Coincidencias []Entrada `json:"coincidencias"`
	Mirados       int       `json:"mirados"`
	Truncado      bool      `json:"truncado"`
	Cobertura     string    `json:"cobertura"`
}

// BuscarPorNombre recorre sin seguir enlaces, con limite y contexto.
func BuscarPorNombre(ctx context.Context, raiz, texto string, limite int) (ResultadoBusqueda, error) {
	if limite <= 0 {
		limite = 200
	}
	texto = strings.ToLower(texto)
	res := ResultadoBusqueda{Cobertura: "nombre de archivo, sin seguir enlaces, sin leer contenido"}
	err := filepath.WalkDir(raiz, func(ruta string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		res.Mirados++
		if strings.Contains(strings.ToLower(d.Name()), texto) {
			info, _ := d.Info()
			ent := Entrada{Nombre: d.Name(), Ruta: ruta, Dir: d.IsDir(), Enlace: d.Type()&fs.ModeSymlink != 0}
			if info != nil {
				ent.Tamano = info.Size()
				ent.ModTime = info.ModTime()
			}
			res.Coincidencias = append(res.Coincidencias, ent)
			if len(res.Coincidencias) >= limite {
				res.Truncado = true
				return io.EOF
			}
		}
		if d.Type()&fs.ModeSymlink != 0 && d.IsDir() {
			return fs.SkipDir
		}
		return nil
	})
	if errors.Is(err, io.EOF) {
		err = nil
	}
	return res, err
}

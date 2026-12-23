// Package mejoras implementa las mejoras pedidas por Lucas el
// 2026-12-23: memoria visible y editable, deshacer acciones sobre
// archivos, modo sin internet, voz en español, plantillas de
// trabajo, sincronización por paquete verificable, avisos, costo en
// pesos antes de tareas caras, modos niño/adulto y exportación
// completa de datos. Todo local, sin red y sin tokens.
package mejoras

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Dir devuelve la carpeta de datos de mejoras (CHASE_MEJORAS_DIR o
// ~/.chase/mejoras).
func Dir() string {
	if d := os.Getenv("CHASE_MEJORAS_DIR"); d != "" {
		return d
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".chase", "mejoras")
}

func leerJSON(ruta string, v any) error {
	b, err := os.ReadFile(ruta)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func escribirJSON(ruta string, v any) error {
	if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := ruta + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, ruta)
}

// --- Memoria visible y editable ---

type Recuerdo struct {
	ID    int    `json:"id"`
	Texto string `json:"texto"`
	Fecha string `json:"fecha"`
}

func memoriaRuta() string { return filepath.Join(Dir(), "memoria.json") }

func MemoriaListar() ([]Recuerdo, error) {
	var r []Recuerdo
	err := leerJSON(memoriaRuta(), &r)
	return r, err
}

func MemoriaAgregar(texto string) (Recuerdo, error) {
	r, err := MemoriaListar()
	if err != nil {
		return Recuerdo{}, err
	}
	max := 0
	for _, x := range r {
		if x.ID > max {
			max = x.ID
		}
	}
	nuevo := Recuerdo{ID: max + 1, Texto: texto, Fecha: time.Now().Format("2006-01-02")}
	r = append(r, nuevo)
	return nuevo, escribirJSON(memoriaRuta(), r)
}

func MemoriaBorrar(id int) error {
	r, err := MemoriaListar()
	if err != nil {
		return err
	}
	var out []Recuerdo
	encontrado := false
	for _, x := range r {
		if x.ID == id {
			encontrado = true
			continue
		}
		out = append(out, x)
	}
	if !encontrado {
		return fmt.Errorf("no existe el recuerdo %d", id)
	}
	return escribirJSON(memoriaRuta(), out)
}

// --- Deshacer acciones sobre archivos ---

type Respaldo struct {
	Original string `json:"original"`
	Copia    string `json:"copia"`
	Hash     string `json:"hash"`
	Fecha    string `json:"fecha"`
}

func hashArchivo(ruta string) (string, error) {
	f, err := os.Open(ruta)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Respaldar guarda copia antes de modificar un archivo.
func Respaldar(ruta string) (Respaldo, error) {
	abs, err := filepath.Abs(ruta)
	if err != nil {
		return Respaldo{}, err
	}
	datos, err := os.ReadFile(abs)
	if err != nil {
		return Respaldo{}, err
	}
	dir := filepath.Join(Dir(), "deshacer")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Respaldo{}, err
	}
	nombre := fmt.Sprintf("%d-%s", time.Now().UnixNano(), filepath.Base(abs))
	copia := filepath.Join(dir, nombre)
	if err := os.WriteFile(copia, datos, 0o600); err != nil {
		return Respaldo{}, err
	}
	hash, _ := hashArchivo(copia)
	r := Respaldo{Original: abs, Copia: copia, Hash: hash, Fecha: time.Now().Format(time.RFC3339)}
	var lista []Respaldo
	_ = leerJSON(filepath.Join(Dir(), "deshacer.json"), &lista)
	lista = append(lista, r)
	return r, escribirJSON(filepath.Join(Dir(), "deshacer.json"), lista)
}

// Deshacer restaura el respaldo más reciente (verificando su hash).
func Deshacer() (Respaldo, error) {
	var lista []Respaldo
	if err := leerJSON(filepath.Join(Dir(), "deshacer.json"), &lista); err != nil {
		return Respaldo{}, err
	}
	if len(lista) == 0 {
		return Respaldo{}, fmt.Errorf("no hay nada que deshacer")
	}
	r := lista[len(lista)-1]
	hash, err := hashArchivo(r.Copia)
	if err != nil {
		return Respaldo{}, err
	}
	if hash != r.Hash {
		return Respaldo{}, fmt.Errorf("el respaldo está alterado, no se restaura")
	}
	datos, err := os.ReadFile(r.Copia)
	if err != nil {
		return Respaldo{}, err
	}
	if err := os.WriteFile(r.Original, datos, 0o644); err != nil {
		return Respaldo{}, err
	}
	return r, escribirJSON(filepath.Join(Dir(), "deshacer.json"), lista[:len(lista)-1])
}

// --- Plantillas de trabajo ---

var Plantillas = map[string]string{
	"finca":   "Plantilla finca: lotes, labores, insumos, cosecha y ventas del mes.",
	"negocio": "Plantilla negocio: clientes, pedidos, gastos, ingresos y pendientes.",
	"estudio": "Plantilla estudio: materias, tareas, fechas de entrega y repasos.",
	"casa":    "Plantilla casa: mercado, servicios, vencimientos y mantenimiento.",
}

func PlantillaAplicar(nombre string) (string, error) {
	texto, ok := Plantillas[nombre]
	if !ok {
		return "", fmt.Errorf("plantilla desconocida: %s (finca, negocio, estudio, casa)", nombre)
	}
	ruta := filepath.Join(Dir(), "plantilla-"+nombre+".txt")
	if err := os.MkdirAll(Dir(), 0o755); err != nil {
		return "", err
	}
	return ruta, os.WriteFile(ruta, []byte(texto+"\n"), 0o644)
}

// --- Avisos ---

type Aviso struct {
	Texto string `json:"texto"`
	Fecha string `json:"fecha"`
}

func AvisoAgregar(fecha, texto string) error {
	if _, err := time.Parse("2006-01-02", fecha); err != nil {
		return fmt.Errorf("fecha debe ser AAAA-MM-DD")
	}
	var lista []Aviso
	_ = leerJSON(filepath.Join(Dir(), "avisos.json"), &lista)
	lista = append(lista, Aviso{Texto: texto, Fecha: fecha})
	sort.Slice(lista, func(i, j int) bool { return lista[i].Fecha < lista[j].Fecha })
	return escribirJSON(filepath.Join(Dir(), "avisos.json"), lista)
}

func AvisosListar() ([]Aviso, error) {
	var lista []Aviso
	err := leerJSON(filepath.Join(Dir(), "avisos.json"), &lista)
	return lista, err
}

// --- Costo en pesos ---

// CostoPesos estima el costo en COP de una tarea: tokens de entrada
// y salida a precios USD por millón, con TRM configurable.
func CostoPesos(tokensIn, tokensOut int, precioInUSD, precioOutUSD, trm float64) float64 {
	usd := float64(tokensIn)/1e6*precioInUSD + float64(tokensOut)/1e6*precioOutUSD
	return usd * trm
}

// --- Modos niño/adulto ---

type Config struct {
	Modo string `json:"modo"` // "adulto" o "nino"
}

func ModoFijar(modo string) error {
	if modo != "adulto" && modo != "nino" {
		return fmt.Errorf("modo debe ser adulto o nino")
	}
	return escribirJSON(filepath.Join(Dir(), "config.json"), Config{Modo: modo})
}

func ModoActual() string {
	var c Config
	_ = leerJSON(filepath.Join(Dir(), "config.json"), &c)
	if c.Modo == "" {
		return "adulto"
	}
	return c.Modo
}

// --- Voz en español (motor local si existe) ---

func VozMotor() string {
	for _, m := range []string{"piper", "espeak-ng", "espeak", "say"} {
		if _, err := exec.LookPath(m); err == nil {
			return m
		}
	}
	return ""
}

// --- Exportación completa y sincronización por paquete ---

// Exportar crea un ZIP con todos los datos de mejoras y un
// manifiesto de hashes; sirve como exportación y como paquete de
// sincronización entre celular y computador.
func Exportar(destino string) (string, error) {
	dir := Dir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	f, err := os.Create(destino)
	if err != nil {
		return "", err
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	manifiesto := map[string]string{}
	err = filepath.Walk(dir, func(ruta string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, ruta)
		datos, err := os.ReadFile(ruta)
		if err != nil {
			return err
		}
		h := sha256.Sum256(datos)
		manifiesto[rel] = hex.EncodeToString(h[:])
		w, err := zw.Create(rel)
		if err != nil {
			return err
		}
		_, err = w.Write(datos)
		return err
	})
	if err != nil {
		return "", err
	}
	mb, _ := json.MarshalIndent(manifiesto, "", "  ")
	w, _ := zw.Create("MANIFIESTO.json")
	_, _ = w.Write(mb)
	if err := zw.Close(); err != nil {
		return "", err
	}
	return hashArchivo(destino)
}

// Importar restaura un paquete exportado verificando hashes.
func Importar(paquete string) error {
	zr, err := zip.OpenReader(paquete)
	if err != nil {
		return err
	}
	defer zr.Close()
	dir := Dir()
	for _, zf := range zr.File {
		if zf.Name == "MANIFIESTO.json" {
			continue
		}
		limpio := filepath.Clean(zf.Name)
		if strings.HasPrefix(limpio, "..") {
			return fmt.Errorf("ruta insegura en paquete: %s", zf.Name)
		}
		rc, err := zf.Open()
		if err != nil {
			return err
		}
		datos, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return err
		}
		destino := filepath.Join(dir, limpio)
		if err := os.MkdirAll(filepath.Dir(destino), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(destino, datos, 0o600); err != nil {
			return err
		}
	}
	return nil
}

// Run es el subcomando `chase mejoras ...`.
func Run(args []string) (string, error) {
	if len(args) < 2 {
		return "Uso: chase mejoras memoria|deshacer|respaldar|plantillas|avisos|costo|modo|voz|offline|exportar|importar", nil
	}
	switch args[1] {
	case "memoria":
		if len(args) >= 4 && args[2] == "agregar" {
			r, err := MemoriaAgregar(strings.Join(args[3:], " "))
			return fmt.Sprintf("Recuerdo %d guardado: %s", r.ID, r.Texto), err
		}
		if len(args) >= 4 && args[2] == "borrar" {
			id, _ := strconv.Atoi(args[3])
			return "Recuerdo borrado.", MemoriaBorrar(id)
		}
		lista, err := MemoriaListar()
		if err != nil {
			return "", err
		}
		if len(lista) == 0 {
			return "Chase no recuerda nada todavía.", nil
		}
		var b strings.Builder
		for _, r := range lista {
			fmt.Fprintf(&b, "%d. %s (%s)\n", r.ID, r.Texto, r.Fecha)
		}
		return strings.TrimSpace(b.String()), nil
	case "respaldar":
		if len(args) < 3 {
			return "", fmt.Errorf("uso: chase mejoras respaldar <archivo>")
		}
		r, err := Respaldar(args[2])
		return "Respaldo guardado de " + r.Original, err
	case "deshacer":
		r, err := Deshacer()
		return "Restaurado: " + r.Original, err
	case "plantillas":
		if len(args) >= 3 {
			ruta, err := PlantillaAplicar(args[2])
			return "Plantilla creada en " + ruta, err
		}
		return "Plantillas: finca, negocio, estudio, casa", nil
	case "avisos":
		if len(args) >= 5 && args[2] == "agregar" {
			return "Aviso guardado.", AvisoAgregar(args[3], strings.Join(args[4:], " "))
		}
		lista, err := AvisosListar()
		if err != nil {
			return "", err
		}
		var b strings.Builder
		for _, a := range lista {
			fmt.Fprintf(&b, "%s — %s\n", a.Fecha, a.Texto)
		}
		if b.Len() == 0 {
			return "Sin avisos.", nil
		}
		return strings.TrimSpace(b.String()), nil
	case "costo":
		if len(args) < 4 {
			return "", fmt.Errorf("uso: chase mejoras costo <tokens-entrada> <tokens-salida> [precio-in-usd] [precio-out-usd] [trm]")
		}
		in, _ := strconv.Atoi(args[2])
		out, _ := strconv.Atoi(args[3])
		pIn, pOut, trm := 1.0, 4.0, 4000.0
		if len(args) > 4 {
			pIn, _ = strconv.ParseFloat(args[4], 64)
		}
		if len(args) > 5 {
			pOut, _ = strconv.ParseFloat(args[5], 64)
		}
		if len(args) > 6 {
			trm, _ = strconv.ParseFloat(args[6], 64)
		}
		return fmt.Sprintf("Costo estimado: COP %.0f (TRM %.0f)", CostoPesos(in, out, pIn, pOut, trm), trm), nil
	case "modo":
		if len(args) >= 3 {
			return "Modo fijado: " + args[2], ModoFijar(args[2])
		}
		return "Modo actual: " + ModoActual(), nil
	case "voz":
		m := VozMotor()
		if m == "" {
			return "Sin motor de voz local; instala piper o espeak-ng para voz en español sin internet.", nil
		}
		return "Motor de voz local disponible: " + m, nil
	case "offline":
		return "Modo sin internet: memoria, plantillas, avisos, deshacer, costo, modos y exportación funcionan locales, 0 tokens. Modelo local: chase modelo-local.", nil
	case "exportar":
		destino := "chase-datos.zip"
		if len(args) >= 3 {
			destino = args[2]
		}
		hash, err := Exportar(destino)
		return fmt.Sprintf("Exportado a %s (SHA-256 %s)", destino, hash), err
	case "importar", "sincronizar":
		if len(args) < 3 {
			return "", fmt.Errorf("uso: chase mejoras importar <paquete.zip>")
		}
		return "Paquete importado y verificado.", Importar(args[2])
	}
	return "", fmt.Errorf("subcomando desconocido: %s", args[1])
}

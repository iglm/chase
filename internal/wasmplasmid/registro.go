package wasmplasmid

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// Registro local de plásmidos Wasm: una carpeta, sin red y sin
// secretos. La carpeta guarda tres archivos de metadatos y los
// módulos instalados:
//
//	<Dir>/plasmids.json    índice de manifiestos instalados
//	<Dir>/chase.lock       lockfile: nombre, versión y SHA-256 exactos
//	<Dir>/revocados.json   lista de revocación (nombre+versión)
//	<Dir>/modules/<nombre>@<versión>/manifest.json
//	<Dir>/modules/<nombre>@<versión>/module.wasm
//
// Todo se crea con permisos 0700 (carpetas) y 0600 (archivos) y
// cada escritura es atómica (temporal en la misma carpeta +
// rename). Instalar valida con Validate antes de guardar nada;
// Cargar vuelve a validar y exige que el lockfile fije esa versión
// y ese SHA-256 exactos: si el índice, el lockfile y el módulo no
// coinciden, se niega (falla cerrada). Un plásmido revocado no se
// instala, no se carga y no se ejecuta.
//
// El modelo de confianza es el de la carpeta local: quien puede
// escribir en Dir puede reescribir índice, lockfile y revocación.
// El registro protege contra módulos alterados o sustituidos y
// contra correr versiones revocadas, no contra el dueño de la
// carpeta.

const (
	archivoIndice    = "plasmids.json"
	archivoLock      = "chase.lock"
	archivoRevocados = "revocados.json"
	carpetaModulos   = "modules"

	maxManifiestoBytes = 64 << 10
	maxMetadatosBytes  = 4 << 20
)

// Registro es el registro local rooted en Dir. El cero valor con
// Dir puesto también funciona (las carpetas se crean al usarlo);
// AbrirRegistro es la vía normal porque crea y verifica la carpeta.
type Registro struct {
	Dir string

	mu sync.Mutex
}

// entradaLock es una línea del lockfile: versión y hash exactos.
type entradaLock struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	SHA256  string `json:"sha256"`
}

type archivoIndiceJSON struct {
	Plasmids []Manifest `json:"plasmids"`
}

type archivoLockJSON struct {
	Plasmids []entradaLock `json:"plasmids"`
}

type archivoRevocadosJSON struct {
	Revocados []entradaLock `json:"revocados"`
}

// AbrirRegistro crea la carpeta del registro (0700) y sus archivos
// de metadatos vacíos si faltan (0600), sin tocar los existentes.
// Un archivo de metadatos corrupto es error, no se sobrescribe.
func AbrirRegistro(dir string) (*Registro, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, errors.New("registro de plásmidos wasm: falta la carpeta")
	}
	r := &Registro{Dir: dir}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.asegurarCarpetas(); err != nil {
		return nil, err
	}
	// Crear lo que falte y comprobar que lo existente parsea.
	if _, err := r.leerIndice(); err != nil {
		return nil, err
	}
	if _, err := r.leerLock(); err != nil {
		return nil, err
	}
	if _, err := r.leerRevocados(); err != nil {
		return nil, err
	}
	return r, nil
}

// Instalar instala un plásmido desde una carpeta origen que
// contiene manifest.json y module.wasm. Valida con Validate,
// rechaza revocados y rechaza reinstalar el mismo nombre+versión
// con otro SHA-256 (el lockfile fija el hash exacto; una versión
// nueva es la vía de actualización). Reinstalar lo idéntico es
// idempotente y devuelve el manifiesto ya registrado.
func (r *Registro) Instalar(carpetaOrigen string) (Manifest, error) {
	if strings.TrimSpace(carpetaOrigen) == "" {
		return Manifest{}, errors.New("registro de plásmidos wasm: falta la carpeta origen")
	}
	manifiestoCrudo, err := leerArchivoLimitado(filepath.Join(carpetaOrigen, "manifest.json"), maxManifiestoBytes)
	if err != nil {
		return Manifest{}, fmt.Errorf("registro de plásmidos wasm: no se pudo leer manifest.json: %w", err)
	}
	var m Manifest
	if err := decodificarEstricto(manifiestoCrudo, &m); err != nil {
		return Manifest{}, fmt.Errorf("registro de plásmidos wasm: manifest.json inválido: %w", err)
	}
	m = normalizarManifiesto(m)
	if err := validarNombreVersion(m.Name, m.Version); err != nil {
		return Manifest{}, err
	}
	modulo, err := leerArchivoLimitado(filepath.Join(carpetaOrigen, "module.wasm"), MaxModuleBytes+1)
	if err != nil {
		return Manifest{}, fmt.Errorf("registro de plásmidos wasm: no se pudo leer module.wasm: %w", err)
	}
	if err := Validate(m, modulo); err != nil {
		return Manifest{}, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.asegurarCarpetas(); err != nil {
		return Manifest{}, err
	}
	revocados, err := r.leerRevocados()
	if err != nil {
		return Manifest{}, err
	}
	if estaRevocado(revocados, m.Name, m.Version) {
		return Manifest{}, fmt.Errorf("registro de plásmidos wasm: %s@%s está revocado y no se instala", m.Name, m.Version)
	}
	indice, err := r.leerIndice()
	if err != nil {
		return Manifest{}, err
	}
	lock, err := r.leerLock()
	if err != nil {
		return Manifest{}, err
	}
	for _, e := range lock {
		if e.Name == m.Name && e.Version == m.Version && !strings.EqualFold(e.SHA256, m.SHA256) {
			return Manifest{}, fmt.Errorf("registro de plásmidos wasm: %s@%s ya está fijado en chase.lock con otro SHA-256; sube la versión para actualizar", m.Name, m.Version)
		}
	}
	yaEnIndice := false
	for _, existente := range indice {
		if existente.Name == m.Name && existente.Version == m.Version {
			if !strings.EqualFold(existente.SHA256, m.SHA256) {
				return Manifest{}, fmt.Errorf("registro de plásmidos wasm: %s@%s ya está instalado con otro SHA-256; sube la versión para actualizar", m.Name, m.Version)
			}
			yaEnIndice = true
		}
	}

	// Primero los archivos del módulo, después lockfile e índice:
	// un corte a mitad deja, como mucho, archivos sin registrar o
	// un lock sin índice, y Cargar falla cerrado en ambos casos.
	// Reinstalar lo mismo repara el estado.
	destino := r.carpetaPlasmido(m.Name, m.Version)
	if err := asegurarCarpetaSegura(destino); err != nil {
		return Manifest{}, err
	}
	manifiestoJSON, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return Manifest{}, err
	}
	if err := escribirAtomico(filepath.Join(destino, "manifest.json"), append(manifiestoJSON, '\n')); err != nil {
		return Manifest{}, err
	}
	if err := escribirAtomico(filepath.Join(destino, "module.wasm"), modulo); err != nil {
		return Manifest{}, err
	}

	yaEnLock := false
	for _, e := range lock {
		if e.Name == m.Name && e.Version == m.Version {
			yaEnLock = true
		}
	}
	if !yaEnLock {
		lock = append(lock, entradaLock{Name: m.Name, Version: m.Version, SHA256: m.SHA256})
		ordenarLock(lock)
		if err := r.escribirJSON(archivoLock, archivoLockJSON{Plasmids: lock}); err != nil {
			return Manifest{}, err
		}
	}
	if !yaEnIndice {
		indice = append(indice, m)
		ordenarManifiestos(indice)
		if err := r.escribirJSON(archivoIndice, archivoIndiceJSON{Plasmids: indice}); err != nil {
			return Manifest{}, err
		}
	}
	return clonarManifiesto(m), nil
}

// Listar devuelve los manifiestos instalados, ordenados por
// nombre y versión, incluidos los revocados (la revocación impide
// correrlos, no los borra del índice). Si el índice no se puede
// leer devuelve nil; Cargar y Buscar sí reportan el error.
func (r *Registro) Listar() []Manifest {
	r.mu.Lock()
	defer r.mu.Unlock()
	indice, err := r.leerIndice()
	if err != nil {
		return nil
	}
	ordenarManifiestos(indice)
	salida := make([]Manifest, len(indice))
	for i, m := range indice {
		salida[i] = clonarManifiesto(m)
	}
	return salida
}

// Buscar devuelve el manifiesto que Cargar(nombre) cargaría: la
// versión más alta instalada con ese nombre. El segundo valor es
// false si no hay ninguna o el índice no se puede leer.
func (r *Registro) Buscar(nombre string) (Manifest, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	indice, err := r.leerIndice()
	if err != nil {
		return Manifest{}, false
	}
	m, ok := versionMasAlta(indice, nombre)
	if !ok {
		return Manifest{}, false
	}
	return clonarManifiesto(m), true
}

// Revocar marca nombre+versión como revocado en revocados.json.
// Es idempotente y también acepta revocar algo aún no instalado
// (revocación preventiva: tampoco se podrá instalar después).
// Desde ese momento Cargar y Ejecutar se niegan a correrlo.
func (r *Registro) Revocar(nombre, version string) error {
	nombre = strings.TrimSpace(nombre)
	version = strings.TrimSpace(version)
	if err := validarNombreVersion(nombre, version); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.asegurarCarpetas(); err != nil {
		return err
	}
	revocados, err := r.leerRevocados()
	if err != nil {
		return err
	}
	if estaRevocado(revocados, nombre, version) {
		return nil
	}
	// Anotar el hash instalado si se conoce, como pista forense;
	// la revocación manda por nombre+versión, sea cual sea el hash.
	sha := ""
	if indice, err := r.leerIndice(); err == nil {
		for _, m := range indice {
			if m.Name == nombre && m.Version == version {
				sha = m.SHA256
			}
		}
	}
	revocados = append(revocados, entradaLock{Name: nombre, Version: version, SHA256: sha})
	ordenarLock(revocados)
	return r.escribirJSON(archivoRevocados, archivoRevocadosJSON{Revocados: revocados})
}

// EsRevocado dice si el manifiesto está en la lista de revocación
// (por nombre+versión, sin importar el hash que traiga).
func (r *Registro) EsRevocado(m Manifest) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	revocados, err := r.leerRevocados()
	if err != nil {
		// Sin poder leer la lista no se afirma que esté revocado,
		// pero Cargar/Ejecutar fallan cerrados con el error.
		return false
	}
	return estaRevocado(revocados, strings.TrimSpace(m.Name), strings.TrimSpace(m.Version))
}

// Cargar devuelve el manifiesto y los bytes del módulo de la
// versión más alta instalada con ese nombre, listos para
// RunExport. Se niega si esa versión está revocada (sin bajar en
// silencio a una versión anterior: para eso está CargarVersion),
// si el lockfile no fija esa versión y ese SHA-256 exactos, o si
// el módulo guardado ya no pasa Validate.
func (r *Registro) Cargar(nombre string) (Manifest, []byte, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	indice, err := r.leerIndice()
	if err != nil {
		return Manifest{}, nil, err
	}
	m, ok := versionMasAlta(indice, nombre)
	if !ok {
		return Manifest{}, nil, fmt.Errorf("registro de plásmidos wasm: %q no está instalado", nombre)
	}
	return r.cargarExacto(m)
}

// CargarVersion es Cargar para una versión exacta.
func (r *Registro) CargarVersion(nombre, version string) (Manifest, []byte, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	indice, err := r.leerIndice()
	if err != nil {
		return Manifest{}, nil, err
	}
	for _, m := range indice {
		if m.Name == nombre && m.Version == version {
			return r.cargarExacto(m)
		}
	}
	return Manifest{}, nil, fmt.Errorf("registro de plásmidos wasm: %s@%s no está instalado", nombre, version)
}

// Ejecutar carga el plásmido por nombre y corre la función
// exportada con RunExport. Un plásmido revocado se niega aquí
// antes de instanciar nada.
func (r *Registro) Ejecutar(ctx context.Context, nombre, export string, args ...uint64) ([]uint64, error) {
	m, modulo, err := r.Cargar(nombre)
	if err != nil {
		return nil, err
	}
	return RunExport(ctx, m, modulo, export, args...)
}

// cargarExacto verifica revocación, lockfile y módulo guardado.
// El llamador ya tiene r.mu.
func (r *Registro) cargarExacto(m Manifest) (Manifest, []byte, error) {
	revocados, err := r.leerRevocados()
	if err != nil {
		return Manifest{}, nil, err
	}
	if estaRevocado(revocados, m.Name, m.Version) {
		return Manifest{}, nil, fmt.Errorf("registro de plásmidos wasm: %s@%s está revocado y no se corre", m.Name, m.Version)
	}
	lock, err := r.leerLock()
	if err != nil {
		return Manifest{}, nil, err
	}
	fijado := false
	for _, e := range lock {
		if e.Name == m.Name && e.Version == m.Version {
			if !strings.EqualFold(e.SHA256, m.SHA256) {
				return Manifest{}, nil, fmt.Errorf("registro de plásmidos wasm: chase.lock fija %s@%s con otro SHA-256 y no se corre", m.Name, m.Version)
			}
			fijado = true
		}
	}
	if !fijado {
		return Manifest{}, nil, fmt.Errorf("registro de plásmidos wasm: %s@%s no está fijado en chase.lock y no se corre", m.Name, m.Version)
	}

	carpeta := r.carpetaPlasmido(m.Name, m.Version)
	manifiestoCrudo, err := leerArchivoLimitado(filepath.Join(carpeta, "manifest.json"), maxManifiestoBytes)
	if err != nil {
		return Manifest{}, nil, fmt.Errorf("registro de plásmidos wasm: no se pudo leer el manifiesto guardado de %s@%s: %w", m.Name, m.Version, err)
	}
	var guardado Manifest
	if err := decodificarEstricto(manifiestoCrudo, &guardado); err != nil {
		return Manifest{}, nil, fmt.Errorf("registro de plásmidos wasm: manifiesto guardado de %s@%s inválido: %w", m.Name, m.Version, err)
	}
	guardado = normalizarManifiesto(guardado)
	if guardado.Name != m.Name || guardado.Version != m.Version || !strings.EqualFold(guardado.SHA256, m.SHA256) {
		return Manifest{}, nil, fmt.Errorf("registro de plásmidos wasm: el manifiesto guardado de %s@%s no coincide con el índice y no se corre", m.Name, m.Version)
	}
	modulo, err := leerArchivoLimitado(filepath.Join(carpeta, "module.wasm"), MaxModuleBytes+1)
	if err != nil {
		return Manifest{}, nil, fmt.Errorf("registro de plásmidos wasm: no se pudo leer el módulo guardado de %s@%s: %w", m.Name, m.Version, err)
	}
	if err := Validate(m, modulo); err != nil {
		return Manifest{}, nil, err
	}
	return clonarManifiesto(m), modulo, nil
}

func (r *Registro) carpetaPlasmido(nombre, version string) string {
	return filepath.Join(r.Dir, carpetaModulos, nombre+"@"+version)
}

// asegurarCarpetas crea Dir y Dir/modules con 0700. El llamador
// ya tiene r.mu (o está en AbrirRegistro).
func (r *Registro) asegurarCarpetas() error {
	if strings.TrimSpace(r.Dir) == "" {
		return errors.New("registro de plásmidos wasm: falta la carpeta")
	}
	if err := asegurarCarpetaSegura(r.Dir); err != nil {
		return err
	}
	return asegurarCarpetaSegura(filepath.Join(r.Dir, carpetaModulos))
}

// asegurarCarpetaSegura crea la carpeta con 0700 si falta y se
// niega si la ruta existe como enlace simbólico o no es carpeta.
func asegurarCarpetaSegura(ruta string) error {
	info, err := os.Lstat(ruta)
	if err == nil {
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return fmt.Errorf("registro de plásmidos wasm: %s existe y no es una carpeta", ruta)
		}
		return os.Chmod(ruta, 0o700)
	}
	if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(ruta, 0o700); err != nil {
		return err
	}
	// MkdirAll respeta la umask: fijar 0700 explícito.
	return os.Chmod(ruta, 0o700)
}

// leerIndice lee plasmids.json, creándolo vacío si falta.
func (r *Registro) leerIndice() ([]Manifest, error) {
	var f archivoIndiceJSON
	if err := r.leerJSON(archivoIndice, &f); err != nil {
		return nil, err
	}
	salida := make([]Manifest, 0, len(f.Plasmids))
	for _, m := range f.Plasmids {
		salida = append(salida, normalizarManifiesto(m))
	}
	return salida, nil
}

// leerLock lee chase.lock, creándolo vacío si falta.
func (r *Registro) leerLock() ([]entradaLock, error) {
	var f archivoLockJSON
	if err := r.leerJSON(archivoLock, &f); err != nil {
		return nil, err
	}
	return normalizarEntradas(f.Plasmids), nil
}

// leerRevocados lee revocados.json, creándolo vacío si falta.
func (r *Registro) leerRevocados() ([]entradaLock, error) {
	var f archivoRevocadosJSON
	if err := r.leerJSON(archivoRevocados, &f); err != nil {
		return nil, err
	}
	return normalizarEntradas(f.Revocados), nil
}

func (r *Registro) leerJSON(nombre string, destino any) error {
	if strings.TrimSpace(r.Dir) == "" {
		return errors.New("registro de plásmidos wasm: falta la carpeta")
	}
	ruta := filepath.Join(r.Dir, nombre)
	datos, err := leerArchivoLimitado(ruta, maxMetadatosBytes)
	if errors.Is(err, os.ErrNotExist) {
		if err := r.asegurarCarpetas(); err != nil {
			return err
		}
		// Crear vacío según el tipo esperado.
		switch destino.(type) {
		case *archivoIndiceJSON:
			return r.escribirJSON(nombre, archivoIndiceJSON{Plasmids: []Manifest{}})
		case *archivoLockJSON:
			return r.escribirJSON(nombre, archivoLockJSON{Plasmids: []entradaLock{}})
		case *archivoRevocadosJSON:
			return r.escribirJSON(nombre, archivoRevocadosJSON{Revocados: []entradaLock{}})
		default:
			return fmt.Errorf("registro de plásmidos wasm: tipo de metadatos desconocido para %s", nombre)
		}
	}
	if err != nil {
		return fmt.Errorf("registro de plásmidos wasm: no se pudo leer %s: %w", nombre, err)
	}
	if err := decodificarEstricto(datos, destino); err != nil {
		return fmt.Errorf("registro de plásmidos wasm: %s corrupto, no se sobrescribe: %w", nombre, err)
	}
	return nil
}

func (r *Registro) escribirJSON(nombre string, valor any) error {
	datos, err := json.MarshalIndent(valor, "", "  ")
	if err != nil {
		return err
	}
	return escribirAtomico(filepath.Join(r.Dir, nombre), append(datos, '\n'))
}

// escribirAtomico escribe con 0600 vía temporal en la misma
// carpeta, fsync y rename; el lector nunca ve un archivo a medias.
func escribirAtomico(ruta string, datos []byte) error {
	carpeta := filepath.Dir(ruta)
	tmp, err := os.CreateTemp(carpeta, ".tmp-*")
	if err != nil {
		return err
	}
	nombreTmp := tmp.Name()
	defer os.Remove(nombreTmp) // no-op tras el rename
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(datos); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(nombreTmp, ruta); err != nil {
		return err
	}
	// fsync de la carpeta para que el rename sobreviva un corte.
	if d, err := os.Open(carpeta); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	return nil
}

// leerArchivoLimitado lee como máximo limite+1 bytes y falla si
// el archivo pasa del límite.
func leerArchivoLimitado(ruta string, limite int64) ([]byte, error) {
	f, err := os.Open(ruta)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	datos, err := io.ReadAll(io.LimitReader(f, limite+1))
	if err != nil {
		return nil, err
	}
	if int64(len(datos)) > limite {
		return nil, fmt.Errorf("%s pasa del tope de %d bytes", filepath.Base(ruta), limite)
	}
	return datos, nil
}

func decodificarEstricto(datos []byte, destino any) error {
	dec := json.NewDecoder(bytes.NewReader(datos))
	dec.DisallowUnknownFields()
	if err := dec.Decode(destino); err != nil {
		return err
	}
	if dec.More() {
		return errors.New("datos extra tras el JSON")
	}
	return nil
}

// validarNombreVersion impide que nombre o versión escapen de la
// carpeta del registro al formar rutas (sin separadores ni "..").
func validarNombreVersion(nombre, version string) error {
	if !nombreSeguro(nombre) {
		return fmt.Errorf("registro de plásmidos wasm: nombre %q no válido (letras, dígitos, '.', '_' y '-')", nombre)
	}
	if !nombreSeguro(version) {
		return fmt.Errorf("registro de plásmidos wasm: versión %q no válida (letras, dígitos, '.', '_' y '-')", version)
	}
	return nil
}

func nombreSeguro(s string) bool {
	if s == "" || s == "." || s == ".." || strings.HasPrefix(s, ".") || strings.Contains(s, "..") {
		return false
	}
	for _, c := range s {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		case c == '.' || c == '_' || c == '-' || c == '+':
		default:
			return false
		}
	}
	return true
}

func normalizarManifiesto(m Manifest) Manifest {
	m.Name = strings.TrimSpace(m.Name)
	m.Version = strings.TrimSpace(m.Version)
	m.SHA256 = strings.ToLower(strings.TrimSpace(m.SHA256))
	if m.Capabilities == nil {
		m.Capabilities = []string{}
	} else {
		m.Capabilities = append([]string(nil), m.Capabilities...)
	}
	return m
}

func clonarManifiesto(m Manifest) Manifest {
	return normalizarManifiesto(m)
}

func normalizarEntradas(entradas []entradaLock) []entradaLock {
	salida := make([]entradaLock, 0, len(entradas))
	for _, e := range entradas {
		e.Name = strings.TrimSpace(e.Name)
		e.Version = strings.TrimSpace(e.Version)
		e.SHA256 = strings.ToLower(strings.TrimSpace(e.SHA256))
		salida = append(salida, e)
	}
	return salida
}

func estaRevocado(revocados []entradaLock, nombre, version string) bool {
	for _, e := range revocados {
		if e.Name == nombre && e.Version == version {
			return true
		}
	}
	return false
}

func versionMasAlta(indice []Manifest, nombre string) (Manifest, bool) {
	var mejor Manifest
	ok := false
	for _, m := range indice {
		if m.Name != nombre {
			continue
		}
		if !ok || compararVersiones(m.Version, mejor.Version) > 0 {
			mejor = m
			ok = true
		}
	}
	return mejor, ok
}

// compararVersiones compara versiones por tramos separados por
// '.': numérico cuando ambos tramos son números (1.10 > 1.9),
// lexicográfico en caso contrario.
func compararVersiones(a, b string) int {
	pa := strings.Split(a, ".")
	pb := strings.Split(b, ".")
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var sa, sb string
		if i < len(pa) {
			sa = pa[i]
		}
		if i < len(pb) {
			sb = pb[i]
		}
		na, errA := strconv.Atoi(sa)
		nb, errB := strconv.Atoi(sb)
		if errA == nil && errB == nil {
			if na != nb {
				if na < nb {
					return -1
				}
				return 1
			}
			continue
		}
		if sa != sb {
			if sa < sb {
				return -1
			}
			return 1
		}
	}
	return 0
}

func ordenarManifiestos(ms []Manifest) {
	sort.Slice(ms, func(i, j int) bool {
		if ms[i].Name != ms[j].Name {
			return ms[i].Name < ms[j].Name
		}
		return compararVersiones(ms[i].Version, ms[j].Version) < 0
	})
}

func ordenarLock(es []entradaLock) {
	sort.Slice(es, func(i, j int) bool {
		if es[i].Name != es[j].Name {
			return es[i].Name < es[j].Name
		}
		return compararVersiones(es[i].Version, es[j].Version) < 0
	})
}

// Package updater comprueba si hay una versión nueva de Chase en
// GitHub Releases y, cuando se le pide, la descarga, verifica su
// SHA-256 contra el SHA256SUMS.txt de la release y reemplaza el
// ejecutable actual de forma atómica, dejando el anterior como
// respaldo ".prev". Nunca usa shell: descarga con net/http (vía
// httpx, para que el DNS también funcione en Android/Termux),
// extrae tar.gz/zip con la stdlib y renombra archivos.
//
// Seguridad: solo https (http únicamente contra localhost, para
// tests), topes de tamaño en todo lo descargado y extraído, y el
// binario nuevo solo pisa el actual después de que el checksum
// coincide. Los errores salen en español y dicen qué falló.
package updater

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
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/buildinfo"
	"github.com/iglm/chase/internal/httpx"
	"github.com/iglm/chase/internal/statefile"
)

// DefaultAPIURL es el endpoint de la última release de Chase en
// GitHub. La variable de entorno CHASE_UPDATE_API_URL lo reemplaza
// (tests, espejos).
const DefaultAPIURL = "https://api.github.com/repos/iglm/chase/releases/latest"

// MaxDownloadBytes es el tope para el asset descargado y para el
// binario extraído: 200 MB. Una release de Chase pesa unos pocos MB;
// algo más grande que esto no es una release, es un problema.
const MaxDownloadBytes = 200 << 20

const (
	maxCheckBytes     = 4 << 20 // respuesta JSON de GitHub
	maxChecksumsBytes = 1 << 20 // SHA256SUMS.txt
	maxArchiveEntries = 10000   // entradas a escanear en tar/zip
	checkTimeout      = 8 * time.Second
	applyTimeout      = 10 * time.Minute
	stateSchema       = 1
)

// Release es una release de GitHub ya interpretada: Tag tal como
// viene ("v0.11.0"), Version sin la v ("0.11.0"), URL de la página
// de la release, Assets como mapa nombre -> URL de descarga y
// Notes con el cuerpo de la release.
type Release struct {
	Tag     string
	Version string
	URL     string
	Assets  map[string]string
	Notes   string
}

// --- semver ---------------------------------------------------------

// parseSemver parte una versión "v1.2.3-beta.1+build" en núcleo y
// prerelease. Acepta de 1 a 3 componentes numéricos (los que falten
// valen 0) y la v inicial opcional. El metadato de build se ignora,
// como manda semver.
func parseSemver(v string) (core [3]uint64, pre []string, err error) {
	s := strings.TrimSpace(v)
	s = strings.TrimPrefix(s, "v")
	s = strings.TrimPrefix(s, "V")
	if s == "" {
		return core, nil, fmt.Errorf("versión vacía")
	}
	if i := strings.IndexByte(s, '+'); i >= 0 {
		s = s[:i]
	}
	if i := strings.IndexByte(s, '-'); i >= 0 {
		prePart := s[i+1:]
		s = s[:i]
		if prePart == "" {
			return core, nil, fmt.Errorf("versión %q con prerelease vacío", v)
		}
		pre = strings.Split(prePart, ".")
		for _, id := range pre {
			if id == "" {
				return core, nil, fmt.Errorf("versión %q con identificador de prerelease vacío", v)
			}
		}
	}
	parts := strings.Split(s, ".")
	if len(parts) > 3 {
		return core, nil, fmt.Errorf("versión %q con más de 3 componentes", v)
	}
	for i, p := range parts {
		n, perr := strconv.ParseUint(p, 10, 64)
		if perr != nil {
			return core, nil, fmt.Errorf("versión %q con componente no numérico %q", v, p)
		}
		core[i] = n
	}
	return core, pre, nil
}

// Compare compara dos versiones semver (con o sin v): devuelve -1 si
// a < b, 0 si son equivalentes y 1 si a > b. Sigue las reglas de
// precedencia de semver.org, incluido prerelease (1.0.0-alpha <
// 1.0.0) y que el metadato +build no cuenta.
func Compare(a, b string) (int, error) {
	ca, pa, err := parseSemver(a)
	if err != nil {
		return 0, err
	}
	cb, pb, err := parseSemver(b)
	if err != nil {
		return 0, err
	}
	for i := 0; i < 3; i++ {
		if ca[i] != cb[i] {
			if ca[i] < cb[i] {
				return -1, nil
			}
			return 1, nil
		}
	}
	// Mismo núcleo: sin prerelease gana sobre con prerelease.
	if len(pa) == 0 && len(pb) == 0 {
		return 0, nil
	}
	if len(pa) == 0 {
		return 1, nil
	}
	if len(pb) == 0 {
		return -1, nil
	}
	for i := 0; i < len(pa) && i < len(pb); i++ {
		na, aNum := strconv.ParseUint(pa[i], 10, 64)
		nb, bNum := strconv.ParseUint(pb[i], 10, 64)
		switch {
		case aNum == nil && bNum == nil:
			if na != nb {
				if na < nb {
					return -1, nil
				}
				return 1, nil
			}
		case aNum == nil: // numérico < alfanumérico
			return -1, nil
		case bNum == nil:
			return 1, nil
		default:
			if c := strings.Compare(pa[i], pb[i]); c != 0 {
				return c, nil
			}
		}
	}
	// Prefijo igual: la lista más corta es menor.
	switch {
	case len(pa) < len(pb):
		return -1, nil
	case len(pa) > len(pb):
		return 1, nil
	}
	return 0, nil
}

// IsNewer dice si candidate es estrictamente mayor que current.
func IsNewer(candidate, current string) (bool, error) {
	c, err := Compare(candidate, current)
	if err != nil {
		return false, err
	}
	return c > 0, nil
}

// --- URLs y descarga -------------------------------------------------

// validateURL exige https; http solo se acepta contra localhost o
// una IP de loopback (los tests con httptest). Así un override o un
// asset manipulado no puede bajar el binario en claro.
func validateURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("URL inválida %q: %w", raw, err)
	}
	if u.Host == "" {
		return fmt.Errorf("URL sin host: %q", raw)
	}
	switch u.Scheme {
	case "https":
		return nil
	case "http":
		host := u.Hostname()
		if host == "localhost" {
			return nil
		}
		if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
			return nil
		}
		return fmt.Errorf("URL http no permitida fuera de localhost: %q", raw)
	default:
		return fmt.Errorf("esquema de URL no permitido %q en %q (solo https)", u.Scheme, raw)
	}
}

// client arma el cliente httpx con timeout y con validación de cada
// redirección (GitHub redirige los assets a otro host https; una
// redirección a http en claro se rechaza).
func client(timeout time.Duration) *http.Client {
	c := httpx.Client(timeout)
	c.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return fmt.Errorf("demasiadas redirecciones descargando la actualización")
		}
		return validateURL(req.URL.String())
	}
	return c
}

// get descarga rawURL escribiendo en w con tope de bytes y devuelve
// el SHA-256 de lo descargado. what nombra lo que se baja para los
// errores ("la lista de checksums", etc.).
func get(ctx context.Context, c *http.Client, rawURL, what string, limit int64, w io.Writer) (string, error) {
	if err := validateURL(rawURL); err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", fmt.Errorf("no se pudo preparar la descarga de %s: %w", what, err)
	}
	req.Header.Set("User-Agent", "chase/"+buildinfo.Version)
	resp, err := c.Do(req)
	if err != nil {
		return "", fmt.Errorf("no se pudo descargar %s: %w", what, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("descargando %s: el servidor respondió %s", what, resp.Status)
	}
	if resp.ContentLength > limit {
		return "", fmt.Errorf("%s pesa %d bytes y supera el tope de %d bytes; no se descarga", what, resp.ContentLength, limit)
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(w, h), io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return "", fmt.Errorf("se cortó la descarga de %s: %w", what, err)
	}
	if n > limit {
		return "", fmt.Errorf("%s supera el tope de %d bytes; descarga descartada", what, limit)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// --- Check -----------------------------------------------------------

type githubRelease struct {
	TagName string `json:"tag_name"`
	HTMLURL string `json:"html_url"`
	Body    string `json:"body"`
	Assets  []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

// Check consulta la última release en GitHub (o en
// CHASE_UPDATE_API_URL si está definida) con timeout de 8 segundos
// y devuelve la release junto con si es más nueva que la versión en
// ejecución (buildinfo.Version). Si la versión en ejecución no es
// semver válido (build de desarrollo), se reporta disponible=true:
// no se puede probar que esté al día.
func Check(ctx context.Context) (Release, bool, error) {
	apiURL := strings.TrimSpace(os.Getenv("CHASE_UPDATE_API_URL"))
	if apiURL == "" {
		apiURL = DefaultAPIURL
	}
	if err := validateURL(apiURL); err != nil {
		return Release{}, false, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return Release{}, false, fmt.Errorf("no se pudo preparar la consulta de actualización: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "chase/"+buildinfo.Version)
	resp, err := client(checkTimeout).Do(req)
	if err != nil {
		return Release{}, false, fmt.Errorf("no se pudo consultar si hay actualización: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		// La API pública sin autenticar tiene un límite bajo por IP
		// (60/hora): al agotarse responde 403/429 aunque la release
		// exista. No es un fallo de Chase ni del usuario: se sigue
		// la redirección pública de Releases, que no usa esa cuota,
		// y las URLs de assets se construyen con el patrón estable
		// de descarga. El checksum se sigue verificando en Apply.
		if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
			if rel, available, ferr := checkViaLatestRedirect(ctx, apiURL); ferr == nil {
				return rel, available, nil
			}
		}
		return Release{}, false, fmt.Errorf("consultando la última versión: GitHub respondió %s (suele ser el límite temporal de su API pública; espera unos minutos o repite el instalador)", resp.Status)
	}
	var gh githubRelease
	dec := json.NewDecoder(io.LimitReader(resp.Body, maxCheckBytes))
	if err := dec.Decode(&gh); err != nil {
		return Release{}, false, fmt.Errorf("la respuesta de GitHub no se pudo leer como JSON: %w", err)
	}
	rel := Release{
		Tag:    strings.TrimSpace(gh.TagName),
		URL:    gh.HTMLURL,
		Assets: make(map[string]string, len(gh.Assets)),
		Notes:  gh.Body,
	}
	rel.Version = strings.TrimPrefix(rel.Tag, "v")
	if rel.Tag == "" {
		return Release{}, false, fmt.Errorf("la respuesta de GitHub no trae tag_name; no se sabe qué versión es")
	}
	if _, _, err := parseSemver(rel.Version); err != nil {
		return Release{}, false, fmt.Errorf("la última release tiene un tag que no es semver: %w", err)
	}
	for _, a := range gh.Assets {
		if a.Name != "" && a.URL != "" {
			rel.Assets[a.Name] = a.URL
		}
	}
	available, err := IsNewer(rel.Version, buildinfo.Version)
	if err != nil {
		// Versión local no semver (desarrollo): no bloquear el aviso.
		return rel, true, nil
	}
	return rel, available, nil
}

// knownAssetNames son los assets que publica release.yml; con el
// tag basta para construir sus URLs de descarga sin la API.
var knownAssetNames = []string{
	"chase-linux-amd64.tar.gz", "chase-linux-arm64.tar.gz",
	"chase-linux-armv7.tar.gz", "chase-linux-armv6.tar.gz",
	"chase-linux-386.tar.gz", "chase-linux-riscv64.tar.gz",
	"chase-linux-ppc64le.tar.gz", "chase-linux-s390x.tar.gz",
	"chase-linux-amd64.deb", "chase-linux-arm64.deb",
	"chase-linux-armv7.deb", "chase-linux-386.deb",
	"chase-windows-amd64.zip", "chase-macos-amd64.tar.gz",
	"chase-macos-arm64.tar.gz", "chase-termux-android-arm64.tar.gz",
	"Chase.apk", "Chase.apk.sha256", "SHA256SUMS.txt",
}

// checkViaLatestRedirect resuelve la última release siguiendo la
// redirección pública https://github.com/<owner>/<repo>/releases/latest
// -> .../releases/tag/<tag>, sin consumir la cuota de la API.
// Solo aplica si apiURL tiene forma .../repos/<owner>/<repo>/releases/latest.
func checkViaLatestRedirect(ctx context.Context, apiURL string) (Release, bool, error) {
	u, err := url.Parse(apiURL)
	if err != nil {
		return Release{}, false, err
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) != 5 || parts[0] != "repos" || parts[3] != "releases" || parts[4] != "latest" {
		return Release{}, false, fmt.Errorf("URL de actualización sin forma de repo de GitHub: %q", apiURL)
	}
	owner, repo := parts[1], parts[2]
	origin := u.Scheme + "://" + u.Host
	if u.Host == "api.github.com" {
		origin = "https://github.com"
	}
	latestURL := origin + "/" + owner + "/" + repo + "/releases/latest"
	if err := validateURL(latestURL); err != nil {
		return Release{}, false, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, latestURL, nil)
	if err != nil {
		return Release{}, false, err
	}
	req.Header.Set("User-Agent", "chase/"+buildinfo.Version)
	c := client(checkTimeout)
	c.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}
	resp, err := c.Do(req)
	if err != nil {
		return Release{}, false, err
	}
	defer resp.Body.Close()
	loc := resp.Header.Get("Location")
	if loc == "" {
		return Release{}, false, fmt.Errorf("la página de releases no redirigió al tag (HTTP %s)", resp.Status)
	}
	lu, err := url.Parse(loc)
	if err != nil {
		return Release{}, false, err
	}
	if !lu.IsAbs() {
		base, _ := url.Parse(latestURL)
		lu = base.ResolveReference(lu)
	}
	if err := validateURL(lu.String()); err != nil {
		return Release{}, false, err
	}
	lparts := strings.Split(strings.Trim(lu.Path, "/"), "/")
	if len(lparts) != 5 || lparts[2] != "releases" || lparts[3] != "tag" || lparts[4] == "" {
		return Release{}, false, fmt.Errorf("redirección de releases inesperada: %q", loc)
	}
	tag := lparts[4]
	version := strings.TrimPrefix(tag, "v")
	if _, _, err := parseSemver(version); err != nil {
		return Release{}, false, fmt.Errorf("la última release tiene un tag que no es semver: %w", err)
	}
	rel := Release{Tag: tag, Version: version, URL: lu.String(), Assets: make(map[string]string, len(knownAssetNames))}
	for _, name := range knownAssetNames {
		rel.Assets[name] = origin + "/" + owner + "/" + repo + "/releases/download/" + tag + "/" + name
	}
	available, err := IsNewer(version, buildinfo.Version)
	if err != nil {
		return rel, true, nil
	}
	return rel, available, nil
}

// --- estado periódico ------------------------------------------------

type checkState struct {
	LastCheck time.Time `json:"last_check"`
	Version   string    `json:"version,omitempty"`
}

// PeriodicDue dice si ya toca volver a comprobar actualizaciones:
// true si no hay estado previo, si el estado está dañado (no debe
// bloquear las actualizaciones para siempre; RecordCheck lo
// reescribe), si interval <= 0, o si pasó al menos interval desde
// la última comprobación registrada. Un last_check en el futuro
// (reloj desajustado) también cuenta como vencido.
func PeriodicDue(statePath string, interval time.Duration) (bool, error) {
	if strings.TrimSpace(statePath) == "" {
		return false, fmt.Errorf("PeriodicDue: falta la ruta del archivo de estado")
	}
	if interval <= 0 {
		return true, nil
	}
	data, err := os.ReadFile(statePath)
	if err != nil {
		if os.IsNotExist(err) {
			return true, nil
		}
		return false, fmt.Errorf("no se pudo leer el estado de actualizaciones %s: %w", statePath, err)
	}
	var st checkState
	if err := json.Unmarshal(data, &st); err != nil || st.LastCheck.IsZero() {
		return true, nil
	}
	elapsed := time.Since(st.LastCheck)
	if elapsed < 0 {
		return true, nil
	}
	return elapsed >= interval, nil
}

// RecordCheck guarda en statePath cuándo se comprobó y qué versión
// se vio, como JSON atómico con permisos 0600 (vía statefile: el
// lector concurrente ve el archivo viejo completo o el nuevo
// completo, nunca uno a medias).
func RecordCheck(statePath, version string) error {
	if strings.TrimSpace(statePath) == "" {
		return fmt.Errorf("RecordCheck: falta la ruta del archivo de estado")
	}
	st := checkState{
		LastCheck: time.Now().UTC(),
		Version:   strings.TrimPrefix(strings.TrimSpace(version), "v"),
	}
	data, err := statefile.MarshalWithSchemaVersion(stateSchema, st)
	if err != nil {
		return fmt.Errorf("no se pudo serializar el estado de actualizaciones: %w", err)
	}
	data = append(data, '\n')
	if err := statefile.WriteAtomic(statePath, data); err != nil {
		return fmt.Errorf("no se pudo guardar el estado de actualizaciones en %s: %w", statePath, err)
	}
	return nil
}

// --- asset de esta plataforma ----------------------------------------

// assetCandidates devuelve los nombres de asset de release para una
// plataforma, en orden de preferencia, según la matriz de
// .github/workflows/release.yml. En linux/arm no se sabe en runtime
// si el binario es armv6 o armv7, así que se intenta armv7 primero
// y armv6 como respaldo.
func assetCandidates(goos, goarch string) ([]string, error) {
	switch goos {
	case "linux":
		switch goarch {
		case "amd64", "arm64", "386", "riscv64", "ppc64le", "s390x":
			return []string{"chase-linux-" + goarch + ".tar.gz"}, nil
		case "arm":
			return []string{"chase-linux-armv7.tar.gz", "chase-linux-armv6.tar.gz"}, nil
		}
	case "darwin":
		if goarch == "amd64" || goarch == "arm64" {
			return []string{"chase-macos-" + goarch + ".tar.gz"}, nil
		}
	case "windows":
		if goarch == "amd64" {
			return []string{"chase-windows-amd64.zip"}, nil
		}
	case "android":
		if goarch == "arm64" {
			return []string{"chase-termux-android-arm64.tar.gz"}, nil
		}
	}
	return nil, fmt.Errorf("no hay asset de release para %s/%s; actualiza Chase a mano desde la página de releases", goos, goarch)
}

// platformCandidates: the Termux binary is linux/arm64 (a
// GOOS=android binary breaks argv under the Android linker), so
// the Termux environment, not GOOS, picks the Termux asset.
func platformCandidates() ([]string, error) {
	if os.Getenv("TERMUX_VERSION") != "" || strings.Contains(os.Getenv("PREFIX"), "com.termux") {
		return []string{"chase-termux-android-arm64.tar.gz"}, nil
	}
	return assetCandidates(runtime.GOOS, runtime.GOARCH)
}

// AssetName es el nombre del asset de release preferido para la
// plataforma en ejecución (p. ej. "chase-linux-amd64.tar.gz").
func AssetName() (string, error) {
	cands, err := platformCandidates()
	if err != nil {
		return "", err
	}
	return cands[0], nil
}

// binaryName es el nombre del ejecutable dentro del archivo de
// release (dist/chase/chase o chase.exe en Windows).
func binaryName() string {
	if runtime.GOOS == "windows" {
		return "chase.exe"
	}
	return "chase"
}

// --- Apply -----------------------------------------------------------

// esRutaSistemaAndroid dice si p es del sistema Android y jamás
// debe pisarse: el linker (/apex/com.android.runtime/bin/linker64),
// /system, /apex, /vendor, /product. En Termux el binario PIE se
// lanza a través del linker, así que os.Executable() devuelve
// linker64 y no Chase (fallo real de Lucas, 2026-12-21: el respaldo
// .chase-prev intentó crearse en /apex, solo lectura).
func esRutaSistemaAndroid(p string) bool {
	clean := filepath.ToSlash(filepath.Clean(p))
	base := path.Base(clean)
	if base == "linker64" || base == "linker32" || base == "linker" {
		return true
	}
	for _, pref := range []string{"/apex/", "/system/", "/vendor/", "/product/", "/odm/"} {
		if strings.HasPrefix(clean, pref) {
			return true
		}
	}
	return false
}

// destinoEscribibleTermux es dónde vive Chase en Termux según el
// instalador de la casa: $PREFIX/bin/chase. Sin PREFIX (APK u otro
// Android), ~/.chase/bin/chase. Nunca una ruta del sistema.
func destinoEscribibleTermux() string {
	if pref := strings.TrimSpace(os.Getenv("PREFIX")); pref != "" {
		return filepath.Join(pref, "bin", binaryName())
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, ".chase", "bin", binaryName())
	}
	return filepath.Join(os.TempDir(), binaryName())
}

// resolverDestino decide el ejecutable a reemplazar a partir del
// ejecutable resuelto y argv[0]. Separado para probarlo sin Android.
func resolverDestino(exe, argv0 string) string {
	if !esRutaSistemaAndroid(exe) {
		return exe
	}
	// El ejecutable real es el linker: recuperar Chase desde
	// argv[0] si trae una ruta escribible fuera del sistema.
	if argv0 != "" {
		cand := argv0
		if !filepath.IsAbs(cand) {
			if lp, err := exec.LookPath(cand); err == nil {
				cand = lp
			}
		}
		if filepath.IsAbs(cand) && !esRutaSistemaAndroid(cand) &&
			strings.HasPrefix(filepath.Base(cand), "chase") {
			if resolved, err := filepath.EvalSymlinks(cand); err == nil &&
				!esRutaSistemaAndroid(resolved) {
				return resolved
			}
			return cand
		}
	}
	return destinoEscribibleTermux()
}

// targetPath resuelve qué ejecutable se reemplaza: el override
// CHASE_UPDATE_TARGET (tests) o el ejecutable actual con los
// symlinks resueltos, para pisar el binario real y no el enlace de
// ~/.local/bin que crea el instalador. Si el ejecutable resuelto
// es el linker de Android, el destino es la ruta escribible de
// Termux ($PREFIX/bin/chase), jamás /apex.
func targetPath() (string, error) {
	if v := strings.TrimSpace(os.Getenv("CHASE_UPDATE_TARGET")); v != "" {
		return v, nil
	}
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("no se pudo saber la ruta del ejecutable actual: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	argv0 := ""
	if len(os.Args) > 0 {
		argv0 = os.Args[0]
	}
	return resolverDestino(exe, argv0), nil
}

// enTermux dice si corremos dentro de Termux (para mensajes que
// no inventen systemd ni sudo en Android).
func enTermux() bool {
	return os.Getenv("TERMUX_VERSION") != "" ||
		strings.Contains(os.Getenv("PREFIX"), "com.termux")
}

// parseChecksums lee un SHA256SUMS.txt ("<hex>  <nombre>" o
// "<hex> *<nombre>" por línea, el formato que genera release.yml
// con sha256sum dentro de dist/) y devuelve el hash esperado para
// assetName. Solo cuenta la línea exacta del asset: un nombre con
// ruta ("dist/<asset>"), con sufijo ("<asset>.sig") o parecido no
// vale, un hash que no sea de 64 dígitos hexadecimales es formato
// malo y dos líneas exactas con hashes distintos son ambiguas.
// En todos esos casos —y si la línea no está— devuelve error y
// Apply aborta sin descargar ni reemplazar nada.
func parseChecksums(data []byte, assetName string) (string, error) {
	found := ""
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			continue
		}
		hash := strings.ToLower(fields[0])
		name := strings.TrimPrefix(fields[1], "*")
		if name != assetName {
			continue
		}
		if len(hash) != 64 {
			return "", fmt.Errorf("SHA256SUMS.txt trae un hash inválido para %s: %q", assetName, fields[0])
		}
		if _, err := hex.DecodeString(hash); err != nil {
			return "", fmt.Errorf("SHA256SUMS.txt trae un hash no hexadecimal para %s: %q", assetName, fields[0])
		}
		if found != "" && found != hash {
			return "", fmt.Errorf("SHA256SUMS.txt trae dos checksums distintos para %s; no se instala nada sin verificar", assetName)
		}
		found = hash
	}
	if found == "" {
		return "", fmt.Errorf("SHA256SUMS.txt no trae el checksum de %s; no se instala nada sin verificar", assetName)
	}
	return found, nil
}

// wantedEntry dice si una entrada del archivo es el binario de
// Chase: "chase/chase[.exe]" (la estructura de la release) o el
// binario pelado en la raíz. Nunca se usa la ruta de la entrada
// para escribir en disco, así que no hay traversal posible.
func wantedEntry(name string) bool {
	clean := path.Clean(strings.ReplaceAll(name, "\\", "/"))
	return clean == "chase/"+binaryName() || clean == binaryName()
}

// copyCapped copia src a dst con tope y exige que haya algo.
func copyCapped(dst io.Writer, src io.Reader, what string) error {
	n, err := io.Copy(dst, io.LimitReader(src, MaxDownloadBytes+1))
	if err != nil {
		return fmt.Errorf("no se pudo extraer %s: %w", what, err)
	}
	if n > MaxDownloadBytes {
		return fmt.Errorf("%s supera el tope de %d bytes; extracción descartada", what, MaxDownloadBytes)
	}
	if n == 0 {
		return fmt.Errorf("%s viene vacío; no se instala", what)
	}
	return nil
}

// extractBinary saca el binario de Chase del asset descargado y lo
// escribe en dst: tar.gz y zip se descomprimen en memoria de flujo
// (sin shell, sin tocar rutas del archivo); cualquier otro asset se
// toma como binario pelado.
func extractBinary(archivePath, assetName string, dst io.Writer) error {
	lower := strings.ToLower(assetName)
	switch {
	case strings.HasSuffix(lower, ".tar.gz") || strings.HasSuffix(lower, ".tgz"):
		f, err := os.Open(archivePath)
		if err != nil {
			return fmt.Errorf("no se pudo abrir el asset descargado: %w", err)
		}
		defer f.Close()
		gz, err := gzip.NewReader(f)
		if err != nil {
			return fmt.Errorf("el asset %s no es un tar.gz válido: %w", assetName, err)
		}
		defer gz.Close()
		tr := tar.NewReader(gz)
		for i := 0; i < maxArchiveEntries; i++ {
			hdr, err := tr.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				return fmt.Errorf("el asset %s está dañado: %w", assetName, err)
			}
			if hdr.Typeflag != tar.TypeReg && hdr.Typeflag != tar.TypeRegA {
				continue
			}
			if !wantedEntry(hdr.Name) {
				continue
			}
			if hdr.Size > MaxDownloadBytes {
				return fmt.Errorf("el binario dentro de %s pesa %d bytes y supera el tope de %d", assetName, hdr.Size, MaxDownloadBytes)
			}
			return copyCapped(dst, tr, "el binario de "+assetName)
		}
		return fmt.Errorf("el asset %s no trae el binario chase/%s; no se instala nada", assetName, binaryName())
	case strings.HasSuffix(lower, ".zip"):
		zr, err := zip.OpenReader(archivePath)
		if err != nil {
			return fmt.Errorf("el asset %s no es un zip válido: %w", assetName, err)
		}
		defer zr.Close()
		if len(zr.File) > maxArchiveEntries {
			return fmt.Errorf("el asset %s trae demasiadas entradas (%d); no se instala nada", assetName, len(zr.File))
		}
		for _, entry := range zr.File {
			if entry.FileInfo().IsDir() || !wantedEntry(entry.Name) {
				continue
			}
			if entry.UncompressedSize64 > MaxDownloadBytes {
				return fmt.Errorf("el binario dentro de %s pesa %d bytes y supera el tope de %d", assetName, entry.UncompressedSize64, MaxDownloadBytes)
			}
			rc, err := entry.Open()
			if err != nil {
				return fmt.Errorf("no se pudo abrir el binario dentro de %s: %w", assetName, err)
			}
			defer rc.Close()
			return copyCapped(dst, rc, "el binario de "+assetName)
		}
		return fmt.Errorf("el asset %s no trae el binario chase/%s; no se instala nada", assetName, binaryName())
	default:
		f, err := os.Open(archivePath)
		if err != nil {
			return fmt.Errorf("no se pudo abrir el asset descargado: %w", err)
		}
		defer f.Close()
		return copyCapped(dst, f, "el binario de "+assetName)
	}
}

// backupPrev copia el ejecutable actual a target+".prev" de forma
// atómica (temporal en el mismo directorio + rename), con 0755.
func backupPrev(target string) error {
	src, err := os.Open(target)
	if err != nil {
		return fmt.Errorf("no se pudo leer el ejecutable actual para respaldarlo: %w", err)
	}
	defer src.Close()
	dir := filepath.Dir(target)
	tmp, err := os.CreateTemp(dir, ".chase-prev-*")
	if err != nil {
		return fmt.Errorf("no se pudo crear el respaldo temporal en %s: %w", dir, err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := copyCapped(tmp, src, "el respaldo del ejecutable actual"); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o755); err != nil {
		tmp.Close()
		return fmt.Errorf("no se pudieron poner permisos al respaldo: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("no se pudo sincronizar el respaldo: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("no se pudo cerrar el respaldo: %w", err)
	}
	// En Windows rename no pisa un destino existente: si ya había
	// un .prev hay que quitarlo (o apartarlo) antes, nunca tragar
	// el error en silencio (ese era el "Access is denied" de
	// Lucas el 2026-12-15 al renombrar chase.exe a chase.exe.prev).
	clearPrev(target)
	if err := retryRename(tmpName, target+".prev"); err != nil {
		return fmt.Errorf("no se pudo guardar el respaldo %s: %w", target+".prev", err)
	}
	return nil
}

// ErrStagedUpdate: Windows no dejó reemplazar el .exe en uso, pero
// la versión nueva quedó preparada junto al ejecutable y un
// ayudante desprendido la aplica en cuanto Chase se cierre. No es
// un fracaso: el llamador debe decir "sal y vuelve a abrir".
var ErrStagedUpdate = errors.New("actualización preparada para aplicar al salir")

// Ganchos para tests (simular el Access denied de Windows en Unix).
var (
	renameFile        = os.Rename
	removeFile        = os.Remove
	spawnStagedHelper = spawnHelperReal
	renameRetryDelay  = 250 * time.Millisecond
)

// retryRename reintenta un rename unas veces: en Windows el
// antivirus o el indexador retienen el .exe recién descargado unos
// instantes y el primer intento da Access denied transitorio.
// Antes de cada intento quita el atributo de solo lectura (en
// Windows Chmod 0666 lo limpia), otra causa clásica del denegado.
func retryRename(oldPath, newPath string) error {
	var err error
	for i := 0; i < 5; i++ {
		if runtime.GOOS == "windows" {
			_ = os.Chmod(oldPath, 0o666)
		}
		if err = renameFile(oldPath, newPath); err == nil {
			return nil
		}
		if i < 4 {
			time.Sleep(renameRetryDelay)
		}
	}
	return err
}

func retryRemove(p string) error {
	var err error
	for i := 0; i < 5; i++ {
		if runtime.GOOS == "windows" {
			_ = os.Chmod(p, 0o666)
		}
		if err = removeFile(p); err == nil || os.IsNotExist(err) {
			return nil
		}
		if i < 4 {
			time.Sleep(renameRetryDelay)
		}
	}
	return err
}

// uniqueSibling devuelve una ruta hermana que no existe, p. ej.
// chase.exe.prev-1234-5678. Renombrar a un destino que seguro no
// existe elimina de raíz el Access denied por destino ocupado.
func uniqueSibling(target, suffix string) string {
	for i := 0; ; i++ {
		cand := fmt.Sprintf("%s%s%d-%d-%d", target, suffix, os.Getpid(), time.Now().UnixNano(), i)
		if _, err := os.Stat(cand); os.IsNotExist(err) {
			return cand
		}
	}
}

// clearPrev quita el .prev anterior; si está bloqueado (otro Chase
// corriendo desde él, antivirus), lo aparta a un nombre único en
// vez de dejarlo estorbando el rename siguiente.
func clearPrev(target string) {
	prev := target + ".prev"
	if _, err := os.Stat(prev); err != nil {
		return
	}
	if err := retryRemove(prev); err != nil {
		_ = retryRename(prev, uniqueSibling(target, ".prev-viejo-"))
	}
	// Limpieza de apartados de actualizaciones anteriores.
	if stale, _ := filepath.Glob(target + ".prev-*"); stale != nil {
		for _, s := range stale {
			_ = retryRemove(s)
		}
	}
}

// replaceExecutable pone el binario nuevo (tmpName, mismo directorio)
// en target dejando el anterior en target+".prev". En Unix el
// rename pisa el ejecutable en uso sin problema y es atómico; en
// Windows no se puede renombrar encima de un .exe existente ni
// siempre se deja mover el que está en uso, así que va por
// replaceExecutableWindows.
func replaceExecutable(tmpName, target string) error {
	_, statErr := os.Stat(target)
	exists := statErr == nil
	if runtime.GOOS == "windows" {
		return replaceExecutableWindows(tmpName, target, exists)
	}
	if exists {
		if err := backupPrev(target); err != nil {
			return err
		}
	}
	if err := os.Rename(tmpName, target); err != nil {
		// Temporal en otro filesystem (descarga en /tmp porque la
		// carpeta de instalación era de solo lectura, o PrivateTmp):
		// copiar a un temporal del directorio destino y renombrar.
		dir := filepath.Dir(target)
		tmp, cerr := os.CreateTemp(dir, ".chase-nuevo-*")
		if cerr != nil {
			return fmt.Errorf("no se pudo reemplazar el ejecutable %s (¿permisos de escritura en %s?): %w", target, dir, cerr)
		}
		tmp2 := tmp.Name()
		defer os.Remove(tmp2)
		src, oerr := os.Open(tmpName)
		if oerr != nil {
			tmp.Close()
			return oerr
		}
		cerr = copyCapped(tmp, src, "el binario nuevo")
		src.Close()
		if cerr == nil {
			cerr = tmp.Chmod(0o755)
		}
		if cerr == nil {
			cerr = tmp.Sync()
		}
		if cerr2 := tmp.Close(); cerr == nil {
			cerr = cerr2
		}
		if cerr != nil {
			return cerr
		}
		if err := os.Rename(tmp2, target); err != nil {
			return fmt.Errorf("no se pudo reemplazar el ejecutable %s (¿permisos de escritura en %s?): %w", target, dir, err)
		}
	}
	return nil
}

// replaceExecutableWindows: el actual se aparta a un nombre único
// (nunca a .prev fijo, que puede existir y dar Access denied), el
// nuevo entra en su sitio y el apartado pasa a ser el .prev. Si
// Windows no deja mover el .exe en uso ni con reintentos, la
// versión nueva queda preparada como chase.exe.new y un ayudante
// desprendido (el propio binario nuevo, sin shell) espera a que
// este proceso salga y hace el reemplazo entonces.
func replaceExecutableWindows(tmpName, target string, exists bool) error {
	if !exists {
		if err := retryRename(tmpName, target); err != nil {
			return fmt.Errorf("no se pudo poner el binario nuevo en %s: %w", target, err)
		}
		return nil
	}
	clearPrev(target)
	aside := uniqueSibling(target, ".prev-")
	if err := retryRename(target, aside); err != nil {
		staged, serr := stageForHelper(tmpName, target)
		if serr != nil {
			return fmt.Errorf("no se pudo mover el ejecutable actual (%v) ni preparar la actualización para aplicar al salir: %w", err, serr)
		}
		if herr := spawnStagedHelper(staged, target, os.Getpid()); herr != nil {
			return fmt.Errorf("no se pudo mover el ejecutable actual (%v) ni lanzar el ayudante de actualización: %w; sal de Chase y repite el instalador", err, herr)
		}
		return fmt.Errorf("%w: Windows no dejó reemplazar %s en uso; la versión nueva quedó en %s y se aplica sola cuando salgas de Chase, luego vuelve a abrirlo", ErrStagedUpdate, filepath.Base(target), staged)
	}
	if err := retryRename(tmpName, target); err != nil {
		_ = retryRename(aside, target) // restaurar el anterior
		return fmt.Errorf("no se pudo poner el binario nuevo en %s: %w", target, err)
	}
	// El apartado pasa a ser el respaldo .prev; si ese último
	// rename falla, el respaldo queda con nombre único y la
	// actualización ya entró: no se declara fracaso por eso.
	if err := retryRename(aside, target+".prev"); err == nil {
		_ = os.Chmod(target+".prev", 0o755)
	}
	return nil
}

// stageForHelper copia el binario nuevo a target+".new" (o a un
// nombre único si el .new anterior está bloqueado) para que el
// ayudante lo aplique al salir este proceso.
func stageForHelper(tmpName, target string) (string, error) {
	staged := target + ".new"
	if _, err := os.Stat(staged); err == nil {
		if err := retryRemove(staged); err != nil {
			staged = uniqueSibling(target, ".new-")
		}
	}
	src, err := os.Open(tmpName)
	if err != nil {
		return "", err
	}
	defer src.Close()
	dst, err := os.OpenFile(staged, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o755)
	if err != nil {
		return "", err
	}
	if err := copyCapped(dst, src, "la actualización preparada"); err != nil {
		dst.Close()
		_ = os.Remove(staged)
		return "", err
	}
	if err := dst.Sync(); err != nil {
		dst.Close()
		return "", err
	}
	if err := dst.Close(); err != nil {
		return "", err
	}
	_ = os.Chmod(staged, 0o755)
	return staged, nil
}

// spawnHelperReal lanza el binario nuevo ya preparado como ayudante
// desprendido: espera a que este proceso (parentPID) salga y
// reemplaza target. Sin shell, argumentos fijos y validados en
// ApplyStagedUpdate.
func spawnHelperReal(staged, target string, parentPID int) error {
	// Desprendido a propósito: espera a que este proceso salga
	// para reemplazar el binario; su contexto nunca se cancela.
	cmd := exec.CommandContext(context.Background(), staged, "-apply-staged-update", target, strconv.Itoa(parentPID))
	cmd.Dir = filepath.Dir(target)
	cmd.SysProcAttr = detachAttr()
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// ApplyStagedUpdate es el modo ayudante: corre desde el binario
// nuevo preparado (staged), espera a que el Chase anterior
// (parentPID) salga y entonces reemplaza target dejando el
// anterior en .prev. Reintenta mientras otro Chase siga abierto
// con el .exe en uso, hasta 10 minutos.
func ApplyStagedUpdate(staged, target string, parentPID int) error {
	if parentPID <= 0 || filepath.Dir(staged) != filepath.Dir(target) ||
		!strings.HasPrefix(filepath.Base(staged), filepath.Base(target)+".new") {
		return fmt.Errorf("ayudante de actualización: rutas no válidas (%s -> %s)", staged, target)
	}
	deadline := time.Now().Add(10 * time.Minute)
	for processAlive(parentPID) {
		if time.Now().After(deadline) {
			return fmt.Errorf("ayudante de actualización: el Chase anterior (pid %d) no salió en 10 minutos", parentPID)
		}
		time.Sleep(300 * time.Millisecond)
	}
	// Copia propia a temporal: el reemplazo final es rename y el
	// staged (imagen en uso del ayudante) no se renombra a sí mismo.
	dir := filepath.Dir(target)
	tmp, err := os.CreateTemp(dir, ".chase-nuevo-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	src, err := os.Open(staged)
	if err != nil {
		tmp.Close()
		return err
	}
	err = copyCapped(tmp, src, "la actualización preparada")
	src.Close()
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	_ = os.Chmod(tmpName, 0o755)
	for {
		if _, err := os.Stat(target); err == nil {
			_ = backupPrev(target)
			if err := retryRemove(target); err != nil {
				if time.Now().After(deadline) {
					return fmt.Errorf("ayudante de actualización: %s sigue en uso por otro Chase: %w", target, err)
				}
				time.Sleep(2 * time.Second)
				continue
			}
		}
		if err := retryRename(tmpName, target); err != nil {
			if time.Now().After(deadline) {
				return fmt.Errorf("ayudante de actualización: no se pudo poner la versión nueva en %s: %w", target, err)
			}
			time.Sleep(2 * time.Second)
			continue
		}
		break
	}
	_ = os.Chmod(target, 0o755)
	_ = retryRemove(staged) // en Windows puede fallar: es la imagen del ayudante; queda para la próxima limpieza
	return nil
}

// isReadOnlyErr reconoce el fallo de instalación protegida:
// ProtectSystem=strict en systemd (el /opt/chase del servidor,
// 2026-12-15), carpeta sin permiso de escritura o .exe bloqueado.
func isReadOnlyErr(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, os.ErrPermission) {
		return true
	}
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "read-only file system") ||
		strings.Contains(s, "permission denied") ||
		strings.Contains(s, "access is denied") ||
		strings.Contains(s, "operation not permitted")
}

// createTempFallback crea el temporal en dir y, si dir es de solo
// lectura, en el temporal del sistema (PrivateTmp en systemd sí es
// escribible). La descarga y la verificación nunca deben morir por
// la carpeta de instalación: solo el reemplazo final la necesita.
func createTempFallback(dir, pattern string) (*os.File, error) {
	f, err := os.CreateTemp(dir, pattern)
	if err == nil {
		return f, nil
	}
	if tmp := os.TempDir(); tmp != "" && tmp != dir {
		if f2, err2 := os.CreateTemp(tmp, pattern); err2 == nil {
			return f2, nil
		}
	}
	return nil, err
}

// stagingDir es donde queda el binario ya verificado cuando la
// carpeta de instalación no se puede escribir, para aplicarlo con
// sudo o tras dar ReadWritePaths sin volver a descargar.
func stagingDir() string {
	if d := strings.TrimSpace(os.Getenv("CHASE_UPDATE_STAGING_DIR")); d != "" {
		return d
	}
	if st, err := os.Stat("/var/lib/chase"); err == nil && st.IsDir() {
		return "/var/lib/chase/update"
	}
	if d, err := os.UserCacheDir(); err == nil && d != "" {
		return filepath.Join(d, "chase", "update")
	}
	return filepath.Join(os.TempDir(), "chase-update")
}

func stageVerifiedBinary(binName, version string) (string, error) {
	dir := stagingDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		dir = filepath.Join(os.TempDir(), "chase-update")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", err
		}
	}
	name := binaryName()
	if version != "" {
		name += "-" + version
	}
	dst := filepath.Join(dir, name)
	src, err := os.Open(binName)
	if err != nil {
		return "", err
	}
	defer src.Close()
	tmp, err := os.CreateTemp(dir, ".chase-staged-*")
	if err != nil {
		return "", err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := copyCapped(tmp, src, "la actualización preparada"); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Chmod(0o755); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	_ = os.Remove(dst)
	if err := os.Rename(tmpName, dst); err != nil {
		return "", err
	}
	return dst, nil
}

// Apply descarga el asset de esta plataforma de rel, verifica su
// SHA-256 contra el asset SHA256SUMS.txt de la misma release,
// extrae el binario y reemplaza atómicamente el ejecutable actual
// (o CHASE_UPDATE_TARGET si está definida), dejando el anterior en
// "<ejecutable>.prev" y el nuevo con permisos 0755. Si algo falla
// antes del reemplazo —descarga, checksum, extracción— el
// ejecutable actual queda intacto.
func Apply(ctx context.Context, rel Release) error {
	cands, err := platformCandidates()
	if err != nil {
		return err
	}
	var assetName, assetURL string
	for _, name := range cands {
		if u, ok := rel.Assets[name]; ok && u != "" {
			assetName, assetURL = name, u
			break
		}
	}
	if assetName == "" {
		return fmt.Errorf("la release %s no trae el asset para esta plataforma (%s); no se actualiza", rel.Tag, strings.Join(cands, " ni "))
	}
	sumsURL, ok := rel.Assets["SHA256SUMS.txt"]
	if !ok || sumsURL == "" {
		return fmt.Errorf("la release %s no trae SHA256SUMS.txt; sin checksum no se instala nada", rel.Tag)
	}
	if err := validateURL(assetURL); err != nil {
		return err
	}
	if err := validateURL(sumsURL); err != nil {
		return err
	}
	target, err := targetPath()
	if err != nil {
		return err
	}
	dir := filepath.Dir(target)
	if err := os.MkdirAll(dir, 0o755); err != nil && !isReadOnlyErr(err) {
		return fmt.Errorf("no se pudo preparar el directorio del ejecutable %s: %w", dir, err)
	}
	// Si dir es de solo lectura (ProtectSystem=strict) se sigue:
	// descarga y verificación van a temporal escribible y solo el
	// reemplazo final decidirá, con mensaje claro y binario
	// verificado preparado si no se puede escribir.

	c := client(applyTimeout)

	// 1. Checksums primero: sin hash esperado no se baja el asset.
	var sumsBuf strings.Builder
	if _, err := get(ctx, c, sumsURL, "la lista de checksums SHA256SUMS.txt", maxChecksumsBytes, &sumsBuf); err != nil {
		return err
	}
	if releasePubKeyHex != "" {
		sigURL, ok := rel.Assets["SHA256SUMS.txt.sig"]
		if !ok || sigURL == "" {
			return fmt.Errorf("la release %s no trae SHA256SUMS.txt.sig; sin firma Ed25519 no se instala nada", rel.Tag)
		}
		if err := validateURL(sigURL); err != nil {
			return err
		}
		var sigBuf strings.Builder
		if _, err := get(ctx, c, sigURL, "la firma SHA256SUMS.txt.sig", 4096, &sigBuf); err != nil {
			return err
		}
		if err := verificarFirmaSums(releasePubKeyHex, []byte(sumsBuf.String()), []byte(sigBuf.String())); err != nil {
			return err
		}
	}
	expected, err := parseChecksums([]byte(sumsBuf.String()), assetName)
	if err != nil {
		return err
	}

	// 2. Asset a un temporal (directorio destino o, si es de solo
	//    lectura, temporal del sistema), hasheando mientras baja.
	archive, err := createTempFallback(dir, ".chase-update-*")
	if err != nil {
		return fmt.Errorf("no se pudo crear el temporal de descarga en %s ni en %s: %w", dir, os.TempDir(), err)
	}
	archiveName := archive.Name()
	defer os.Remove(archiveName)
	got, err := get(ctx, c, assetURL, "el asset "+assetName, MaxDownloadBytes, archive)
	if cerr := archive.Close(); err == nil && cerr != nil {
		err = fmt.Errorf("no se pudo cerrar el asset descargado: %w", cerr)
	}
	if err != nil {
		return err
	}
	if got != expected {
		return fmt.Errorf("el SHA-256 de %s no coincide con SHA256SUMS.txt (esperado %s, descargado %s); no se reemplaza nada", assetName, expected, got)
	}

	// 3. Extraer el binario a otro temporal (mismo directorio si se
	//    puede; si no, temporal del sistema y replaceExecutable
	//    copia entre filesystems), 0755.
	bin, err := createTempFallback(dir, ".chase-nuevo-*")
	if err != nil {
		return fmt.Errorf("no se pudo crear el temporal del binario nuevo en %s ni en %s: %w", dir, os.TempDir(), err)
	}
	binName := bin.Name()
	defer os.Remove(binName) // no-op tras el rename
	if err := extractBinary(archiveName, assetName, bin); err != nil {
		bin.Close()
		return err
	}
	if err := bin.Chmod(0o755); err != nil {
		bin.Close()
		return fmt.Errorf("no se pudieron poner permisos 0755 al binario nuevo: %w", err)
	}
	if err := bin.Sync(); err != nil {
		bin.Close()
		return fmt.Errorf("no se pudo sincronizar el binario nuevo: %w", err)
	}
	if err := bin.Close(); err != nil {
		return fmt.Errorf("no se pudo cerrar el binario nuevo: %w", err)
	}

	// 4. Respaldo .prev + reemplazo atómico.
	if err := replaceExecutable(binName, target); err != nil {
		if errors.Is(err, ErrStagedUpdate) {
			return err
		}
		if isReadOnlyErr(err) {
			if staged, serr := stageVerifiedBinary(binName, rel.Version); serr == nil {
				if enTermux() || esRutaSistemaAndroid(target) {
					// En Android no hay systemd ni sudo: el destino
					// escribible es $PREFIX/bin/chase y se aplica
					// copiando ahí, sin tocar /apex ni linker64.
					dest := destinoEscribibleTermux()
					return fmt.Errorf("la carpeta de instalación %s está en solo lectura o sin permiso de escritura, así que no pude reemplazar %s desde aquí (nada quedó a medias). La versión %s ya quedó descargada y verificada por SHA-256 en %s. Para aplicarla en Termux: cp %s %s && chmod +x %s, y vuelve a abrir Chase. Error original: %w", dir, target, rel.Tag, staged, staged, dest, dest, err)
				}
				return fmt.Errorf("la carpeta de instalación %s está en solo lectura o sin permiso de escritura, así que no pude reemplazar %s desde aquí (nada quedó a medias). La versión %s ya quedó descargada y verificada por SHA-256 en %s. Para aplicarla: en el servidor agrega ReadWritePaths=%s a la unidad systemd de Chase, reinicia el servicio y repite /update, o mueve ese binario sobre %s con sudo y reinicia; en un PC repite el instalador. Error original: %w", dir, target, rel.Tag, staged, dir, target, err)
			}
		}
		return err
	}
	_ = os.Chmod(target, 0o755)
	if d, err := os.Open(dir); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	return nil
}

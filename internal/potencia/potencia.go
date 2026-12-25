// Package potencia descarga el celular sin ahogarlo: decide qué
// tareas corren en el teléfono, cuáles van al servidor propio del
// dueño y cuáles esperan en cola; habla con ese servidor por una
// API compatible con OpenAI; y propone un desahogo de almacenamiento
// que nunca borra nada sin la confirmación exacta del dueño, y aun
// así solo mueve a una papelera.
//
// Solo biblioteca estándar. Todo texto que ve el usuario va en
// español; los ajustes protegidos del sistema los toca el dueño.
package potencia

import (
	"bytes"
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
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// ---------------------------------------------------------------------
// 1) Decisión de descarga: local, servidor o cola.
// ---------------------------------------------------------------------

// Tarea es el trabajo que se quiere hacer. Tipo es una palabra corta
// («transcribir», «resumir», «chat»…); Bytes y Texto miden su peso.
type Tarea struct {
	Tipo  string
	Bytes int64
	Texto string
}

// Entorno es el estado del equipo en el momento de decidir. Un
// BateriaPct negativo, o RAMLibreGB y AlmacenLibreGB en cero,
// significan «no se pudo leer».
type Entorno struct {
	EnLinea             bool
	ServidorConfigurado bool
	BateriaPct          int
	Cargando            bool
	RAMLibreGB          float64
	AlmacenLibreGB      float64
}

// Decision dice dónde corre la tarea: Ruta es «local», «servidor» o
// «cola», y Motivo lo explica en español llano.
type Decision struct {
	Ruta   string
	Motivo string
	Pesada bool
}

// tiposPesados son las tareas que no deben ahogar el teléfono.
var tiposPesados = map[string]bool{
	"transcribir":    true,
	"ocr":            true,
	"video":          true,
	"comprimir":      true,
	"pdf":            true,
	"resumir":        true,
	"excel-precios":  true,
	"modelo-grande":  true,
	"buscar-precios": true,
}

const (
	bytesPesada = 8 << 20 // 8 MiB
	textoPesado = 20000   // caracteres (bytes de Texto)
)

// normalizarTipo deja el tipo en minúsculas con guiones, para que
// «Excel precios» y «excel_precios» cuenten como «excel-precios».
func normalizarTipo(tipo string) string {
	tipo = strings.ToLower(strings.TrimSpace(tipo))
	tipo = strings.NewReplacer(" ", "-", "_", "-").Replace(tipo)
	return tipo
}

// Decidir elige la ruta de una tarea. Una tarea pesada va al servidor
// propio si hay señal y servidor configurado; si no, espera en cola
// en vez de ahogar el teléfono. Una ligera corre local, salvo que la
// batería esté por debajo del 20 % sin cargar y el servidor pueda
// asumirla para ahorrar batería.
func Decidir(t Tarea, e Entorno) Decision {
	var razones []string
	pesada := false
	if tiposPesados[normalizarTipo(t.Tipo)] {
		pesada = true
		razones = append(razones, fmt.Sprintf("«%s» es una tarea pesada para el celular", strings.TrimSpace(t.Tipo)))
	}
	if t.Bytes >= bytesPesada {
		pesada = true
		razones = append(razones, fmt.Sprintf("pesa %s", formatoBytes(t.Bytes)))
	}
	if len(t.Texto) >= textoPesado {
		pesada = true
		razones = append(razones, fmt.Sprintf("el texto es largo (%d caracteres)", len(t.Texto)))
	}
	bateriaBaja := e.BateriaPct >= 0 && e.BateriaPct < 20 && !e.Cargando
	if bateriaBaja {
		razones = append(razones, fmt.Sprintf("la batería está al %d %% y no está cargando", e.BateriaPct))
	}

	puedeServidor := e.EnLinea && e.ServidorConfigurado
	switch {
	case pesada && puedeServidor:
		return Decision{
			Ruta:   "servidor",
			Pesada: true,
			Motivo: "Va al servidor propio porque " + strings.Join(razones, " y ") + "; así el celular no se ahoga.",
		}
	case pesada:
		falta := "no hay servidor propio configurado"
		if !e.EnLinea {
			falta = "no hay señal"
		}
		return Decision{
			Ruta:   "cola",
			Pesada: true,
			Motivo: "Queda en cola porque " + strings.Join(razones, " y ") + " y " + falta + "; se hará cuando vuelva la señal o el servidor, sin ahogar el teléfono.",
		}
	case bateriaBaja && puedeServidor:
		return Decision{
			Ruta:   "servidor",
			Pesada: false,
			Motivo: "Es una tarea ligera, pero va al servidor propio porque " + strings.Join(razones, " y ") + "; así se ahorra batería.",
		}
	default:
		motivo := "Es una tarea ligera y corre en el celular, sin gastar señal."
		if bateriaBaja {
			motivo = "Es una tarea ligera y corre en el celular aunque " + strings.Join(razones, " y ") + "; no vale la pena bloquearla en cola."
		}
		return Decision{Ruta: "local", Pesada: false, Motivo: motivo}
	}
}

// ---------------------------------------------------------------------
// 2) Cliente del servidor propio (compatible con OpenAI).
// ---------------------------------------------------------------------

// Config es la conexión al servidor propio del dueño. Timeout en cero
// usa 120 segundos; HTTP en nil usa http.DefaultClient.
type Config struct {
	BaseURL string
	Token   string
	Modelo  string
	HTTP    *http.Client
	Timeout time.Duration
}

// ConfigDesdeEnv lee la configuración del entorno. La URL sale de
// CHASE_SERVIDOR_URL o CHASE_PUBLIC_API_URL; el token, de
// CHASE_SERVIDOR_TOKEN o CHASE_AGENT_API_TOKEN; el modelo, de
// CHASE_SERVIDOR_MODELO o «chase» por defecto. La URL se normaliza
// para terminar en /v1. Si getenv es nil se usa os.Getenv.
func ConfigDesdeEnv(getenv func(string) string) Config {
	if getenv == nil {
		getenv = os.Getenv
	}
	primero := func(nombres ...string) string {
		for _, nombre := range nombres {
			if v := strings.TrimSpace(getenv(nombre)); v != "" {
				return v
			}
		}
		return ""
	}
	modelo := primero("CHASE_SERVIDOR_MODELO")
	if modelo == "" {
		modelo = "chase"
	}
	return Config{
		BaseURL: normalizarBaseURL(primero("CHASE_SERVIDOR_URL", "CHASE_PUBLIC_API_URL")),
		Token:   primero("CHASE_SERVIDOR_TOKEN", "CHASE_AGENT_API_TOKEN"),
		Modelo:  modelo,
	}
}

// normalizarBaseURL recorta espacios y barras finales, quita un
// sufijo /chat/completions si lo traía y asegura el sufijo /v1.
func normalizarBaseURL(raw string) string {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimRight(raw, "/")
	raw = strings.TrimSuffix(raw, "/chat/completions")
	raw = strings.TrimRight(raw, "/")
	if raw == "" {
		return ""
	}
	if !strings.HasSuffix(raw, "/v1") {
		raw += "/v1"
	}
	return raw
}

// esLoopback dice si el anfitrión es esta misma máquina, el único
// caso en que se acepta http sin cifrar.
func esLoopback(host string) bool {
	host = strings.ToLower(strings.TrimSpace(host))
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// Configurado dice si hay URL y token utilizables. La URL debe ser
// https, salvo loopback (el servidor en la misma máquina).
func (c Config) Configurado() bool {
	if strings.TrimSpace(c.Token) == "" {
		return false
	}
	u, err := url.Parse(strings.TrimSpace(c.BaseURL))
	if err != nil || u.Host == "" {
		return false
	}
	switch strings.ToLower(u.Scheme) {
	case "https":
		return true
	case "http":
		return esLoopback(u.Hostname())
	default:
		return false
	}
}

// errorSinConfigurar explica cómo activar el servidor propio, sin
// mostrar ningún valor secreto.
func (c Config) errorSinConfigurar() error {
	detalle := "falta la URL o el token del servidor propio"
	if strings.TrimSpace(c.BaseURL) != "" && strings.TrimSpace(c.Token) != "" {
		detalle = "la URL del servidor propio debe ser https (http solo se acepta en loopback, la misma máquina)"
	}
	return fmt.Errorf("servidor propio no configurado: %s. "+
		"En el servidor pide «/api» para obtener la URL pública y el token; "+
		"en el celular guarda esa URL en CHASE_SERVIDOR_URL y ese token en CHASE_SERVIDOR_TOKEN "+
		"(el modelo es opcional en CHASE_SERVIDOR_MODELO y por defecto es «chase»). "+
		"No compartas el token con nadie", detalle)
}

// sinToken quita el token de cualquier texto antes de mostrarlo, por
// si el servidor lo devuelve en un mensaje de error.
func (c Config) sinToken(s string) string {
	if c.Token != "" {
		s = strings.ReplaceAll(s, c.Token, "«token oculto»")
	}
	return s
}

type mensajeChat struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type peticionChat struct {
	Model    string        `json:"model"`
	Messages []mensajeChat `json:"messages"`
}

type respuestaChat struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

const (
	timeoutDefecto    = 120 * time.Second
	limiteRespuesta   = 2 << 20 // 2 MiB
	limiteErrorCuerpo = 500
)

// Ejecutar manda la instrucción al servidor propio con POST
// {base}/chat/completions, en formato compatible con OpenAI, y
// devuelve el texto de la primera respuesta. Si instruccion viene
// vacía se usa el texto de la tarea. La clave de idempotencia es el
// sha256 de tipo+instruccion, para que un reintento no duplique el
// trabajo. Ningún error filtra el token.
func (c Config) Ejecutar(ctx context.Context, tarea Tarea, instruccion string) (string, error) {
	if !c.Configurado() {
		return "", c.errorSinConfigurar()
	}
	instruccion = strings.TrimSpace(instruccion)
	if instruccion == "" {
		instruccion = strings.TrimSpace(tarea.Texto)
	}
	if instruccion == "" {
		return "", errors.New("no hay instrucción que mandar al servidor: la instrucción y el texto de la tarea vienen vacíos")
	}
	modelo := strings.TrimSpace(c.Modelo)
	if modelo == "" {
		modelo = "chase"
	}

	cuerpo, err := json.Marshal(peticionChat{
		Model: modelo,
		Messages: []mensajeChat{
			{Role: "system", Content: "Eres el servidor propio de Chase. Haz la tarea pesada que el celular te descarga y responde en español, directo y completo."},
			{Role: "user", Content: instruccion},
		},
	})
	if err != nil {
		return "", fmt.Errorf("no pude preparar la petición al servidor: %w", err)
	}

	timeout := c.Timeout
	if timeout <= 0 {
		timeout = timeoutDefecto
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	destino := normalizarBaseURL(c.BaseURL) + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, destino, bytes.NewReader(cuerpo))
	if err != nil {
		return "", fmt.Errorf("no pude preparar la petición al servidor: %s", c.sinToken(err.Error()))
	}
	suma := sha256.Sum256([]byte(tarea.Tipo + instruccion))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Idempotency-Key", hex.EncodeToString(suma[:]))

	cliente := c.HTTP
	if cliente == nil {
		cliente = &http.Client{Timeout: 120 * time.Second}
	}
	resp, err := cliente.Do(req)
	if err != nil {
		return "", fmt.Errorf("no pude hablar con el servidor propio: %s", c.sinToken(err.Error()))
	}
	defer resp.Body.Close()

	datos, err := io.ReadAll(io.LimitReader(resp.Body, limiteRespuesta+1))
	if err != nil {
		return "", fmt.Errorf("se cortó la respuesta del servidor propio: %s", c.sinToken(err.Error()))
	}
	if len(datos) > limiteRespuesta {
		return "", fmt.Errorf("la respuesta del servidor propio pasa de %s y no la proceso entera", formatoBytes(limiteRespuesta))
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		extracto := strings.TrimSpace(string(datos))
		if len(extracto) > limiteErrorCuerpo {
			extracto = extracto[:limiteErrorCuerpo] + "…"
		}
		if extracto == "" {
			return "", fmt.Errorf("el servidor propio respondió %s sin detalle", resp.Status)
		}
		return "", fmt.Errorf("el servidor propio respondió %s: %s", resp.Status, c.sinToken(extracto))
	}

	var respuesta respuestaChat
	if err := json.Unmarshal(datos, &respuesta); err != nil {
		return "", fmt.Errorf("el servidor propio respondió algo que no entiendo: %s", c.sinToken(err.Error()))
	}
	if len(respuesta.Choices) == 0 || strings.TrimSpace(respuesta.Choices[0].Message.Content) == "" {
		return "", errors.New("el servidor propio respondió sin texto; no invento el resultado")
	}
	return respuesta.Choices[0].Message.Content, nil
}

// ---------------------------------------------------------------------
// 3) Desahogo de almacenamiento: escanear, planear, mover a papelera.
// ---------------------------------------------------------------------

// Candidato es un archivo que podría salir del celular para desahogar
// el almacenamiento. Escanear solo lo señala; nada se mueve sin la
// frase exacta de confirmación y aun así va a una papelera.
type Candidato struct {
	ID         string
	Ruta       string
	Bytes      int64
	Modificado time.Time
	Categoria  string
	Motivo     string
	Hash       string // sha256 completo, solo en duplicados
}

// Opciones ajusta los umbrales del escaneo. Un campo en cero usa el
// valor de la casa; las pruebas los bajan para usar archivos chicos.
type Opciones struct {
	MinVideo     int64 // defecto 100 MiB
	MinDescarga  int64 // defecto 50 MiB
	MinDuplicado int64 // defecto 10 MiB
	MinAPK       int64 // defecto 20 MiB
	MaxEntradas  int   // defecto 20000 entradas visitadas
	Plazo        time.Duration
}

func (o Opciones) conDefectos() Opciones {
	if o.MinVideo <= 0 {
		o.MinVideo = 100 << 20
	}
	if o.MinDescarga <= 0 {
		o.MinDescarga = 50 << 20
	}
	if o.MinDuplicado <= 0 {
		o.MinDuplicado = 10 << 20
	}
	if o.MinAPK <= 0 {
		o.MinAPK = 20 << 20
	}
	if o.MaxEntradas <= 0 {
		o.MaxEntradas = 20000
	}
	if o.Plazo <= 0 {
		o.Plazo = 60 * time.Second
	}
	return o
}

const (
	maxCandidatos     = 50
	maxBytesHasheados = 2 << 30 // techo total de lectura para duplicados
)

// archivoVisto es lo mínimo que el escaneo recuerda de cada archivo.
// partes son los componentes desde la raíz escaneada (incluido su
// nombre), en minúsculas: clasificar mira solo esos, para que un
// ancestro como /tmp no convierta todo en «temporal».
type archivoVisto struct {
	ruta       string
	bytes      int64
	modificado time.Time
	partes     []string
}

// idEstable deriva el ID de ruta, tamaño y modificación: si el
// archivo cambia, el ID ya no lo representa y el movimiento se aborta.
func idEstable(ruta string, bytes int64, modificado time.Time) string {
	suma := sha256.Sum256([]byte(fmt.Sprintf("%s|%d|%d", ruta, bytes, modificado.UnixNano())))
	return hex.EncodeToString(suma[:])[:12]
}

func nuevoCandidato(a archivoVisto, categoria, motivo, hash string) Candidato {
	return Candidato{
		ID:         idEstable(a.ruta, a.bytes, a.modificado),
		Ruta:       a.ruta,
		Bytes:      a.bytes,
		Modificado: a.modificado,
		Categoria:  categoria,
		Motivo:     motivo,
		Hash:       hash,
	}
}

var extensionesVideo = map[string]bool{
	".mp4": true, ".mkv": true, ".mov": true, ".avi": true,
	".webm": true, ".m4v": true, ".3gp": true, ".mpg": true,
	".mpeg": true, ".wmv": true,
}

var extensionesTemporal = map[string]bool{
	".tmp": true, ".temp": true, ".cache": true, ".part": true,
	".crdownload": true, ".download": true,
}

// componentes parte una ruta en sus piezas, en minúsculas.
func componentes(ruta string) []string {
	partes := strings.Split(filepath.ToSlash(ruta), "/")
	for i := range partes {
		partes[i] = strings.ToLower(partes[i])
	}
	return partes
}

func tieneComponente(partes []string, nombres ...string) bool {
	for _, parte := range partes {
		for _, nombre := range nombres {
			if parte == nombre {
				return true
			}
		}
	}
	return false
}

// esRutaSistemaAndroid dice si la ruta cae en Android/data o
// Android/obb, territorio de las aplicaciones que no se toca.
func esRutaSistemaAndroid(ruta string) bool {
	partes := componentes(ruta)
	for i := 0; i+1 < len(partes); i++ {
		if partes[i] == "android" && (partes[i+1] == "data" || partes[i+1] == "obb") {
			return true
		}
	}
	return false
}

// clasificar decide la categoría de un archivo por nombre, carpeta y
// tamaño, sin leer su contenido. Devuelve categoría y motivo, o
// vacío si no es candidato por esta vía.
func clasificar(a archivoVisto, opts Opciones) (string, string) {
	ext := strings.ToLower(filepath.Ext(a.ruta))
	switch {
	case (ext == ".apk" || ext == ".apks" || ext == ".xapk") && a.bytes >= opts.MinAPK:
		return "instalador-apk", fmt.Sprintf("instalador de %s; ya instalado, el instalador no hace falta en el celular", formatoBytes(a.bytes))
	case extensionesVideo[ext] && a.bytes >= opts.MinVideo:
		return "video-grande", fmt.Sprintf("video de %s; es de lo que más almacenamiento ocupa", formatoBytes(a.bytes))
	case tieneComponente(a.partes, "download", "downloads", "descarga", "descargas") && a.bytes >= opts.MinDescarga:
		return "descarga-grande", fmt.Sprintf("descarga de %s guardada en la carpeta de descargas", formatoBytes(a.bytes))
	case a.bytes > 0 && (extensionesTemporal[ext] ||
		tieneComponente(a.partes, ".cache", "cache", "tmp", "temp", "temporales")):
		return "temporal-cache", fmt.Sprintf("archivo temporal o de caché de %s; se regenera solo", formatoBytes(a.bytes))
	default:
		return "", ""
	}
}

// hashArchivo calcula el sha256 completo de un archivo, revisando el
// contexto entre bloques para no pasarse del plazo.
func hashArchivo(ctx context.Context, ruta string) (string, error) {
	f, err := os.Open(ruta)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	buf := make([]byte, 64<<10)
	for {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		n, err := f.Read(buf)
		if n > 0 {
			h.Write(buf[:n])
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Escanear recorre las raíces en solo lectura buscando candidatos a
// desahogo: videos grandes, descargas grandes, instaladores APK,
// temporales o caché evidentes y duplicados exactos por sha256
// (solo archivos del tamaño mínimo, hasheando únicamente los que
// comparten tamaño, con techo total de lectura). Nunca sigue
// enlaces simbólicos, salta los ocultos salvo .cache y no entra en
// Android/data ni Android/obb. Respeta el límite de entradas y el
// plazo; si el contexto se cancela devuelve lo encontrado hasta ahí
// junto con el error. El resultado va ordenado de mayor a menor
// tamaño, con un máximo de 50 candidatos.
func Escanear(ctx context.Context, raices []string, opts Opciones) ([]Candidato, error) {
	opts = opts.conDefectos()
	if len(raices) == 0 {
		return nil, errors.New("no hay carpetas que escanear: dime al menos una raíz")
	}
	ctx, cancel := context.WithTimeout(ctx, opts.Plazo)
	defer cancel()

	porRuta := map[string]*Candidato{}
	agregar := func(a archivoVisto, categoria, motivo, hash string) {
		c := nuevoCandidato(a, categoria, motivo, hash)
		porRuta[a.ruta] = &c
	}
	var paraDuplicados []archivoVisto
	entradas := 0
	raicesValidas := 0
	detener := false

	for _, raiz := range raices {
		if detener {
			break
		}
		raiz = filepath.Clean(strings.TrimSpace(raiz))
		if raiz == "" || raiz == "." {
			continue
		}
		info, err := os.Lstat(raiz)
		if err != nil {
			continue // una raíz ausente no tumba el resto del escaneo
		}
		if info.Mode()&os.ModeSymlink != 0 {
			continue // nunca seguir enlaces simbólicos
		}
		raicesValidas++

		err = filepath.WalkDir(raiz, func(ruta string, d os.DirEntry, err error) error {
			if err != nil {
				if d != nil && d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if ctx.Err() != nil {
				detener = true
				return filepath.SkipAll
			}
			entradas++
			if entradas > opts.MaxEntradas {
				detener = true
				return filepath.SkipAll
			}
			rel, errRel := filepath.Rel(raiz, ruta)
			if errRel != nil {
				rel = filepath.Base(ruta)
			}
			partes := []string{strings.ToLower(filepath.Base(raiz))}
			if rel != "." {
				for _, parte := range strings.Split(rel, string(filepath.Separator)) {
					partes = append(partes, strings.ToLower(parte))
				}
			}
			if ruta == raiz {
				if d.IsDir() {
					return nil
				}
				// La raíz misma es un archivo: se evalúa abajo.
			} else {
				for _, parte := range strings.Split(rel, string(filepath.Separator)) {
					if strings.HasPrefix(parte, ".") && parte != ".cache" {
						if d.IsDir() {
							return filepath.SkipDir
						}
						return nil
					}
				}
			}
			if d.Type()&os.ModeSymlink != 0 {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if d.IsDir() && d.Name() == "papelera-potencia" {
				return filepath.SkipDir
			}
			if esRutaSistemaAndroid(ruta) {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if d.IsDir() {
				return nil
			}
			if !d.Type().IsRegular() {
				return nil
			}
			fi, err := d.Info()
			if err != nil {
				return nil
			}
			a := archivoVisto{ruta: ruta, bytes: fi.Size(), modificado: fi.ModTime(), partes: partes}
			if categoria, motivo := clasificar(a, opts); categoria != "" {
				agregar(a, categoria, motivo, "")
			}
			if a.bytes >= opts.MinDuplicado {
				paraDuplicados = append(paraDuplicados, a)
			}
			return nil
		})
		if err != nil && !errors.Is(err, filepath.SkipAll) {
			// WalkDir solo devuelve error si la raíz misma falla;
			// lo demás ya se saltó dentro. Se sigue con lo hallado.
			_ = err
		}
	}
	if raicesValidas == 0 {
		return nil, errors.New("ninguna de las carpetas a escanear existe o todas son enlaces simbólicos, que no sigo")
	}

	// Duplicados exactos: solo se hashea lo que comparte tamaño, y
	// con techo total de lectura. La primera copia (por ruta) se
	// conserva; las demás se marcan.
	porTamano := map[int64][]archivoVisto{}
	for _, a := range paraDuplicados {
		porTamano[a.bytes] = append(porTamano[a.bytes], a)
	}
	var hasheados int64
	for _, grupo := range porTamano {
		if len(grupo) < 2 || ctx.Err() != nil {
			continue
		}
		sort.Slice(grupo, func(i, j int) bool { return grupo[i].ruta < grupo[j].ruta })
		porHash := map[string][]archivoVisto{}
		for _, a := range grupo {
			if hasheados+a.bytes > maxBytesHasheados {
				continue
			}
			hash, err := hashArchivo(ctx, a.ruta)
			if err != nil {
				continue
			}
			hasheados += a.bytes
			porHash[hash] = append(porHash[hash], a)
		}
		for hash, copias := range porHash {
			if len(copias) < 2 {
				continue
			}
			sort.Slice(copias, func(i, j int) bool { return copias[i].ruta < copias[j].ruta })
			original := copias[0]
			for _, copia := range copias[1:] {
				motivo := fmt.Sprintf("duplicado exacto de %s (mismo sha256); la primera copia se conserva salvo que la confirmes por otra categoría", original.ruta)
				agregar(copia, "duplicado", motivo, hash)
			}
		}
	}

	candidatos := make([]Candidato, 0, len(porRuta))
	for _, c := range porRuta {
		candidatos = append(candidatos, *c)
	}
	sort.Slice(candidatos, func(i, j int) bool {
		if candidatos[i].Bytes != candidatos[j].Bytes {
			return candidatos[i].Bytes > candidatos[j].Bytes
		}
		return candidatos[i].Ruta < candidatos[j].Ruta
	})
	if len(candidatos) > maxCandidatos {
		candidatos = candidatos[:maxCandidatos]
	}
	if err := ctx.Err(); err != nil {
		return candidatos, fmt.Errorf("escaneo interrumpido, te muestro lo alcanzado: %w", err)
	}
	return candidatos, nil
}

// metaDesahogo describe la meta de espacio y cuánto falta liberar:
// en un equipo de unos 128 GB, bajar a 90 GB usados o menos; en
// general, dejar al menos el 15 % libre.
func metaDesahogo(libreGB, totalGB float64) (descripcion string, faltaGB float64) {
	if totalGB >= 110 && totalGB <= 145 {
		usado := totalGB - libreGB
		falta := usado - 90
		if falta < 0 {
			falta = 0
		}
		return fmt.Sprintf("bajar a 90 GB usados o menos (hoy van %s GB usados de %s GB)",
			formatoGB(usado), formatoGB(totalGB)), falta
	}
	if totalGB > 0 {
		metaLibre := totalGB * 0.15
		falta := metaLibre - libreGB
		if falta < 0 {
			falta = 0
		}
		return fmt.Sprintf("dejar al menos el 15 %% libre (%s GB de %s GB; hoy hay %s GB libres)",
			formatoGB(metaLibre), formatoGB(totalGB), formatoGB(libreGB)), falta
	}
	return "dejar al menos el 15 % del almacenamiento libre", 0
}

// PlanDesahogo presenta la vista previa numerada de candidatos con
// su ID, tamaño y categoría, el total recuperable y la meta de
// espacio. Declara que nada se ha borrado y cómo confirmar por ID.
func PlanDesahogo(cands []Candidato, libreGB, totalGB float64) string {
	var b strings.Builder
	b.WriteString("Plan de desahogo (vista previa)\n")
	meta, faltaGB := metaDesahogo(libreGB, totalGB)
	fmt.Fprintf(&b, "Meta: %s.\n", meta)
	if faltaGB > 0 {
		fmt.Fprintf(&b, "Para llegar a la meta faltan liberar unos %s GB.\n", formatoGB(faltaGB))
	} else if totalGB > 0 {
		b.WriteString("La meta ya se cumple; esto sería colchón extra.\n")
	}
	if len(cands) == 0 {
		b.WriteString("\nNo encontré candidatos claros a desahogo en lo escaneado.\n")
		b.WriteString("No se ha borrado ni movido nada.\n")
		return b.String()
	}

	var total int64
	ids := make([]string, 0, len(cands))
	b.WriteString("\nCandidatos, de mayor a menor:\n")
	for i, c := range cands {
		total += c.Bytes
		ids = append(ids, c.ID)
		fmt.Fprintf(&b, "%d. [%s] %s — %s — %s\n", i+1, c.ID, formatoBytes(c.Bytes), c.Categoria, c.Ruta)
		if c.Motivo != "" {
			fmt.Fprintf(&b, "   %s\n", c.Motivo)
		}
	}
	fmt.Fprintf(&b, "\nTotal recuperable si mueves todos: %s.\n", formatoBytes(total))
	if faltaGB > 0 {
		if float64(total)/(1<<30) >= faltaGB {
			b.WriteString("Con estos candidatos sí se alcanza la meta.\n")
		} else {
			fmt.Fprintf(&b, "Con estos candidatos no alcanza la meta: aún faltarían unos %s GB por otro lado.\n",
				formatoGB(faltaGB-float64(total)/(1<<30)))
		}
	}
	b.WriteString("\nNo se ha borrado ni movido nada: esto es solo la vista previa.\n")
	b.WriteString("Lo que confirmes no se borra definitivo: se mueve a una papelera y se puede devolver; el espacio se libera cuando vacíes esa papelera, hasta entonces el espacio libre no cambia.\n")
	fmt.Fprintf(&b, "Para moverlos todos, confirma con la frase exacta:\nCONFIRMO MOVER A PAPELERA %s\n", strings.Join(ids, ","))
	b.WriteString("O confirma solo algunos, con sus ID separados por coma y en el orden que quieras, tras la misma frase.\n")
	return b.String()
}

// EjecutarDesahogo mueve los candidatos indicados a la papelera, y
// solo si frase es exactamente «CONFIRMO MOVER A PAPELERA <ids
// separados por coma, en el orden dado>». Sin esa frase no toca
// nada, ni siquiera crea la papelera. Nunca borra definitivo: mueve
// con rename a papelera/<id>-<nombre>, verifica el tamaño en destino
// y aborta cada ítem cuya ruta haya cambiado de tamaño o fecha
// desde el escaneo, o cuyo destino ya exista. La papelera se crea
// con permisos 0700. Devuelve los movidos, sus bytes y, si algún
// ítem falló, el error junto con lo que sí se movió.
func EjecutarDesahogo(cands []Candidato, ids []string, frase string, papelera string) ([]Candidato, int64, error) {
	limpios := make([]string, 0, len(ids))
	vistos := map[string]bool{}
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if vistos[id] {
			return nil, 0, fmt.Errorf("el ID %s viene repetido; no muevo nada hasta que la lista venga limpia", id)
		}
		vistos[id] = true
		limpios = append(limpios, id)
	}
	if len(limpios) == 0 {
		return nil, 0, errors.New("no indicaste ningún ID; no muevo nada")
	}
	esperada := "CONFIRMO MOVER A PAPELERA " + strings.Join(limpios, ",")
	if frase != esperada {
		return nil, 0, fmt.Errorf("confirmación no válida: necesito la frase exacta «%s». No moví ni borré nada", esperada)
	}
	if strings.TrimSpace(papelera) == "" {
		return nil, 0, errors.New("no indicaste la carpeta papelera; no muevo nada")
	}
	porID := map[string]Candidato{}
	for _, c := range cands {
		porID[c.ID] = c
	}
	for _, id := range limpios {
		if _, ok := porID[id]; !ok {
			return nil, 0, fmt.Errorf("el ID %s no está entre los candidatos escaneados; no muevo nada", id)
		}
	}
	if info, err := os.Lstat(papelera); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return nil, 0, errors.New("la papelera es un enlace simbólico y no la uso; no moví nada")
		}
		if !info.IsDir() {
			return nil, 0, errors.New("la ruta de la papelera existe y no es una carpeta; no moví nada")
		}
	}
	if err := os.MkdirAll(papelera, 0o700); err != nil {
		return nil, 0, fmt.Errorf("no pude crear la papelera: %w", err)
	}
	if err := os.Chmod(papelera, 0o700); err != nil {
		return nil, 0, fmt.Errorf("no pude dejar la papelera con permisos 0700: %w", err)
	}

	var movidos []Candidato
	var bytesMovidos int64
	var fallos []error
	for _, id := range limpios {
		c := porID[id]
		info, err := os.Lstat(c.Ruta)
		if err != nil {
			fallos = append(fallos, fmt.Errorf("[%s] %s ya no está o no se puede leer, lo dejo quieto: %w", id, c.Ruta, err))
			continue
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			fallos = append(fallos, fmt.Errorf("[%s] %s ya no es un archivo regular, lo dejo quieto", id, c.Ruta))
			continue
		}
		if info.Size() != c.Bytes || (!c.Modificado.IsZero() && !info.ModTime().Equal(c.Modificado)) {
			fallos = append(fallos, fmt.Errorf("[%s] %s cambió desde el escaneo (tamaño o fecha), lo aborto para no mover otra cosa", id, c.Ruta))
			continue
		}
		destino := filepath.Join(papelera, id+"-"+filepath.Base(c.Ruta))
		if _, err := os.Lstat(destino); err == nil {
			fallos = append(fallos, fmt.Errorf("[%s] ya existe %s en la papelera, no lo sobrescribo", id, destino))
			continue
		}
		if err := moverArchivo(c.Ruta, destino, c.Bytes); err != nil {
			fallos = append(fallos, fmt.Errorf("[%s] no pude mover %s a la papelera (%w); el archivo sigue donde estaba, no borré nada", id, c.Ruta, err))
			continue
		}
		destInfo, err := os.Stat(destino)
		if err != nil || destInfo.Size() != c.Bytes {
			fallos = append(fallos, fmt.Errorf("[%s] moví %s a %s pero no pude verificar su tamaño en destino; revísalo en la papelera antes de seguir", id, c.Ruta, destino))
			continue
		}
		movidos = append(movidos, c)
		bytesMovidos += c.Bytes
	}
	if len(fallos) > 0 {
		return movidos, bytesMovidos, errors.Join(fallos...)
	}
	return movidos, bytesMovidos, nil
}

// moverArchivo renombra; si origen y papelera viven en sistemas de
// archivos distintos (Android: almacenamiento compartido contra la
// casa privada de Termux), copia a un temporal en la papelera,
// verifica tamaño y huella contra el original y solo entonces
// retira el original. Si algo falla, el original queda intacto y
// el temporal se limpia.
func moverArchivo(origen, destino string, bytesEsperados int64) error {
	if err := os.Rename(origen, destino); err == nil {
		return nil
	}
	in, err := os.Open(origen)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := destino + ".parcial"
	out, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	hIn, hOut := sha256.New(), sha256.New()
	n, err := io.Copy(io.MultiWriter(out, hOut), io.TeeReader(in, hIn))
	if err == nil {
		err = out.Sync()
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil || n != bytesEsperados || !bytes.Equal(hIn.Sum(nil), hOut.Sum(nil)) {
		_ = os.Remove(tmp)
		if err != nil {
			return err
		}
		return errors.New("la copia a la papelera no verificó tamaño o huella; el original quedó intacto")
	}
	if err := os.Rename(tmp, destino); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Remove(origen)
}

// ---------------------------------------------------------------------
// 4) Guía ColorOS.
// ---------------------------------------------------------------------

// Datos es lo que se sabe del equipo para la guía. Un campo en cero
// o negativo significa «no se pudo leer».
type Datos struct {
	LibreGB    float64
	TotalGB    float64
	RAMGB      float64
	BateriaPct int
}

// almacenamientoAhogado decide si el almacenamiento está tan justo
// que la RAM virtual sobra: menos del 15 % libre o menos de 10 GB.
func almacenamientoAhogado(d Datos) bool {
	if d.LibreGB <= 0 {
		return false
	}
	if d.LibreGB < 10 {
		return true
	}
	return d.TotalGB > 0 && d.LibreGB < d.TotalGB*0.15
}

// GuiaColorOS da los pasos exactos, en orden, para que un equipo
// ColorOS se sienta más rápido sin root y sin promesas falsas. Los
// ajustes protegidos los toca el dueño con su mano; Chase guía y
// verifica, no duerme aplicaciones ajenas sin permiso especial.
func GuiaColorOS(d Datos) string {
	var b strings.Builder
	b.WriteString("Guía ColorOS para que el celular se sienta más rápido\n")
	if d.TotalGB > 0 && d.LibreGB > 0 {
		fmt.Fprintf(&b, "Tu equipo hoy: %s GB libres de %s GB", formatoGB(d.LibreGB), formatoGB(d.TotalGB))
		if d.RAMGB > 0 {
			fmt.Fprintf(&b, ", %s GB de RAM", formatoGB(d.RAMGB))
		}
		if d.BateriaPct >= 0 {
			fmt.Fprintf(&b, ", batería al %d %%", d.BateriaPct)
		}
		b.WriteString(".\n")
	}
	b.WriteString("Son ajustes protegidos del sistema: los tocas tú, el dueño, siguiendo estos pasos. ")
	b.WriteString("Chase no puede cambiarlos por ti ni dormir aplicaciones ajenas sin un permiso especial del sistema, y no te lo voy a prometer.\n\n")

	b.WriteString("1. Animaciones a 0,5x (la pantalla responde al instante).\n")
	b.WriteString("   Ajustes > Acerca del dispositivo > Versión, y toca 7 veces el número de compilación hasta que diga que ya eres desarrollador. ")
	b.WriteString("Luego Ajustes > Ajustes adicionales (o Sistema) > Opciones de desarrollador, y deja en 0,5x estas tres: escala de animación de ventana, escala de animación de transición y escala de duración del animador. ")
	b.WriteString("Si tu ColorOS lo ofrece sin modo desarrollador, también está en Ajustes > Pantalla y brillo.\n\n")

	b.WriteString("2. Pantalla a 90 Hz fijo.\n")
	b.WriteString("   Ajustes > Pantalla y brillo > Frecuencia de actualización de la pantalla > 90 Hz (fijo, no «Automática»). ")
	b.WriteString("Se siente más fluido al desplazar; a cambio gasta algo más de batería, y por eso va junto al paso 4.\n\n")

	b.WriteString("3. RAM virtual, según tu espacio.\n")
	if almacenamientoAhogado(d) {
		fmt.Fprintf(&b, "   Tu almacenamiento está ahogado (%s GB libres): apaga la RAM virtual en Ajustes > Acerca del dispositivo > RAM > Expansión de RAM. ", formatoGB(d.LibreGB))
		b.WriteString("Esa memoria sale del almacenamiento, y con el disco justo frena más de lo que ayuda. Vuelve a encenderla cuando hayas desahogado.\n\n")
	} else {
		b.WriteString("   Ajustes > Acerca del dispositivo > RAM > Expansión de RAM, y déjala en +2 GB. ")
		b.WriteString("Ayuda a que las aplicaciones no se cierren al cambiar entre ellas; más de +2 GB casi no se nota y sí ocupa almacenamiento.\n\n")
	}

	b.WriteString("4. Batería sin restricción para Termux y Chase.\n")
	b.WriteString("   Ajustes > Batería > Uso de batería (o Gestión de aplicaciones en segundo plano), busca Termux y Chase, y déjalos en «Sin restricciones» o «Permitir actividad en segundo plano». ")
	b.WriteString("Si ColorOS los duerme, las tareas en cola y los avisos llegan tarde o no llegan.\n\n")

	b.WriteString("5. Inicio automático de Termux y Chase.\n")
	b.WriteString("   Ajustes > Aplicaciones > Inicio automático (en algunos ColorOS: Gestión de aplicaciones > Inicio automático), y activa Termux y Chase. ")
	b.WriteString("Así vuelven solos tras reiniciar el celular.\n\n")

	meta, faltaGB := metaDesahogo(d.LibreGB, d.TotalGB)
	b.WriteString("6. Desahoga el almacenamiento.\n")
	fmt.Fprintf(&b, "   Meta: %s.", meta)
	if faltaGB > 0 {
		fmt.Fprintf(&b, " Faltan liberar unos %s GB.", formatoGB(faltaGB))
	}
	b.WriteString(" Pídeme «desahoga mi celular» y te muestro la vista previa con candidatos y tamaños; nada se borra sin tu confirmación exacta por ID, y lo confirmado va a una papelera, no a borrado definitivo.\n\n")

	b.WriteString("7. Verifica y compara.\n")
	b.WriteString("   Antes de tocar nada, pídeme «diagnostica mi celular» y «potencia estado». ")
	b.WriteString("Después de los pasos, repite las dos frases y compara: espacio libre, batería y qué tan fluido se siente al abrir y cambiar de aplicación. ")
	b.WriteString("Si algo se siente peor, deshaz ese paso: todo esto es reversible.\n")
	return b.String()
}

// ---------------------------------------------------------------------
// 5) Tablero de potencia.
// ---------------------------------------------------------------------

// semaforo devuelve el punto de color según dos umbrales.
func semaforo(valor, verde, amarillo float64) string {
	switch {
	case valor >= verde:
		return "🟢"
	case valor >= amarillo:
		return "🟡"
	default:
		return "🔴"
	}
}

// TextoPotencia es el tablero semáforo del equipo: conexión, servidor
// propio, batería, RAM y almacenamiento, cómo activar el servidor
// (nombres de variables, sin valores) y las frases que lo mueven.
func TextoPotencia(e Entorno, servidor bool) string {
	var b strings.Builder
	b.WriteString("Potencia de tu celular\n")

	if e.EnLinea {
		b.WriteString("🟢 Conexión: en línea.\n")
	} else {
		b.WriteString("🔴 Conexión: sin señal. Lo pesado espera en cola y lo ligero corre local.\n")
	}
	if servidor {
		b.WriteString("🟢 Servidor propio: configurado, las tareas pesadas se descargan ahí.\n")
	} else {
		b.WriteString("🟡 Servidor propio: sin configurar. Las tareas pesadas quedan en cola para no ahogar el celular.\n")
	}
	if e.BateriaPct < 0 {
		b.WriteString("⚪ Batería: no la pude leer.\n")
	} else {
		extra := ""
		if e.Cargando {
			extra = ", cargando"
		} else if e.BateriaPct < 20 {
			extra = ", baja: lo que se pueda va al servidor o a la cola"
		}
		fmt.Fprintf(&b, "%s Batería: %d %%%s.\n", semaforo(float64(e.BateriaPct), 50, 20), e.BateriaPct, extra)
	}
	if e.RAMLibreGB > 0 {
		fmt.Fprintf(&b, "%s RAM libre: %s GB.\n", semaforo(e.RAMLibreGB, 2, 1), formatoGB(e.RAMLibreGB))
	} else {
		b.WriteString("⚪ RAM libre: no la pude leer.\n")
	}
	if e.AlmacenLibreGB > 0 {
		fmt.Fprintf(&b, "%s Almacenamiento libre: %s GB.\n", semaforo(e.AlmacenLibreGB, 20, 10), formatoGB(e.AlmacenLibreGB))
	} else {
		b.WriteString("⚪ Almacenamiento libre: no lo pude leer.\n")
	}

	pesada := Decidir(Tarea{Tipo: "resumir"}, Entorno{
		EnLinea:             e.EnLinea,
		ServidorConfigurado: servidor,
		BateriaPct:          e.BateriaPct,
		Cargando:            e.Cargando,
	})
	fmt.Fprintf(&b, "\nUna tarea pesada ahora iría a: %s. %s\n", pesada.Ruta, pesada.Motivo)
	b.WriteString("Una tarea ligera corre en el celular.\n")

	if !servidor {
		b.WriteString("\nCómo activar tu servidor propio:\n")
		b.WriteString("1. En el servidor pide «/api» para obtener la URL pública y el token.\n")
		b.WriteString("2. En el celular guarda esa URL en la variable CHASE_SERVIDOR_URL y ese token en CHASE_SERVIDOR_TOKEN.\n")
		b.WriteString("3. El modelo es opcional en CHASE_SERVIDOR_MODELO; por defecto es «chase».\n")
		b.WriteString("La URL debe ser https y el token no se comparte con nadie ni se muestra aquí.\n")
	}

	b.WriteString("\nFrases para pedírmelo:\n")
	b.WriteString("«potencia mi celular» — este tablero y qué conviene ajustar.\n")
	b.WriteString("«desahoga mi celular» — vista previa de lo que ocupa espacio, sin borrar nada.\n")
	b.WriteString("«guía coloros» — los pasos exactos de ajustes, en orden.\n")
	b.WriteString("«manda al servidor: ...» — la tarea pesada va a tu servidor propio.\n")
	return b.String()
}

// ---------------------------------------------------------------------
// Formato de tamaños, en español.
// ---------------------------------------------------------------------

// formatoBytes presenta un tamaño como «1,5 GiB» o «320 MiB».
func formatoBytes(n int64) string {
	const (
		kib = 1 << 10
		mib = 1 << 20
		gib = 1 << 30
	)
	switch {
	case n >= gib:
		return formatoGB(float64(n)/gib) + " GiB"
	case n >= mib:
		return formatoGB(float64(n)/mib) + " MiB"
	case n >= kib:
		return formatoGB(float64(n)/kib) + " KiB"
	default:
		return fmt.Sprintf("%d B", n)
	}
}

// formatoGB presenta un número con coma decimal y sin ceros de más.
func formatoGB(v float64) string {
	s := fmt.Sprintf("%.1f", v)
	s = strings.TrimSuffix(s, ".0")
	return strings.Replace(s, ".", ",", 1)
}

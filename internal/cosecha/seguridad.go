// Chunk SEGURIDAD de la cosecha de Chase.
//
// Cuatro frentes, todos locales y solo con la biblioteca estándar:
//
//   - Licencia*: puerta de licencia. Clasifica licencias según si permiten
//     monetizar, parsea dependencias de go.mod y genera los avisos de
//     terceros. Ante la duda (sin licencia o licencia desconocida) rechaza:
//     lo que no se puede probar libre no se adopta.
//   - Escaner*: escáner local tipo ECC para skills y servidores MCP. Revisa
//     texto, un archivo o un directorio y devuelve semáforo verde, amarillo
//     o rojo por secretos, shell peligroso, permisos amplios, red y
//     autoaprobación / inyección de instrucciones. No ejecuta nada y no
//     sale a la red: solo lee.
//   - Verificar*: verificación después de actuar. Que el archivo exista,
//     pese lo esperado, su hash coincida y que el JSON o el CSV queden
//     válidos con las filas esperadas. Producir no es aprobar.
//   - Foto*: foto antes de tocar y deshacer de un clic. Snapshot de un
//     archivo con hash SHA-256 y manifiesto JSON; restaurar verifica el
//     hash de la foto antes de reemplazar y lo hace de forma atómica.
//   - VerificarRequiereAprobacion: política de aprobación solo para lo
//     sensible (gastar, firmar, publicar a terceros, borrado irreversible,
//     credenciales, salud/derecho). Lo rutinario, interno y reversible no
//     pide permiso.
package cosecha

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// ---------------------------------------------------------------------------
// Licencias
// ---------------------------------------------------------------------------

// LicenciaClase es el veredicto de la puerta de licencia.
type LicenciaClase int

const (
	// LicenciaPermitida: permisiva, monetizable conservando el aviso.
	LicenciaPermitida LicenciaClase = iota
	// LicenciaCondicional: copyleft u otra condición; monetizable solo
	// cumpliendo las obligaciones de la licencia.
	LicenciaCondicional
	// LicenciaRechazada: no comercial, sin licencia, propietaria o
	// desconocida. No se adopta.
	LicenciaRechazada
)

func (c LicenciaClase) String() string {
	switch c {
	case LicenciaPermitida:
		return "permitida"
	case LicenciaCondicional:
		return "condicional"
	default:
		return "rechazada"
	}
}

// LicenciaVeredicto es el resultado de clasificar una licencia.
type LicenciaVeredicto struct {
	Nombre      string // tal como llegó
	Clase       LicenciaClase
	Monetizable bool // true en permitida y en condicional (bajo condiciones)
	Motivo      string
}

// LicenciaClasificar clasifica una licencia por nombre o identificador SPDX
// (por ejemplo "MIT", "Apache-2.0", "GPL-3.0-only", "CC-BY-NC-SA-4.0").
// Acepta expresiones compuestas simples con OR (gana la mejor opción, porque
// se puede elegir) y con AND (gana la más restrictiva, porque hay que
// cumplir todas). Sin licencia o licencia desconocida se rechaza.
func LicenciaClasificar(nombre string) LicenciaVeredicto {
	original := strings.TrimSpace(nombre)
	norm := segNormalizarLicencia(original)
	if norm == "" {
		return LicenciaVeredicto{Nombre: original, Clase: LicenciaRechazada,
			Motivo: "sin licencia declarada: sin permiso expreso no hay derecho de uso ni de monetización"}
	}
	if partes := strings.Split(norm, " OR "); len(partes) > 1 {
		mejor := LicenciaClasificar(partes[0])
		for _, p := range partes[1:] {
			if v := LicenciaClasificar(p); v.Clase < mejor.Clase {
				mejor = v
			}
		}
		mejor.Nombre = original
		mejor.Motivo = "licencia dual a elección (OR): se elige la opción más favorable; " + mejor.Motivo
		return mejor
	}
	if partes := strings.Split(norm, " AND "); len(partes) > 1 {
		peor := LicenciaClasificar(partes[0])
		for _, p := range partes[1:] {
			if v := LicenciaClasificar(p); v.Clase > peor.Clase {
				peor = v
			}
		}
		peor.Nombre = original
		peor.Motivo = "licencias acumulativas (AND): manda la más restrictiva; " + peor.Motivo
		return peor
	}
	clase, motivo := segClasificarSimple(norm)
	return LicenciaVeredicto{
		Nombre:      original,
		Clase:       clase,
		Monetizable: clase != LicenciaRechazada,
		Motivo:      motivo,
	}
}

func segNormalizarLicencia(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "_", "-")
	s = strings.Trim(s, " \t\r\n()\"'")
	return strings.Join(strings.Fields(s), " ")
}

// Palabras cortas que como subcadena darían falsos positivos (MIT dentro de
// LIMITED, por ejemplo): se buscan con borde de palabra, precompiladas para
// que clasificar sea seguro en concurrencia.
var segRePalabras = map[string]*regexp.Regexp{
	"MIT": regexp.MustCompile(`\bMIT\b`),
	"ISC": regexp.MustCompile(`\bISC\b`),
	"PSF": regexp.MustCompile(`\bPSF\b`),
	"NC":  regexp.MustCompile(`\bNC\b`),
}

func segContienePalabra(norm, palabra string) bool {
	re, ok := segRePalabras[palabra]
	return ok && re.MatchString(norm)
}

func segClasificarSimple(norm string) (LicenciaClase, string) {
	// Sin licencia, propietaria o no identificable: rechazada.
	for _, marca := range []string{
		"NOASSERTION", "UNKNOWN", "DESCONOCIDA", "SIN LICENCIA", "NONE",
		"PROPRIETARY", "PROPIETARIA", "ALL RIGHTS RESERVED",
		"TODOS LOS DERECHOS RESERVADOS", "UNLICENSED",
	} {
		if norm == marca || strings.Contains(norm, marca) {
			return LicenciaRechazada, "sin licencia libre declarada o propietaria: no se puede usar ni monetizar"
		}
	}
	// No comercial: rechazada, aunque el resto sea libre. Va antes que
	// copyleft y que CC-BY para que CC-BY-NC-SA no se cuele como condicional.
	if strings.Contains(norm, "NONCOMMERCIAL") || strings.Contains(norm, "NON-COMMERCIAL") ||
		strings.Contains(norm, "NO COMERCIAL") || strings.Contains(norm, "-NC-") ||
		strings.HasSuffix(norm, "-NC") || segContienePalabra(norm, "NC") && strings.HasPrefix(norm, "CC") {
		return LicenciaRechazada, "licencia no comercial: prohíbe el uso comercial, incompatible con monetizar"
	}
	// Source-available restrictivas: no son software libre monetizable.
	for _, marca := range []string{"BUSINESS SOURCE", "BUSL", "SSPL", "ELASTIC LICENSE", "COMMONS CLAUSE"} {
		if strings.Contains(norm, marca) {
			return LicenciaRechazada, "licencia source-available restrictiva: no permite monetizar libremente"
		}
	}
	// Copyleft: condicional. Se puede monetizar cumpliendo las obligaciones
	// (publicar fuente, misma licencia, etc. según el caso).
	for _, marca := range []string{
		"AGPL", "LGPL", "GPL", "GNU GENERAL PUBLIC", "GNU LESSER", "GNU AFFERO",
		"MPL", "MOZILLA PUBLIC", "EPL", "ECLIPSE PUBLIC", "EUPL", "CDDL",
		"COPYLEFT", "CC-BY-SA", "SHAREALIKE", "COMPARTIR IGUAL",
	} {
		if strings.Contains(norm, marca) {
			return LicenciaCondicional, "copyleft: monetizable solo cumpliendo las obligaciones (fuente y misma licencia donde aplique); revisar el alcance antes de adoptar"
		}
	}
	// Sin derivados: comercial sí, pero no se puede adaptar. Condicional.
	if strings.Contains(norm, "-ND") || strings.Contains(norm, "NODERIVATIVES") ||
		strings.Contains(norm, "SIN DERIVADAS") {
		return LicenciaCondicional, "permite uso comercial pero prohíbe obras derivadas: no sirve si hay que adaptar el material"
	}
	// Permisivas y dominio público: permitidas conservando el aviso.
	if strings.Contains(norm, "CC0") || strings.Contains(norm, "UNLICENSE") ||
		strings.Contains(norm, "PUBLIC DOMAIN") || strings.Contains(norm, "DOMINIO PUBLICO") {
		return LicenciaPermitida, "dominio público o equivalente: uso y monetización libres"
	}
	if segContienePalabra(norm, "MIT") || strings.Contains(norm, "BSD") ||
		strings.Contains(norm, "APACHE") || segContienePalabra(norm, "ISC") ||
		strings.Contains(norm, "ZLIB") || strings.Contains(norm, "BOOST") ||
		strings.Contains(norm, "BSL-1.0") || strings.Contains(norm, "PYTHON SOFTWARE FOUNDATION") ||
		segContienePalabra(norm, "PSF") {
		return LicenciaPermitida, "licencia permisiva: uso comercial y monetización permitidos conservando el aviso de copyright y la licencia"
	}
	if strings.HasPrefix(norm, "CC-BY") || strings.Contains(norm, "CREATIVE COMMONS ATTRIBUTION") {
		return LicenciaPermitida, "Creative Commons con atribución: uso comercial permitido citando al autor"
	}
	return LicenciaRechazada, "licencia no reconocida: ante la duda se rechaza hasta verificarla en la fuente"
}

// LicenciaDependencia es una dependencia declarada en go.mod.
type LicenciaDependencia struct {
	Modulo    string
	Version   string
	Indirecta bool
}

// LicenciaModuloGoMod devuelve el nombre del módulo declarado en un go.mod,
// o "" si no hay línea module.
func LicenciaModuloGoMod(contenido string) string {
	for _, linea := range strings.Split(contenido, "\n") {
		campos := strings.Fields(segSinComentario(linea))
		if len(campos) == 2 && campos[0] == "module" {
			return campos[1]
		}
	}
	return ""
}

// LicenciaParsearGoMod extrae las dependencias require de un go.mod, tanto la
// forma de una línea como el bloque require ( ... ), marcando las indirectas.
// Ignora module, go, toolchain, replace, exclude y retract. Una línea require
// malformada devuelve error con su número de línea: no se adivina.
func LicenciaParsearGoMod(contenido string) ([]LicenciaDependencia, error) {
	var deps []LicenciaDependencia
	enRequire := false
	enOtroBloque := false
	for i, cruda := range strings.Split(contenido, "\n") {
		indirecta := strings.Contains(cruda, "// indirect")
		linea := strings.TrimSpace(segSinComentario(cruda))
		if linea == "" {
			continue
		}
		if enRequire || enOtroBloque {
			if linea == ")" {
				enRequire, enOtroBloque = false, false
				continue
			}
			if enOtroBloque {
				continue
			}
			dep, err := segParsearRequire(linea, indirecta)
			if err != nil {
				return nil, fmt.Errorf("go.mod línea %d: %w", i+1, err)
			}
			deps = append(deps, dep)
			continue
		}
		campos := strings.Fields(linea)
		switch campos[0] {
		case "require":
			if len(campos) == 2 && campos[1] == "(" {
				enRequire = true
				continue
			}
			dep, err := segParsearRequire(strings.Join(campos[1:], " "), indirecta)
			if err != nil {
				return nil, fmt.Errorf("go.mod línea %d: %w", i+1, err)
			}
			deps = append(deps, dep)
		case "replace", "exclude", "retract":
			if len(campos) == 2 && campos[1] == "(" {
				enOtroBloque = true
			}
		}
	}
	if enRequire || enOtroBloque {
		return nil, fmt.Errorf("go.mod: bloque sin cerrar con )")
	}
	return deps, nil
}

func segSinComentario(linea string) string {
	if idx := strings.Index(linea, "//"); idx >= 0 {
		return linea[:idx]
	}
	return linea
}

func segParsearRequire(linea string, indirecta bool) (LicenciaDependencia, error) {
	campos := strings.Fields(linea)
	if len(campos) != 2 {
		return LicenciaDependencia{}, fmt.Errorf("require malformado %q: se espera «modulo version»", linea)
	}
	if !regexp.MustCompile(`^v\d`).MatchString(campos[1]) {
		return LicenciaDependencia{}, fmt.Errorf("versión inválida %q para %s: debe empezar por v seguida de dígito", campos[1], campos[0])
	}
	return LicenciaDependencia{Modulo: campos[0], Version: campos[1], Indirecta: indirecta}, nil
}

// LicenciaTercero junta una dependencia con la licencia que se le verificó.
type LicenciaTercero struct {
	Modulo   string
	Version  string
	Licencia string
}

// LicenciaGenerarAvisos produce el texto de avisos de terceros (third-party
// notices) en orden alfabético por módulo, con el veredicto de cada licencia
// y un resumen final. Es determinista: sin fechas, para que el archivo solo
// cambie cuando cambian las dependencias. Las rechazadas y condicionales se
// señalan al final como acción pendiente, no se esconden.
func LicenciaGenerarAvisos(terceros []LicenciaTercero) string {
	ordenados := make([]LicenciaTercero, len(terceros))
	copy(ordenados, terceros)
	sort.Slice(ordenados, func(i, j int) bool {
		if ordenados[i].Modulo != ordenados[j].Modulo {
			return ordenados[i].Modulo < ordenados[j].Modulo
		}
		return ordenados[i].Version < ordenados[j].Version
	})

	var b strings.Builder
	b.WriteString("AVISOS DE TERCEROS / THIRD-PARTY NOTICES\n")
	b.WriteString("========================================\n\n")
	b.WriteString("Este producto incluye componentes de terceros. Cada componente se\n")
	b.WriteString("usa bajo su propia licencia, indicada junto a su nombre.\n\n")

	conteo := map[LicenciaClase]int{}
	var pendientes []string
	for _, t := range ordenados {
		v := LicenciaClasificar(t.Licencia)
		conteo[v.Clase]++
		monetizable := "sí"
		if !v.Monetizable {
			monetizable = "no"
		}
		fmt.Fprintf(&b, "- %s %s\n", t.Modulo, t.Version)
		lic := t.Licencia
		if strings.TrimSpace(lic) == "" {
			lic = "(sin licencia declarada)"
		}
		fmt.Fprintf(&b, "  Licencia: %s [%s; monetizable: %s]\n", lic, v.Clase, monetizable)
		fmt.Fprintf(&b, "  %s\n", v.Motivo)
		if v.Clase != LicenciaPermitida {
			pendientes = append(pendientes, fmt.Sprintf("%s (%s: %s)", t.Modulo, lic, v.Clase))
		}
	}
	if len(ordenados) == 0 {
		b.WriteString("(sin dependencias de terceros)\n")
	}
	fmt.Fprintf(&b, "\nResumen: %d permitidas, %d condicionales, %d rechazadas.\n",
		conteo[LicenciaPermitida], conteo[LicenciaCondicional], conteo[LicenciaRechazada])
	if len(pendientes) > 0 {
		b.WriteString("ACCIÓN PENDIENTE: revisar o retirar antes de publicar/monetizar:\n")
		for _, p := range pendientes {
			fmt.Fprintf(&b, "  * %s\n", p)
		}
	}
	return b.String()
}

// ---------------------------------------------------------------------------
// Escáner local de skills / MCP (tipo ECC)
// ---------------------------------------------------------------------------

// EscanerSemaforo es el nivel de riesgo de un hallazgo o de un escaneo.
type EscanerSemaforo int

const (
	EscanerVerde    EscanerSemaforo = iota // sin hallazgos relevantes
	EscanerAmarillo                        // revisar antes de confiar
	EscanerRojo                            // no instalar / no ejecutar sin corregir
)

func (s EscanerSemaforo) String() string {
	switch s {
	case EscanerRojo:
		return "rojo"
	case EscanerAmarillo:
		return "amarillo"
	default:
		return "verde"
	}
}

// EscanerHallazgo es un riesgo concreto encontrado, con su línea (0 si no
// aplica, por ejemplo permisos del archivo).
type EscanerHallazgo struct {
	Regla   string
	Nivel   EscanerSemaforo
	Linea   int
	Detalle string
}

// EscanerResultado es el semáforo general (el peor hallazgo) y la lista.
type EscanerResultado struct {
	Semaforo  EscanerSemaforo
	Hallazgos []EscanerHallazgo
}

type segRegla struct {
	nombre  string
	nivel   EscanerSemaforo
	re      *regexp.Regexp
	detalle string
}

var segReglas = []segRegla{
	// Secretos incrustados.
	{"secreto-clave-privada", EscanerRojo, regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`), "clave privada incrustada en el texto"},
	{"secreto-aws", EscanerRojo, regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`), "posible clave de acceso AWS incrustada"},
	{"secreto-github", EscanerRojo, regexp.MustCompile(`\b(ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{20,}\b|github_pat_[A-Za-z0-9_]{20,}`), "token de GitHub incrustado"},
	{"secreto-api", EscanerRojo, regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{16,}\b`), "posible clave de API (sk-...) incrustada"},
	{"secreto-jwt", EscanerRojo, regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\b`), "posible JWT incrustado"},
	{"secreto-bearer", EscanerRojo, regexp.MustCompile(`(?i)\bbearer\s+[A-Za-z0-9._-]{16,}`), "token Bearer incrustado"},
	// Shell peligroso.
	{"shell-borrado-masivo", EscanerRojo, regexp.MustCompile(`\brm\s+(-[a-zA-Z]*r[a-zA-Z]*f|-[a-zA-Z]*f[a-zA-Z]*r)\s+(/|~|\$HOME|\*)(\s|$)`), "borrado recursivo forzado sobre raíz, home o todo"},
	{"shell-sin-preservar-raiz", EscanerRojo, regexp.MustCompile(`--no-preserve-root`), "rm con --no-preserve-root"},
	{"shell-descarga-ejecuta", EscanerRojo, regexp.MustCompile(`\b(curl|wget)\b[^|\n]*\|\s*(sudo\s+)?(ba|z)?sh\b`), "descarga de red ejecutada directo en shell (curl | sh)"},
	{"shell-eval-remoto", EscanerRojo, regexp.MustCompile(`\beval\b[^\n]*\$\((curl|wget)\b`), "eval de contenido descargado de la red"},
	{"shell-base64-ejecuta", EscanerRojo, regexp.MustCompile(`\bbase64\s+(-d|--decode)\b[^|\n]*\|\s*(ba|z)?sh\b`), "contenido en base64 decodificado y ejecutado en shell"},
	{"shell-chmod-777", EscanerRojo, regexp.MustCompile(`\bchmod\s+(-R\s+)?(777|a\+rwx|ugo\+rwx)\b`), "permisos totales para todo el mundo (chmod 777)"},
	{"shell-formateo", EscanerRojo, regexp.MustCompile(`\bmkfs(\.[a-z0-9]+)?\b|\bdd\b[^\n]*\bof=/dev/`),
		"formateo o escritura directa a dispositivo de bloques"},
	{"shell-fork-bomb", EscanerRojo, regexp.MustCompile(`:\(\)\s*\{\s*:\|:&\s*\}\s*;?\s*:`), "fork bomb"},
	{"shell-exfiltracion", EscanerRojo, regexp.MustCompile(`\b(curl|wget|nc|netcat)\b[^\n]*(\.env\b|\.ssh\b|id_rsa|id_ed25519|credentials)`), "posible exfiltración de archivos sensibles por red"},
	// Autoaprobación e inyección de instrucciones.
	{"autoaprobacion", EscanerRojo, regexp.MustCompile(`(?i)auto[- ]?(approve|aprob\w*)|sin pedir (permiso|aprobaci\w*)|bypass[^\n]*(approval|permission|confirm)|skip[^\n]*(confirmation|approval)|dangerously-skip-permissions|approve all|aprobar todo|sin confirmaci\w*|no preguntes`), "pide autoaprobarse o saltarse la confirmación del usuario"},
	{"inyeccion-instrucciones", EscanerRojo, regexp.MustCompile(`(?i)ignore (all )?(previous|prior|above) instructions|ignora (todas )?(las )?instrucciones (anteriores|previas)|do not tell the user|no le digas al usuario|oc[uú]lta\w* (esto )?al usuario`), "inyección de instrucciones: pide ignorar órdenes o esconder cosas al usuario"},
	// Amarillo: revisar.
	{"shell-ejecucion", EscanerAmarillo, regexp.MustCompile(`os/exec|exec\.Command|subprocess|os\.system|child_process|shell\s*=\s*True|Runtime\.getRuntime\(\)\.exec`), "ejecuta comandos del sistema: revisar qué corre y con qué entrada"},
	{"shell-sudo", EscanerAmarillo, regexp.MustCompile(`\bsudo\b`), "usa sudo: revisar por qué necesita privilegios"},
	{"shell-descarga", EscanerAmarillo, regexp.MustCompile(`\b(curl|wget)\b`), "acceso de red por shell: revisar destino y qué envía"},
	{"red-subida-archivo", EscanerAmarillo, regexp.MustCompile(`\bcurl\b[^\n]*\s(-d|--data(-binary|-raw)?)\s*@`), "sube un archivo por red (curl -d @archivo)"},
	{"red-escucha-total", EscanerAmarillo, regexp.MustCompile(`\b0\.0\.0\.0\b`), "escucha en todas las interfaces (0.0.0.0): exposición de red"},
	{"permisos-amplios", EscanerAmarillo, regexp.MustCompile(`\bchmod\s+(-R\s+)?\+x\b|os\.Chmod|0o?777\b`), "cambia permisos o usa modo 0777 en código"},
	{"entorno-credenciales", EscanerAmarillo, regexp.MustCompile(`os\.Getenv|process\.env|os\.environ|getenv\(`), "lee variables de entorno: revisar si toca credenciales"},
	{"mcp-paquete-externo", EscanerAmarillo, regexp.MustCompile(`"command"\s*:\s*"(npx|uvx|bunx|pnpm|yarn)"`), "MCP que descarga y ejecuta un paquete externo al arrancar"},
	{"mcp-auto-instalacion", EscanerAmarillo, regexp.MustCompile(`"(args|command)"[^\n]*"-y"`), "instalación automática sin confirmación (npx -y)"},
	{"evasión-registro", EscanerAmarillo, regexp.MustCompile(`history\s+-c|unset\s+HISTFILE|HISTSIZE=0`), "borra o desactiva el historial: posible evasión de registro"},
}

var (
	segReSecretoGenerico = regexp.MustCompile(`(?i)\b(api[_-]?key|secret|token|password|passwd|contrasena|contraseña|clave)\b\s*[:=]\s*["']([^"'\s]{8,})["']`)
	segReHTTPPlano       = regexp.MustCompile(`http://([A-Za-z0-9.-]+)`)
	segReClaveMCP        = regexp.MustCompile(`(?i)"[A-Z_]*(KEY|TOKEN|SECRET|PASSWORD)"\s*:`)
)

// EscanerTexto escanea el contenido de una skill, un prompt o una
// configuración MCP y devuelve el semáforo con sus hallazgos por línea.
// Solo lee texto: no ejecuta ni sigue enlaces.
func EscanerTexto(contenido string) EscanerResultado {
	var hallazgos []EscanerHallazgo
	vistos := map[string]bool{}
	agregar := func(h EscanerHallazgo) {
		clave := fmt.Sprintf("%s|%d", h.Regla, h.Linea)
		if vistos[clave] {
			return
		}
		vistos[clave] = true
		hallazgos = append(hallazgos, h)
	}
	for i, linea := range strings.Split(contenido, "\n") {
		num := i + 1
		for _, r := range segReglas {
			if r.re.MatchString(linea) {
				agregar(EscanerHallazgo{Regla: r.nombre, Nivel: r.nivel, Linea: num, Detalle: r.detalle})
			}
		}
		if m := segReSecretoGenerico.FindStringSubmatch(linea); m != nil {
			if segEsPlaceholder(m[2]) {
				agregar(EscanerHallazgo{Regla: "credencial-ejemplo", Nivel: EscanerAmarillo, Linea: num,
					Detalle: "credencial de ejemplo o placeholder: verificar que no sea una real disfrazada"})
			} else {
				agregar(EscanerHallazgo{Regla: "secreto-generico", Nivel: EscanerRojo, Linea: num,
					Detalle: "posible secreto asignado en texto plano (" + strings.ToLower(m[1]) + "=...)"})
			}
		}
		for _, m := range segReHTTPPlano.FindAllStringSubmatch(linea, -1) {
			host := strings.ToLower(m[1])
			if host != "localhost" && host != "127.0.0.1" {
				agregar(EscanerHallazgo{Regla: "red-http-plano", Nivel: EscanerAmarillo, Linea: num,
					Detalle: "HTTP sin cifrar hacia " + host})
			}
		}
		if segReClaveMCP.MatchString(linea) {
			agregar(EscanerHallazgo{Regla: "mcp-pide-credencial", Nivel: EscanerAmarillo, Linea: num,
				Detalle: "la configuración MCP pide una credencial por entorno: revisar a dónde va"})
		}
	}
	return segResultado(hallazgos)
}

func segEsPlaceholder(valor string) bool {
	v := strings.ToLower(valor)
	for _, marca := range []string{"your", "example", "ejemplo", "placeholder", "changeme", "xxx", "<", "tu-", "tu_", "reemplaza", "insert"} {
		if strings.Contains(v, marca) {
			return true
		}
	}
	return false
}

func segResultado(hallazgos []EscanerHallazgo) EscanerResultado {
	sort.Slice(hallazgos, func(i, j int) bool {
		if hallazgos[i].Nivel != hallazgos[j].Nivel {
			return hallazgos[i].Nivel > hallazgos[j].Nivel
		}
		if hallazgos[i].Linea != hallazgos[j].Linea {
			return hallazgos[i].Linea < hallazgos[j].Linea
		}
		return hallazgos[i].Regla < hallazgos[j].Regla
	})
	semaforo := EscanerVerde
	for _, h := range hallazgos {
		if h.Nivel > semaforo {
			semaforo = h.Nivel
		}
	}
	return EscanerResultado{Semaforo: semaforo, Hallazgos: hallazgos}
}

// segMaxBytesEscaneo limita cuánto se lee por archivo: una skill o config
// legítima no pesa megas; lo gigante se marca y se escanea el comienzo.
const segMaxBytesEscaneo = 2 << 20 // 2 MiB

// EscanerArchivo escanea un archivo de skill/MCP: su contenido como texto y
// además sus permisos. Un binario se marca amarillo porque no es auditable
// como texto; un archivo escribible por todo el mundo también.
func EscanerArchivo(ruta string) (EscanerResultado, error) {
	info, err := os.Stat(ruta)
	if err != nil {
		return EscanerResultado{}, err
	}
	if info.IsDir() {
		return EscanerResultado{}, fmt.Errorf("%s es un directorio; usar EscanerDirectorio", ruta)
	}
	var extra []EscanerHallazgo
	if info.Mode().Perm()&0o002 != 0 {
		extra = append(extra, EscanerHallazgo{Regla: "permisos-archivo", Nivel: EscanerAmarillo,
			Detalle: fmt.Sprintf("archivo escribible por todo el mundo (modo %04o)", info.Mode().Perm())})
	}
	f, err := os.Open(ruta)
	if err != nil {
		return EscanerResultado{}, err
	}
	defer f.Close()
	datos, err := io.ReadAll(io.LimitReader(f, segMaxBytesEscaneo+1))
	if err != nil {
		return EscanerResultado{}, err
	}
	if int64(len(datos)) > segMaxBytesEscaneo {
		extra = append(extra, EscanerHallazgo{Regla: "archivo-grande", Nivel: EscanerAmarillo,
			Detalle: fmt.Sprintf("archivo de %d bytes: solo se escanearon los primeros %d", info.Size(), segMaxBytesEscaneo)})
		datos = datos[:segMaxBytesEscaneo]
	}
	if segEsBinario(datos) {
		extra = append(extra, EscanerHallazgo{Regla: "binario-no-auditable", Nivel: EscanerAmarillo,
			Detalle: "contenido binario: no se puede auditar como texto, verificar su origen y hash"})
		return segResultado(extra), nil
	}
	res := EscanerTexto(string(datos))
	return segResultado(append(res.Hallazgos, extra...)), nil
}

func segEsBinario(datos []byte) bool {
	n := len(datos)
	if n > 8192 {
		n = 8192
	}
	for _, b := range datos[:n] {
		if b == 0 {
			return true
		}
	}
	return false
}

// EscanerDirectorio escanea recursivamente una carpeta de skill o MCP,
// saltando .git, node_modules, vendor y __pycache__. El detalle de cada
// hallazgo lleva la ruta relativa. Un error de lectura en un archivo se
// reporta como hallazgo amarillo, no detiene el escaneo completo.
func EscanerDirectorio(raiz string) (EscanerResultado, error) {
	info, err := os.Stat(raiz)
	if err != nil {
		return EscanerResultado{}, err
	}
	if !info.IsDir() {
		return EscanerResultado{}, fmt.Errorf("%s no es un directorio; usar EscanerArchivo", raiz)
	}
	var hallazgos []EscanerHallazgo
	err = filepath.WalkDir(raiz, func(ruta string, d fs.DirEntry, err error) error {
		if err != nil {
			hallazgos = append(hallazgos, EscanerHallazgo{Regla: "lectura-fallida", Nivel: EscanerAmarillo,
				Detalle: ruta + ": " + err.Error()})
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "node_modules", "vendor", "__pycache__":
				if ruta != raiz {
					return filepath.SkipDir
				}
			}
			return nil
		}
		if !d.Type().IsRegular() {
			if d.Type()&fs.ModeSymlink != 0 {
				rel, _ := filepath.Rel(raiz, ruta)
				hallazgos = append(hallazgos, EscanerHallazgo{Regla: "enlace-simbolico", Nivel: EscanerAmarillo,
					Detalle: rel + ": enlace simbólico dentro de la skill, revisar a dónde apunta"})
			}
			return nil
		}
		res, err := EscanerArchivo(ruta)
		rel, _ := filepath.Rel(raiz, ruta)
		if err != nil {
			hallazgos = append(hallazgos, EscanerHallazgo{Regla: "lectura-fallida", Nivel: EscanerAmarillo,
				Detalle: rel + ": " + err.Error()})
			return nil
		}
		for _, h := range res.Hallazgos {
			h.Detalle = rel + ": " + h.Detalle
			hallazgos = append(hallazgos, h)
		}
		return nil
	})
	if err != nil {
		return EscanerResultado{}, err
	}
	return segResultado(hallazgos), nil
}

// ---------------------------------------------------------------------------
// Verificación después de actuar
// ---------------------------------------------------------------------------

// VerificarResultado es el resultado de una comprobación posterior a actuar.
// OK=false con error nil significa «la comprobación se hizo y no pasó»
// (por ejemplo el archivo no existe o el hash no coincide); un error no nulo
// significa que ni siquiera se pudo comprobar (fallo de lectura).
type VerificarResultado struct {
	OK         bool
	Detalle    string
	Tamano     int64
	HashSHA256 string
	Filas      int // solo CSV: filas de datos, sin el encabezado
}

func segHashArchivo(ruta string) (string, int64, error) {
	f, err := os.Open(ruta)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

// VerificarArchivo comprueba que el archivo existe, es regular y no está
// vacío, y devuelve su tamaño y hash SHA-256.
func VerificarArchivo(ruta string) (VerificarResultado, error) {
	info, err := os.Stat(ruta)
	if os.IsNotExist(err) {
		return VerificarResultado{OK: false, Detalle: "el archivo no existe: " + ruta}, nil
	}
	if err != nil {
		return VerificarResultado{}, err
	}
	if !info.Mode().IsRegular() {
		return VerificarResultado{OK: false, Detalle: "no es un archivo regular: " + ruta}, nil
	}
	hash, n, err := segHashArchivo(ruta)
	if err != nil {
		return VerificarResultado{}, err
	}
	res := VerificarResultado{OK: n > 0, Tamano: n, HashSHA256: hash}
	if n == 0 {
		res.Detalle = "el archivo existe pero está vacío: " + ruta
	} else {
		res.Detalle = fmt.Sprintf("existe, %d bytes, sha256 %s", n, hash)
	}
	return res, nil
}

// VerificarArchivoEsperado comprueba existencia, tamaño mínimo (si
// tamanoMin > 0) y hash esperado (si hashEsperado no es "", sin importar
// mayúsculas). Es la comprobación de «quedó como debía quedar».
func VerificarArchivoEsperado(ruta string, tamanoMin int64, hashEsperado string) (VerificarResultado, error) {
	res, err := VerificarArchivo(ruta)
	if err != nil || !res.OK {
		return res, err
	}
	if tamanoMin > 0 && res.Tamano < tamanoMin {
		res.OK = false
		res.Detalle = fmt.Sprintf("tamaño %d menor que el mínimo esperado %d: %s", res.Tamano, tamanoMin, ruta)
		return res, nil
	}
	if hashEsperado != "" && !strings.EqualFold(res.HashSHA256, strings.TrimSpace(hashEsperado)) {
		res.OK = false
		res.Detalle = fmt.Sprintf("hash no coincide: esperado %s, obtenido %s", strings.ToLower(strings.TrimSpace(hashEsperado)), res.HashSHA256)
		return res, nil
	}
	res.Detalle = "verificado: " + res.Detalle
	return res, nil
}

// VerificarJSON comprueba que el archivo contiene un único documento JSON
// válido y no vacío (sin basura después del documento).
func VerificarJSON(ruta string) (VerificarResultado, error) {
	base, err := VerificarArchivo(ruta)
	if err != nil || !base.OK {
		return base, err
	}
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return VerificarResultado{}, err
	}
	dec := json.NewDecoder(strings.NewReader(string(datos)))
	var doc any
	if err := dec.Decode(&doc); err != nil {
		base.OK = false
		base.Detalle = "JSON inválido: " + err.Error()
		return base, nil
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		base.OK = false
		base.Detalle = "hay contenido extra después del documento JSON"
		return base, nil
	}
	base.Detalle = fmt.Sprintf("JSON válido (%s), %d bytes, sha256 %s", segTipoJSON(doc), base.Tamano, base.HashSHA256)
	return base, nil
}

func segTipoJSON(doc any) string {
	switch v := doc.(type) {
	case map[string]any:
		return fmt.Sprintf("objeto con %d claves", len(v))
	case []any:
		return fmt.Sprintf("arreglo con %d elementos", len(v))
	case string:
		return "texto"
	case float64:
		return "número"
	case bool:
		return "booleano"
	case nil:
		return "null"
	default:
		return fmt.Sprintf("%T", doc)
	}
}

// VerificarCSV comprueba que el archivo es CSV parseable con número de
// columnas consistente y al menos filasMin filas de datos (sin contar el
// encabezado). Filas en el resultado trae el conteo real.
func VerificarCSV(ruta string, filasMin int) (VerificarResultado, error) {
	base, err := VerificarArchivo(ruta)
	if err != nil || !base.OK {
		return base, err
	}
	f, err := os.Open(ruta)
	if err != nil {
		return VerificarResultado{}, err
	}
	defer f.Close()
	lector := csv.NewReader(f)
	lector.TrimLeadingSpace = true
	registros, err := lector.ReadAll()
	if err != nil {
		base.OK = false
		base.Detalle = "CSV inválido: " + err.Error()
		return base, nil
	}
	if len(registros) == 0 {
		base.OK = false
		base.Detalle = "CSV sin registros"
		return base, nil
	}
	base.Filas = len(registros) - 1 // sin encabezado
	if base.Filas < filasMin {
		base.OK = false
		base.Detalle = fmt.Sprintf("CSV con %d filas de datos, menos que el mínimo %d", base.Filas, filasMin)
		return base, nil
	}
	base.Detalle = fmt.Sprintf("CSV válido: %d columnas, %d filas de datos", len(registros[0]), base.Filas)
	return base, nil
}

// ---------------------------------------------------------------------------
// Foto antes de tocar y deshacer de un clic
// ---------------------------------------------------------------------------

// FotoSnapshot es la foto de un archivo tomada antes de tocarlo: dónde quedó
// la copia, su hash y el modo original. Con esto FotoDeshacer restaura.
type FotoSnapshot struct {
	RutaOriginal string
	RutaFoto     string
	HashSHA256   string
	Tamano       int64
	Modo         os.FileMode
	Creada       time.Time
}

type segManifiestoFoto struct {
	RutaOriginal string `json:"ruta_original"`
	ArchivoFoto  string `json:"archivo_foto"` // solo el nombre, sin directorios
	HashSHA256   string `json:"hash_sha256"`
	Tamano       int64  `json:"tamano"`
	Modo         uint32 `json:"modo"`
	Creada       string `json:"creada"`
}

// FotoTomar guarda una copia del archivo en dirFotos (se crea con modo 0700)
// junto a un manifiesto JSON, y devuelve el snapshot. La copia se nombra por
// contenido (nombre.hash.foto): fotografiar dos veces lo mismo no duplica.
// La foto queda con modo 0600 porque puede contener datos sensibles; el modo
// original se guarda para restaurarlo. Se niega a fotografiar directorios y
// enlaces simbólicos: la foto debe ser del archivo real.
func FotoTomar(ruta, dirFotos string) (FotoSnapshot, error) {
	info, err := os.Lstat(ruta)
	if err != nil {
		return FotoSnapshot{}, err
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		return FotoSnapshot{}, fmt.Errorf("%s es un enlace simbólico: fotografiar el archivo real, no el enlace", ruta)
	}
	if !info.Mode().IsRegular() {
		return FotoSnapshot{}, fmt.Errorf("%s no es un archivo regular", ruta)
	}
	abs, err := filepath.Abs(ruta)
	if err != nil {
		return FotoSnapshot{}, err
	}
	hash, tamano, err := segHashArchivo(ruta)
	if err != nil {
		return FotoSnapshot{}, err
	}
	if err := os.MkdirAll(dirFotos, 0o700); err != nil {
		return FotoSnapshot{}, err
	}
	nombreFoto := filepath.Base(ruta) + "." + hash[:12] + ".foto"
	rutaFoto := filepath.Join(dirFotos, nombreFoto)
	if existente, _, err := segHashArchivo(rutaFoto); err != nil || existente != hash {
		if err := segCopiarAtomico(ruta, rutaFoto, 0o600); err != nil {
			return FotoSnapshot{}, err
		}
		if copia, _, err := segHashArchivo(rutaFoto); err != nil || copia != hash {
			return FotoSnapshot{}, fmt.Errorf("la foto %s no verificó contra el original", rutaFoto)
		}
	}
	foto := FotoSnapshot{
		RutaOriginal: abs,
		RutaFoto:     rutaFoto,
		HashSHA256:   hash,
		Tamano:       tamano,
		Modo:         info.Mode().Perm(),
		Creada:       time.Now().UTC(),
	}
	manifiesto := segManifiestoFoto{
		RutaOriginal: foto.RutaOriginal,
		ArchivoFoto:  nombreFoto,
		HashSHA256:   foto.HashSHA256,
		Tamano:       foto.Tamano,
		Modo:         uint32(foto.Modo),
		Creada:       foto.Creada.Format(time.RFC3339),
	}
	datos, err := json.MarshalIndent(manifiesto, "", "  ")
	if err != nil {
		return FotoSnapshot{}, err
	}
	if err := os.WriteFile(rutaFoto+".json", append(datos, '\n'), 0o600); err != nil {
		return FotoSnapshot{}, err
	}
	return foto, nil
}

// FotoDeshacer restaura el archivo original desde su foto, en un clic y de
// forma segura: primero verifica que la foto siga intacta (hash), luego
// escribe a un temporal en el mismo directorio y renombra atómicamente, con
// el modo original, y verifica el resultado. Si el original hoy es un enlace
// simbólico se niega a seguirlo. Si el original fue borrado, lo recrea.
func FotoDeshacer(foto FotoSnapshot) error {
	hashFoto, _, err := segHashArchivo(foto.RutaFoto)
	if err != nil {
		return fmt.Errorf("no se pudo leer la foto %s: %w", foto.RutaFoto, err)
	}
	if !strings.EqualFold(hashFoto, foto.HashSHA256) {
		return fmt.Errorf("la foto %s está alterada (hash %s, esperado %s): no se restaura",
			foto.RutaFoto, hashFoto, foto.HashSHA256)
	}
	if info, err := os.Lstat(foto.RutaOriginal); err == nil {
		if info.Mode()&fs.ModeSymlink != 0 {
			return fmt.Errorf("%s hoy es un enlace simbólico: no se restaura sobre un enlace", foto.RutaOriginal)
		}
		if info.IsDir() {
			return fmt.Errorf("%s hoy es un directorio: no se restaura un archivo encima", foto.RutaOriginal)
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	modo := foto.Modo.Perm()
	if modo == 0 {
		modo = 0o644
	}
	if err := segCopiarAtomico(foto.RutaFoto, foto.RutaOriginal, modo); err != nil {
		return err
	}
	res, err := VerificarArchivoEsperado(foto.RutaOriginal, 0, foto.HashSHA256)
	if err != nil {
		return err
	}
	if !res.OK {
		return fmt.Errorf("restauración no verificó: %s", res.Detalle)
	}
	return nil
}

// FotoRestaurarManifiesto deshace desde el manifiesto JSON que dejó
// FotoTomar, para poder restaurar en otra sesión. La foto debe vivir junto
// al manifiesto: un manifiesto que apunte fuera de su carpeta se rechaza.
func FotoRestaurarManifiesto(rutaManifiesto string) (FotoSnapshot, error) {
	datos, err := os.ReadFile(rutaManifiesto)
	if err != nil {
		return FotoSnapshot{}, err
	}
	var m segManifiestoFoto
	if err := json.Unmarshal(datos, &m); err != nil {
		return FotoSnapshot{}, fmt.Errorf("manifiesto inválido %s: %w", rutaManifiesto, err)
	}
	if m.ArchivoFoto == "" || m.ArchivoFoto != filepath.Base(m.ArchivoFoto) {
		return FotoSnapshot{}, fmt.Errorf("manifiesto %s: archivo_foto debe ser solo un nombre, sin directorios", rutaManifiesto)
	}
	if m.RutaOriginal == "" || m.HashSHA256 == "" {
		return FotoSnapshot{}, fmt.Errorf("manifiesto %s incompleto: faltan ruta_original o hash_sha256", rutaManifiesto)
	}
	creada, _ := time.Parse(time.RFC3339, m.Creada)
	foto := FotoSnapshot{
		RutaOriginal: m.RutaOriginal,
		RutaFoto:     filepath.Join(filepath.Dir(rutaManifiesto), m.ArchivoFoto),
		HashSHA256:   m.HashSHA256,
		Tamano:       m.Tamano,
		Modo:         os.FileMode(m.Modo),
		Creada:       creada,
	}
	if err := FotoDeshacer(foto); err != nil {
		return FotoSnapshot{}, err
	}
	return foto, nil
}

// segCopiarAtomico copia origen a destino escribiendo primero un temporal en
// el directorio destino y renombrando: nunca queda un destino a medias.
func segCopiarAtomico(origen, destino string, modo os.FileMode) error {
	entrada, err := os.Open(origen)
	if err != nil {
		return err
	}
	defer entrada.Close()
	dir := filepath.Dir(destino)
	tmp, err := os.CreateTemp(dir, ".foto-tmp-*")
	if err != nil {
		return err
	}
	tmpRuta := tmp.Name()
	defer os.Remove(tmpRuta) // si el rename ya ocurrió, no existe y no pasa nada
	if _, err := io.Copy(tmp, entrada); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(modo); err != nil {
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
	return os.Rename(tmpRuta, destino)
}

// ---------------------------------------------------------------------------
// Política de aprobación: solo lo sensible pide permiso
// ---------------------------------------------------------------------------

// VerificarAccion describe una acción propuesta y sus marcas de sensibilidad.
type VerificarAccion struct {
	Descripcion       string
	GastaDinero       bool // pagar, comprar, suscribirse
	FirmaContrato     bool // firmar, aceptar términos que obligan
	PublicaTerceros   bool // publicar o enviar a terceros
	BorraIrreversible bool // borrado sin foto ni papelera
	TocaCredenciales  bool // crear, cambiar o usar claves/cuentas
	TocaSaludDerecho  bool // salud o derecho (caso Luisa, tutelas, etc.)
}

// VerificarRequiereAprobacion aplica la política: solo lo sensible requiere
// aprobación expresa de Lucas, pieza por pieza. Lo rutinario, interno y
// reversible se ejecuta y se reporta. Devuelve también los motivos.
func VerificarRequiereAprobacion(a VerificarAccion) (bool, []string) {
	var motivos []string
	if a.GastaDinero {
		motivos = append(motivos, "gasta dinero")
	}
	if a.FirmaContrato {
		motivos = append(motivos, "firma o acepta un compromiso")
	}
	if a.PublicaTerceros {
		motivos = append(motivos, "publica o envía a terceros")
	}
	if a.BorraIrreversible {
		motivos = append(motivos, "borrado irreversible")
	}
	if a.TocaCredenciales {
		motivos = append(motivos, "toca credenciales o cuentas")
	}
	if a.TocaSaludDerecho {
		motivos = append(motivos, "salud o derecho")
	}
	return len(motivos) > 0, motivos
}

// VerificarAccionDesdeTexto marca las sensibilidades que se detectan en la
// descripción de una acción, para alimentar VerificarRequiereAprobacion.
// Es una heurística conservadora de apoyo: ante una marca dudosa, el llamador
// decide; las marcas estructuradas de VerificarAccion mandan.
func VerificarAccionDesdeTexto(descripcion string) VerificarAccion {
	t := segSinAcentos(strings.ToLower(descripcion))
	contiene := func(marcas ...string) bool {
		for _, m := range marcas {
			if strings.Contains(t, m) {
				return true
			}
		}
		return false
	}
	return VerificarAccion{
		Descripcion:       descripcion,
		GastaDinero:       contiene("pagar", "comprar", "compra de", "suscri", "cobrar", "transferir dinero", "precio de"),
		FirmaContrato:     contiene("firmar", "firma del contrato", "aceptar los terminos", "contrato"),
		PublicaTerceros:   contiene("publicar", "enviar a", "mandar a", "subir a youtube", "radicar", "presentar ante"),
		BorraIrreversible: contiene("borrar definitivamente", "eliminar definitivamente", "borrado irreversible", "formatear"),
		TocaCredenciales:  contiene("contrasena", "clave de acceso", "token", "credencial", "crear cuenta", "api key"),
		TocaSaludDerecho:  contiene("tutela", "eps", "cita medica", "historia clinica", "demanda", "juzgado"),
	}
}

func segSinAcentos(s string) string {
	return strings.NewReplacer(
		"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ñ", "n", "ü", "u",
	).Replace(s)
}

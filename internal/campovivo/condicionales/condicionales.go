// Package condicionales es la puerta de los motores pesados de la oleada 7
// (Whisper, Piper, Tesseract, embeddings ONNX, spaCy, audio Opus,
// navegador, WhatsApp/Raquel, Modbus): contrato y validación de entrada,
// manifiesto de plásmido firmado (ed25519) con hash del activo y
// allowlist de capacidades, y subproceso declarado sin shell.
//
// Regla de la casa: sin activo firmado verificado, el motor está FUERA.
// Este paquete no transcribe, no sintetiza voz, no hace OCR ni embeddings:
// declara el contrato y rechaza ejecutar hasta que el plásmido verifique.
package condicionales

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"sort"
	"strings"
	"time"
)

var ErrMotorFuera = errors.New("condicionales: motor fuera — sin activo firmado verificado no se ejecuta ni se finge la capacidad")

type Capacidad string

const (
	WhisperASR   Capacidad = "whisper.asr"     // ASR español offline
	PiperTTS     Capacidad = "piper.tts"       // TTS español offline
	TesseractOCR Capacidad = "tesseract.ocr"   // OCR español
	Embeddings   Capacidad = "embeddings.onnx" // MiniLM int8
	SpacyNLP     Capacidad = "spacy.nlp"       // POS/NER/lemas español
	AudioOpus    Capacidad = "audio.opus"      // MP3/Opus + MFCC
	Navegador    Capacidad = "navegador.cdp"   // navegador agente declarado
	WhatsApp     Capacidad = "whatsapp.raquel" // canal gobernado
	Modbus       Capacidad = "modbus.serial"   // estaciones/básculas RS-485/TCP
)

// Contrato describe entrada/salida esperadas de cada motor condicional.
type Contrato struct {
	Capacidad Capacidad
	Entrada   string
	Salida    string
	Via       string // "plásmido firmado" o "subproceso declarado"
	Validar   func(entrada map[string]string) error
}

func exigir(entrada map[string]string, claves ...string) error {
	for _, k := range claves {
		if strings.TrimSpace(entrada[k]) == "" {
			return fmt.Errorf("condicionales: entrada exige %q", k)
		}
	}
	return nil
}

func soloIdiomaEs(entrada map[string]string) error {
	if l := entrada["idioma"]; l != "" && l != "es" {
		return fmt.Errorf("condicionales: idioma %q no declarado (solo es en este contrato)", l)
	}
	return nil
}

// Contratos es el registro cerrado de condicionales de la oleada 7.
var Contratos = map[Capacidad]Contrato{
	WhisperASR: {WhisperASR, "audio wav 16kHz mono (ruta) + idioma", "texto + segmentos con tiempos", "plásmido firmado",
		func(e map[string]string) error {
			if err := exigir(e, "audio"); err != nil {
				return err
			}
			if !strings.HasSuffix(strings.ToLower(e["audio"]), ".wav") {
				return errors.New("condicionales: whisper espera .wav declarado")
			}
			return soloIdiomaEs(e)
		}},
	PiperTTS: {PiperTTS, "texto + voz declarada", "audio wav", "plásmido firmado",
		func(e map[string]string) error {
			if err := exigir(e, "texto", "voz"); err != nil {
				return err
			}
			if len(e["texto"]) > 10000 {
				return errors.New("condicionales: texto TTS demasiado largo, partir en trozos")
			}
			return soloIdiomaEs(e)
		}},
	TesseractOCR: {TesseractOCR, "imagen (ruta) + idioma", "texto + cajas por palabra", "plásmido Wasm firmado",
		func(e map[string]string) error {
			if err := exigir(e, "imagen"); err != nil {
				return err
			}
			return soloIdiomaEs(e)
		}},
	Embeddings: {Embeddings, "textos", "vectores float32 normalizados, dimensión declarada en manifiesto", "activo firmado",
		func(e map[string]string) error { return exigir(e, "texto") }},
	SpacyNLP: {SpacyNLP, "texto español", "tokens con POS/lema y entidades", "plásmido firmado",
		func(e map[string]string) error {
			if err := exigir(e, "texto"); err != nil {
				return err
			}
			return soloIdiomaEs(e)
		}},
	AudioOpus: {AudioOpus, "audio mp3/opus/wav (ruta)", "pcm/mfcc/espectrograma según operación", "plásmido o subproceso declarado",
		func(e map[string]string) error {
			if err := exigir(e, "audio", "operacion"); err != nil {
				return err
			}
			switch e["operacion"] {
			case "decodificar", "mfcc", "espectrograma", "segmentar":
				return nil
			}
			return fmt.Errorf("condicionales: operación de audio %q no declarada", e["operacion"])
		}},
	Navegador: {Navegador, "URL aprobada + acción declarada", "evidencia: captura/texto/estado", "subproceso declarado",
		func(e map[string]string) error {
			if err := exigir(e, "url", "accion"); err != nil {
				return err
			}
			if !strings.HasPrefix(e["url"], "https://") {
				return errors.New("condicionales: navegador solo https declarado")
			}
			return nil
		}},
	WhatsApp: {WhatsApp, "mensaje entrante + identidad IA declarada", "respuesta gobernada o escalado a Lucas", "canal gobernado",
		func(e map[string]string) error {
			if err := exigir(e, "mensaje", "identidad_ia"); err != nil {
				return err
			}
			if e["identidad_ia"] != "declarada" {
				return errors.New("condicionales: WhatsApp/Raquel exige identidad IA declarada al interlocutor")
			}
			return nil
		}},
	Modbus: {Modbus, "dirección esclavo 1..247 + función + registro", "valores leídos/escritos con CRC verificado por el motor", "subproceso declarado",
		func(e map[string]string) error {
			if err := exigir(e, "esclavo", "funcion", "registro"); err != nil {
				return err
			}
			var esclavo, funcion int
			if _, err := fmt.Sscanf(e["esclavo"], "%d", &esclavo); err != nil || esclavo < 1 || esclavo > 247 {
				return errors.New("condicionales: esclavo Modbus 1..247")
			}
			if _, err := fmt.Sscanf(e["funcion"], "%d", &funcion); err != nil || funcion < 1 || funcion > 16 {
				return errors.New("condicionales: función Modbus 1..16 en este contrato")
			}
			return nil
		}},
}

// ---------- Manifiesto de plásmido firmado ----------

// Manifiesto declara un activo (motor/modelo) descargable: qué capacidad
// da, su hash y quién lo firma. La firma ed25519 cubre el JSON canónico
// del manifiesto sin el campo Firma.
type Manifiesto struct {
	Nombre      string      `json:"nombre"`
	Version     string      `json:"version"`
	Capacidades []Capacidad `json:"capacidades"`
	SHA256      string      `json:"sha256"` // hex del activo
	Licencia    string      `json:"licencia"`
	Firma       string      `json:"firma,omitempty"` // hex ed25519
}

func (m Manifiesto) canonico() ([]byte, error) {
	copia := m
	copia.Firma = ""
	sort.Slice(copia.Capacidades, func(i, j int) bool { return copia.Capacidades[i] < copia.Capacidades[j] })
	return json.Marshal(copia)
}

// Firmar produce la firma del manifiesto con la clave privada del dueño.
func (m *Manifiesto) Firmar(priv ed25519.PrivateKey) error {
	b, err := m.canonico()
	if err != nil {
		return err
	}
	m.Firma = hex.EncodeToString(ed25519.Sign(priv, b))
	return nil
}

// Verificar comprueba firma contra la clave pública declarada y que el
// hash del activo dado coincide. Sin esto, el motor sigue fuera.
func (m Manifiesto) Verificar(pub ed25519.PublicKey, activo []byte) error {
	if m.Nombre == "" || m.Version == "" || len(m.Capacidades) == 0 || m.Licencia == "" {
		return errors.New("condicionales: manifiesto incompleto (nombre, versión, capacidades, licencia)")
	}
	for _, c := range m.Capacidades {
		if _, ok := Contratos[c]; !ok {
			return fmt.Errorf("condicionales: capacidad %q no está en el registro declarado", c)
		}
	}
	if len(pub) != ed25519.PublicKeySize {
		return errors.New("condicionales: clave pública ed25519 inválida")
	}
	firma, err := hex.DecodeString(m.Firma)
	if err != nil || len(firma) != ed25519.SignatureSize {
		return errors.New("condicionales: firma ausente o malformada — motor fuera")
	}
	b, err := m.canonico()
	if err != nil {
		return err
	}
	if !ed25519.Verify(pub, b, firma) {
		return errors.New("condicionales: firma no verifica — motor fuera")
	}
	h := sha256.Sum256(activo)
	if hex.EncodeToString(h[:]) != strings.ToLower(m.SHA256) {
		return errors.New("condicionales: hash del activo no coincide con el manifiesto — motor fuera")
	}
	return nil
}

func (m Manifiesto) DaCapacidad(c Capacidad) bool {
	for _, x := range m.Capacidades {
		if x == c {
			return true
		}
	}
	return false
}

// ---------- Puerta de ejecución ----------

// Puerta solo deja pasar una capacidad si hay manifiesto verificado que
// la declara Y un runner de subproceso declarado. En cualquier otro caso
// devuelve ErrMotorFuera tras validar la entrada contra el contrato.
type Puerta struct {
	Manifiesto *Manifiesto // nil = ningún activo instalado
	Verificado bool        // resultado de Manifiesto.Verificar, registrado por el instalador
	Runner     Runner      // subproceso declarado; nil = sin runner
}

type Runner interface {
	Ejecutar(ctx context.Context, binario string, args []string) ([]byte, error)
}

// Estado declara honestamente si la capacidad está dentro o fuera y por qué.
func (p Puerta) Estado(c Capacidad) (dentro bool, razon string) {
	if _, ok := Contratos[c]; !ok {
		return false, "capacidad no declarada en la oleada 7"
	}
	if p.Manifiesto == nil {
		return false, "sin activo instalado: motor fuera, solo contrato"
	}
	if !p.Verificado {
		return false, "activo presente pero firma/hash sin verificar: motor fuera"
	}
	if !p.Manifiesto.DaCapacidad(c) {
		return false, "el manifiesto verificado no declara esta capacidad"
	}
	if p.Runner == nil {
		return false, "manifiesto verificado pero sin runner de subproceso declarado"
	}
	return true, "plásmido firmado verificado + runner declarado"
}

// Ejecutar valida la entrada y, solo si la puerta está dentro, delega al
// runner declarado con argumentos construidos por el llamador ya validados
// contra la allowlist del subproceso. Nunca finge una salida.
func (p Puerta) Ejecutar(ctx context.Context, c Capacidad, entrada map[string]string, binario string, args []string) ([]byte, error) {
	contrato, ok := Contratos[c]
	if !ok {
		return nil, fmt.Errorf("condicionales: capacidad %q no declarada", c)
	}
	if contrato.Validar != nil {
		if err := contrato.Validar(entrada); err != nil {
			return nil, err
		}
	}
	if dentro, _ := p.Estado(c); !dentro {
		return nil, ErrMotorFuera
	}
	if binario == "" || strings.ContainsAny(binario, " ;|&$`") {
		return nil, errors.New("condicionales: binario de subproceso no declarado limpiamente")
	}
	return p.Runner.Ejecutar(ctx, binario, args)
}

// RunnerExec: subproceso real sin shell, timeout y entorno mínimo dado.
type RunnerExec struct {
	Timeout time.Duration
	Env     []string // entorno explícito; vacío = heredar (declarado por el llamador)
}

func (r RunnerExec) Ejecutar(ctx context.Context, binario string, args []string) ([]byte, error) {
	timeout := r.Timeout
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, binario, args...)
	if r.Env != nil {
		cmd.Env = r.Env
	}
	return cmd.Output()
}

// Declaradas lista las capacidades condicionales con su vía.
func Declaradas() []Contrato {
	var out []Contrato
	for _, c := range Contratos {
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Capacidad < out[j].Capacidad })
	return out
}

package termuxapi

// Catálogo completo Termux:API (orden de Lucas, 2026-12-21:
// «cablea eso y que se potencie al máximo»). Antes la allowlist
// tenía 7 comandos y ningún llamador: capacidad declarada, no
// cableada. Ahora cada comando real de Termux:API que un agente
// en el teléfono puede usar con seguridad está declarado con su
// permiso Android (se concede uno a uno), su freno si actúa hacia
// terceros (SMS, llamada) y validador cerrado de argumentos.
// Sin shell nunca: exec directo del binario de la allowlist.

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// comandosDeTexto admiten texto libre como argumento (sin shell,
// el texto no se interpreta; la defensa de metacaracteres no
// aplica porque un SMS con «;» es un SMS legítimo).
var comandosDeTexto = map[string]bool{
	"notificacion": true, "sms-enviar": true, "hablar": true,
	"toast": true, "portapapeles-escribir": true, "compartir": true, "dialogo": true,
}

var (
	textoLargo  = regexp.MustCompile(`^[^\x00-\x08\x0b-\x1f]{1,1000}$`)
	telefonoRe  = regexp.MustCompile(`^\+?[0-9][0-9 ()-]{5,19}$`)
	nombreSegRe = regexp.MustCompile(`^[A-Za-z0-9_.\- ]{1,80}$`)
)

// rutaSegura: ruta absoluta sin «..» ni metacaracteres; el agente
// pasa rutas bajo su carpeta de estado, nunca texto libre crudo.
func rutaSegura(r string) error {
	if !strings.HasPrefix(r, "/") || strings.Contains(r, "..") ||
		strings.ContainsAny(r, ";|&$`><\n\x00") || len(r) > 300 {
		return fmt.Errorf("termuxapi: ruta no declarada %q", r)
	}
	return nil
}

func enteroEn(s string, min, max int) error {
	n, err := strconv.Atoi(s)
	if err != nil || n < min || n > max {
		return fmt.Errorf("termuxapi: número %q fuera de [%d,%d]", s, min, max)
	}
	return nil
}

// pares valida opciones --clave valor dentro de un conjunto cerrado.
func pares(permitidas map[string]func(string) error) func([]string) error {
	return func(args []string) error {
		for i := 0; i < len(args); i += 2 {
			if i+1 >= len(args) {
				return errors.New("termuxapi: argumento sin valor")
			}
			v, ok := permitidas[args[i]]
			if !ok {
				return fmt.Errorf("termuxapi: opción %q no declarada", args[i])
			}
			if v != nil {
				if err := v(args[i+1]); err != nil {
					return err
				}
			}
		}
		return nil
	}
}

func textoVal(max int) func(string) error {
	return func(s string) error {
		if len([]rune(s)) > max || !textoLargo.MatchString(s) {
			return errors.New("termuxapi: texto inválido o demasiado largo")
		}
		return nil
	}
}

func unoDe(valores ...string) func(string) error {
	return func(s string) error {
		for _, v := range valores {
			if s == v {
				return nil
			}
		}
		return fmt.Errorf("termuxapi: valor %q no declarado", s)
	}
}

func init() {
	extra := map[string]Comando{
		// --- Percepción: cámara, micrófono, sensores, GPS ya arriba ---
		"camara-info": {Binario: "termux-camera-info", Descripcion: "cámaras del teléfono", Permiso: "Cámara", PrimerPlano: true, ValidarArgs: sinArgs},
		"foto": {Binario: "termux-camera-photo", Descripcion: "tomar foto a archivo", Permiso: "Cámara", PrimerPlano: true, ValidarArgs: func(args []string) error {
			// [-c id] ruta.jpg
			if len(args) == 3 && args[0] == "-c" {
				if err := enteroEn(args[1], 0, 9); err != nil {
					return err
				}
				return rutaSegura(args[2])
			}
			if len(args) == 1 {
				return rutaSegura(args[0])
			}
			return errors.New("termuxapi: foto admite [-c id] ruta")
		}},
		"grabar-audio": {Binario: "termux-microphone-record", Descripcion: "grabar audio a archivo (segundos dados)", Permiso: "Micrófono", PrimerPlano: true, ValidarArgs: pares(map[string]func(string) error{
			"-f": rutaSegura, "-l": func(s string) error { return enteroEn(s, 1, 3600) },
			"-e": unoDe("aac", "amr_wb", "amr_nb"), "-b": func(s string) error { return enteroEn(s, 8000, 320000) },
			"-r": func(s string) error { return enteroEn(s, 8000, 48000) }, "-c": func(s string) error { return enteroEn(s, 1, 2) },
		})},
		"parar-audio": {Binario: "termux-microphone-record", Descripcion: "detener grabación", Permiso: "Micrófono", ValidarArgs: func(args []string) error {
			if len(args) == 1 && args[0] == "-q" {
				return nil
			}
			return errors.New("termuxapi: solo -q")
		}},
		"audio-info": {Binario: "termux-microphone-record", Descripcion: "estado de grabación", Permiso: "Micrófono", ValidarArgs: func(args []string) error {
			if len(args) == 1 && args[0] == "-i" {
				return nil
			}
			return errors.New("termuxapi: solo -i")
		}},
		"sensor-leer": {Binario: "termux-sensor", Descripcion: "leer un sensor una vez", ValidarArgs: pares(map[string]func(string) error{
			"-s": func(s string) error {
				if !nombreSegRe.MatchString(s) {
					return errors.New("termuxapi: nombre de sensor inválido")
				}
				return nil
			},
			"-n": func(s string) error { return enteroEn(s, 1, 20) },
			"-d": func(s string) error { return enteroEn(s, 0, 10000) },
		})},
		"huella": {Binario: "termux-fingerprint", Descripcion: "autenticación por huella del dueño", ValidarArgs: pares(map[string]func(string) error{
			"-t": textoVal(80), "-d": textoVal(200), "-s": textoVal(80),
		})},
		"nfc-leer": {Binario: "termux-nfc", Descripcion: "leer etiqueta NFC", ValidarArgs: func(args []string) error {
			if len(args) == 2 && args[0] == "-r" && args[1] == "short" {
				return nil
			}
			return errors.New("termuxapi: solo -r short (lectura)")
		}},
		"usb-lista": {Binario: "termux-usb", Descripcion: "dispositivos USB conectados", ValidarArgs: func(args []string) error {
			if len(args) == 1 && args[0] == "-l" {
				return nil
			}
			return errors.New("termuxapi: solo -l")
		}},

		// --- Comunicación: freno en SMS y llamada ---
		"sms-lista": {Binario: "termux-sms-list", Descripcion: "últimos SMS", Permiso: "SMS", ValidarArgs: pares(map[string]func(string) error{
			"-l": func(s string) error { return enteroEn(s, 1, 100) },
			"-o": func(s string) error { return enteroEn(s, 0, 10000) },
			"-t": unoDe("inbox", "sent", "draft", "outbox", "failed", "queued", "all"),
			"-n": func(s string) error {
				if !telefonoRe.MatchString(s) {
					return errors.New("termuxapi: número inválido")
				}
				return nil
			},
		})},
		"sms-enviar": {Binario: "termux-sms-send", Descripcion: "enviar SMS (freno: confirmación del dueño)", Permiso: "SMS", Freno: true, ValidarArgs: func(args []string) error {
			// -n numero texto...
			if len(args) < 3 || args[0] != "-n" || !telefonoRe.MatchString(args[1]) {
				return errors.New("termuxapi: sms-enviar admite -n numero texto")
			}
			return textoVal(1000)(strings.Join(args[2:], " "))
		}},
		"llamada": {Binario: "termux-telephony-call", Descripcion: "llamar a un número (freno: confirmación del dueño)", Permiso: "Teléfono", Freno: true, ValidarArgs: func(args []string) error {
			if len(args) == 1 && telefonoRe.MatchString(args[0]) {
				return nil
			}
			return errors.New("termuxapi: llamada admite un número")
		}},
		"registro-llamadas": {Binario: "termux-call-log", Descripcion: "registro de llamadas", Permiso: "Registro de llamadas", ValidarArgs: pares(map[string]func(string) error{
			"-l": func(s string) error { return enteroEn(s, 1, 100) },
			"-o": func(s string) error { return enteroEn(s, 0, 10000) },
		})},
		"contactos":     {Binario: "termux-contact-list", Descripcion: "contactos del teléfono", Permiso: "Contactos", ValidarArgs: sinArgs},
		"telefono-info": {Binario: "termux-telephony-deviceinfo", Descripcion: "info de telefonía y red móvil", Permiso: "Teléfono", ValidarArgs: sinArgs},
		"celdas":        {Binario: "termux-telephony-cellinfo", Descripcion: "celdas móviles cercanas", Permiso: "Ubicación", ValidarArgs: sinArgs},

		// --- Salida local: voz, pantalla, portapapeles, linterna ---
		"hablar": {Binario: "termux-tts-speak", Descripcion: "hablar con la voz del teléfono", ValidarArgs: func(args []string) error {
			// [-l es] texto...
			rest := args
			if len(args) >= 2 && args[0] == "-l" {
				if err := unoDe("es", "en", "pt", "fr", "de", "it")(args[1]); err != nil {
					return err
				}
				rest = args[2:]
			}
			if len(rest) == 0 {
				return errors.New("termuxapi: hablar necesita texto")
			}
			return textoVal(1000)(strings.Join(rest, " "))
		}},
		"toast": {Binario: "termux-toast", Descripcion: "mensaje breve en pantalla", ValidarArgs: func(args []string) error {
			if len(args) == 0 {
				return errors.New("termuxapi: toast necesita texto")
			}
			return textoVal(200)(strings.Join(args, " "))
		}},
		"portapapeles-escribir": {Binario: "termux-clipboard-set", Descripcion: "copiar texto al portapapeles", ValidarArgs: func(args []string) error {
			if len(args) == 0 {
				return errors.New("termuxapi: falta el texto")
			}
			return textoVal(5000)(strings.Join(args, " "))
		}},
		"linterna": {Binario: "termux-torch", Descripcion: "linterna encender/apagar", Permiso: "Cámara", ValidarArgs: func(args []string) error {
			if len(args) == 1 {
				return unoDe("on", "off")(args[0])
			}
			return errors.New("termuxapi: linterna on|off")
		}},
		"notificacion-quitar": {Binario: "termux-notification-remove", Descripcion: "retirar notificación por id", Permiso: "Notificaciones", ValidarArgs: pares(map[string]func(string) error{
			"--id": func(s string) error {
				if !nombreSegRe.MatchString(s) {
					return errors.New("termuxapi: id inválido")
				}
				return nil
			},
		})},
		"volumen": {Binario: "termux-volume", Descripcion: "volumen por canal", ValidarArgs: func(args []string) error {
			if len(args) == 0 {
				return nil // listar
			}
			if len(args) == 2 {
				if err := unoDe("alarm", "music", "notification", "ring", "system", "call")(args[0]); err != nil {
					return err
				}
				return enteroEn(args[1], 0, 30)
			}
			return errors.New("termuxapi: volumen [canal nivel]")
		}},
		"brillo": {Binario: "termux-brightness", Descripcion: "brillo de pantalla 0..255", ValidarArgs: func(args []string) error {
			if len(args) == 1 {
				return enteroEn(args[0], 0, 255)
			}
			return errors.New("termuxapi: brillo 0..255")
		}},
		"compartir": {Binario: "termux-share", Descripcion: "compartir texto con otra app (el dueño elige en pantalla)", ValidarArgs: func(args []string) error {
			if len(args) == 0 {
				return errors.New("termuxapi: falta el texto")
			}
			return textoVal(2000)(strings.Join(args, " "))
		}},
		"media-escanear": {Binario: "termux-media-scan", Descripcion: "registrar archivo en la galería", ValidarArgs: func(args []string) error {
			if len(args) == 1 {
				return rutaSegura(args[0])
			}
			return errors.New("termuxapi: una ruta")
		}},

		// --- Red y energía ---
		"wifi-escaneo": {Binario: "termux-wifi-scaninfo", Descripcion: "redes wifi cercanas", Permiso: "Ubicación", ValidarArgs: sinArgs},
		"wifi-activar": {Binario: "termux-wifi-enable", Descripcion: "encender/apagar wifi", ValidarArgs: func(args []string) error {
			if len(args) == 1 {
				return unoDe("true", "false")(args[0])
			}
			return errors.New("termuxapi: wifi-activar true|false")
		}},
		"descarga": {Binario: "termux-download", Descripcion: "descargar por el gestor de Android (solo https)", ValidarArgs: pares(map[string]func(string) error{
			"-t": textoVal(120), "-d": textoVal(300),
			"-u": func(s string) error {
				if !strings.HasPrefix(s, "https://") || strings.ContainsAny(s, " \n") {
					return errors.New("termuxapi: solo URL https")
				}
				return nil
			},
		})},

		// --- Permanencia: trabajo programado y wake-lock ---
		"trabajo-programado": {Binario: "termux-job-scheduler", Descripcion: "programar trabajo persistente (sobrevive reinicio)", ValidarArgs: pares(map[string]func(string) error{
			"--script":          rutaSegura,
			"--period-ms":       func(s string) error { return enteroEn(s, 900000, 604800000) },
			"--job-id":          func(s string) error { return enteroEn(s, 1, 99999) },
			"--persisted":       unoDe("true", "false"),
			"--battery-not-low": unoDe("true", "false"),
			"--charging":        unoDe("true", "false"),
			"--network":         unoDe("any", "unmetered", "cellular", "not_roaming", "none"),
		})},
		"trabajos-lista": {Binario: "termux-job-scheduler", Descripcion: "trabajos programados pendientes", ValidarArgs: func(args []string) error {
			if len(args) == 1 && args[0] == "-p" {
				return nil
			}
			return errors.New("termuxapi: solo -p")
		}},
		"trabajo-cancelar": {Binario: "termux-job-scheduler", Descripcion: "cancelar trabajo programado", ValidarArgs: pares(map[string]func(string) error{
			"--cancel": func(s string) error { return enteroEn(s, 1, 99999) },
		})},
		"despertar": {Binario: "termux-wake-lock", Descripcion: "mantener Chase despierto con pantalla apagada", ValidarArgs: sinArgs},
		"dormir":    {Binario: "termux-wake-unlock", Descripcion: "soltar el wake-lock", ValidarArgs: sinArgs},
		// --- Poderes poco explotados (Gemini, 2026-12-21) ---
		"dialogo": {Binario: "termux-dialog", Descripcion: "pedir un dato con diálogo nativo", ValidarArgs: pares(map[string]func(string) error{"-t": textoVal(120), "-i": textoVal(200)})},
		"abrir-url": {Binario: "termux-open-url", Descripcion: "abrir URL https en el navegador", ValidarArgs: func(args []string) error {
			if len(args) == 1 && strings.HasPrefix(args[0], "https://") && !strings.ContainsAny(args[0], " \n") {
				return nil
			}
			return errors.New("termuxapi: solo una URL https")
		}},
		"fondo-pantalla": {Binario: "termux-wallpaper", Descripcion: "fondo de pantalla desde archivo", ValidarArgs: pares(map[string]func(string) error{"-f": rutaSegura})},
		"infrarrojo":     {Binario: "termux-infrared-transmit", Descripcion: "transmitir infrarrojo (si el hardware lo trae)", ValidarArgs: pares(map[string]func(string) error{"-f": func(s string) error { return enteroEn(s, 10000, 100000) }})},
		"keystore-lista": {Binario: "termux-keystore", Descripcion: "llaves del keystore Android (solo listar)", ValidarArgs: func(args []string) error {
			if len(args) == 1 && args[0] == "list" {
				return nil
			}
			return errors.New("termuxapi: solo list; firmar/borrar llaves no declarado")
		}},
		"nfc-escribir": {Binario: "termux-nfc", Descripcion: "escribir etiqueta NFC (freno)", Freno: true, ValidarArgs: func(args []string) error {
			if len(args) == 3 && args[0] == "-w" && args[1] == "text" {
				return textoVal(200)(args[2])
			}
			return errors.New("termuxapi: solo -w text <texto>")
		}},
		"usb-accion": {Binario: "termux-usb", Descripcion: "pedir permiso USB de un dispositivo (freno)", Freno: true, ValidarArgs: func(args []string) error {
			if len(args) == 2 && args[0] == "-r" {
				return rutaSegura(args[1])
			}
			return errors.New("termuxapi: solo -r /dev/bus/usb/...")
		}},
	}
	for k, v := range extra {
		Allowlist[k] = v
	}
}

// Info devuelve la ficha declarada de un comando.
func Info(nombre string) (Comando, bool) {
	c, ok := Allowlist[nombre]
	return c, ok
}

// Permisos lista los permisos Android distintos que el catálogo
// puede pedir, para concederlos uno a uno con conocimiento.
func Permisos() []string {
	vistos := map[string]bool{}
	var out []string
	for _, n := range Declarados() {
		p := Allowlist[n].Permiso
		if p != "" && !vistos[p] {
			vistos[p] = true
			out = append(out, p)
		}
	}
	return out
}

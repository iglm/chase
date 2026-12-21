package termuxapi

// Detección honesta del entorno: Chase puede correr en servidor,
// PC o teléfono. Las capacidades Termux:API solo existen si Chase
// corre dentro de Termux en Android y la app Termux:API está
// instalada con sus permisos. Si falta algo, se dice qué falta y
// cómo activarlo; nunca se finge la capacidad.

import (
	"context"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// EnTermux: ¿este proceso corre dentro de Termux en Android?
func EnTermux() bool {
	if os.Getenv("TERMUX_VERSION") != "" {
		return true
	}
	p := os.Getenv("PREFIX")
	return strings.Contains(p, "com.termux")
}

// BinarioDisponible: ¿el binario declarado se puede ejecutar por
// la vía vigente? Dentro de Termux, que esté en el PATH. Desde la
// APK, que el puente reporte Termux + Termux:API + permiso; el
// binario exacto lo confirma Termux al ejecutar y el error se
// declara si falta el paquete.
func BinarioDisponible(nombre string) bool {
	c, ok := Allowlist[nombre]
	if !ok {
		return false
	}
	if EnTermux() {
		_, err := exec.LookPath(c.Binario)
		return err == nil
	}
	if PuenteAPKURL() != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		return PuenteListo(ctx)
	}
	return false
}

// Estado resume qué hay y qué falta, para /termux y /status.
type Estado struct {
	EnTermux       bool
	EnAPK          bool
	Via            string
	Puente         EstadoPuente
	PuenteOK       bool
	Sistema        string
	Declarados     int
	Disponibles    int
	Faltantes      []string // binarios declarados no hallados
	Permisos       []string
	GuiaActivacion string
}

func EstadoActual() Estado {
	e := Estado{EnTermux: EnTermux(), EnAPK: EnAPK(), Via: Via(), Sistema: runtime.GOOS,
		Declarados: len(Allowlist), Permisos: Permisos()}
	if PuenteAPKURL() != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		e.Puente, e.PuenteOK = EstadoDelPuente(ctx)
		cancel()
	}
	for _, n := range Declarados() {
		if BinarioDisponible(n) {
			e.Disponibles++
		} else {
			e.Faltantes = append(e.Faltantes, n)
		}
	}
	if e.Disponibles == 0 {
		if e.EnAPK {
			e.GuiaActivacion = GuiaActivacionAPK()
		} else {
			e.GuiaActivacion = GuiaActivacion()
		}
	}
	return e
}

// GuiaActivacion: pasos exactos en el teléfono (Reno7/ColorOS
// incluido), permisos uno a uno. Es la activación que Lucas hace
// una vez; después Chase usa el teléfono en palabras ordinarias.
func GuiaActivacion() string {
	return "Para darme el teléfono completo, una sola vez en tu Android:\n" +
		"1. Instala Termux y Termux:API desde F-Droid (la misma fuente para las dos; mezclar Play Store con F-Droid rompe la firma).\n" +
		"2. En Termux: «pkg install termux-api» y deja Chase instalado ahí («/update» lo actualiza).\n" +
		"3. Ajustes > Apps > Termux:API > Permisos: concede uno a uno solo los que quieras usar (Cámara, Micrófono, Ubicación, SMS, Teléfono, Contactos, Notificaciones). Sin un permiso, esa capacidad se declara y las demás siguen.\n" +
		"4. En ColorOS/Reno7 además: Ajustes > Batería > Termux > «Permitir actividad en segundo plano» y «Inicio automático», para que Chase siga vivo con la pantalla apagada.\n" +
		"5. Abre Chase en Termux y dime «termux estado»: te confirmo qué quedó vivo y qué falta."
}

// Degradado es el mensaje honesto cuando se pide una capacidad
// que este equipo no puede ejecutar ahora.
func Degradado(nombre string) string {
	c, ok := Info(nombre)
	if !ok {
		return "Esa capacidad del teléfono no está declarada en mi catálogo Termux:API."
	}
	if EnAPK() && !Disponible() {
		return "Estoy en Chase.apk pero el puente con Termux no está activo en esta sesión.\n" + GuiaActivacionAPK()
	}
	if EnAPK() && !BinarioDisponible(nombre) {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		e, ok := EstadoDelPuente(ctx)
		cancel()
		falta := "revisar el tablero Termux de la app"
		switch {
		case ok && !e.TermuxInstalado:
			falta = "instalar Termux desde F-Droid"
		case ok && !e.TermuxAPIInstalado:
			falta = "instalar Termux:API desde F-Droid y «pkg install termux-api»"
		case ok && !e.PermisoRunCommand:
			falta = "conceder a Chase el permiso «Ejecutar comandos en el entorno de Termux»"
		}
		return "El puente APK↔Termux aún no está listo: falta " + falta + ".\n" + GuiaActivacionAPK()
	}
	if !EnTermux() && !Disponible() {
		return "Eso lo hago desde tu teléfono con Chase en Termux o desde Chase.apk cableada a Termux; aquí estoy corriendo fuera de Android y no tengo cámara, GPS ni SMS de tu equipo. " +
			"En el teléfono pídemelo igual en palabras ordinarias y lo ejecuto ahí.\n" + GuiaActivacion()
	}
	if !BinarioDisponible(nombre) {
		return "Estoy en Termux pero falta la app Termux:API o el paquete: corre «pkg install termux-api» con Termux:API instalada desde F-Droid y vuelve a pedírmelo."
	}
	msg := "No pude ejecutar «" + c.Descripcion + "» ahora."
	if c.Permiso != "" {
		msg += " Revisa el permiso «" + c.Permiso + "» en Ajustes > Apps > Termux:API > Permisos."
	}
	if c.PrimerPlano {
		msg += " Cámara y micrófono exigen Termux visible en pantalla (desde la APK, abre Termux y vuelve)."
	}
	return msg
}

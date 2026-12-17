// Package canal define el contrato de paridad entre canales
// (frente 3): la MISMA batería de conversación corre contra la
// API OpenAI-compatible, el CLI agente (JSONL) y el canal
// simulado, y cada canal debe responder lo mismo en lo que el
// contrato promete — saludo, cálculo local, hilo por sesión,
// aislamiento entre sesiones y «no sé» de memoria. Lo que cada
// canal hace distinto a propósito (auth, troceo, comandos de
// dueño, adjuntos) vive en docs/matriz-canales.md, no se finge
// idéntico aquí.
package canal

import (
	"fmt"
	"strings"
)

// Turno es un mensaje de la batería. Sesion es un sufijo: cada
// caso corre en su propia sesión base y los turnos con sufijo
// distinto prueban aislamiento dentro del mismo caso.
type Turno struct {
	Sesion     string
	Mensaje    string
	Contiene   []string
	NoContiene []string
}

// Caso es una conversación corta de la batería compartida.
type Caso struct {
	Nombre string
	Turnos []Turno
}

// Enviar es el adaptador de cada canal: manda un mensaje en una
// sesión y devuelve el texto visible de la respuesta.
type Enviar func(sesion, mensaje string) (string, error)

// Bateria es el contrato ejecutable. Todos los casos son
// deterministas a 0 tokens y sin red: la paridad se prueba en CI,
// no contra un proveedor vivo.
var Bateria = []Caso{
	{Nombre: "saludo", Turnos: []Turno{
		{Mensaje: "hola", Contiene: []string{"Chase"}},
	}},
	{Nombre: "calculo-local", Turnos: []Turno{
		{Mensaje: "convierte 2 cargas a kilos", Contiene: []string{"250"}},
		{Mensaje: "cuánto es 15 más 5", Contiene: []string{"20"}},
	}},
	{Nombre: "hilo-por-sesion", Turnos: []Turno{
		{Mensaje: "convierte 2 cargas a kilos", Contiene: []string{"250"}},
		{Mensaje: "¿de qué hablamos?", Contiene: []string{"cargas"}},
	}},
	{Nombre: "aislamiento-entre-sesiones", Turnos: []Turno{
		{Sesion: "a", Mensaje: "convierte 2 cargas a kilos", Contiene: []string{"250"}},
		{Sesion: "b", Mensaje: "¿de qué hablamos?", NoContiene: []string{"cargas", "250"}},
	}},
	{Nombre: "memoria-no-se", Turnos: []Turno{
		{Mensaje: "¿cuál es mi comida favorita según tu memoria?",
			Contiene: []string{"No sé", "no lo tengo"}},
	}},
	{Nombre: "ayuda-cero-tokens", Turnos: []Turno{
		{Mensaje: "¿qué puedes hacer?", Contiene: []string{"0 tokens"}},
	}},
}

// Ejecutar corre la batería contra un canal y devuelve los
// fallos con nombre de caso y turno; vacío = paridad cumplida.
// La sesión base lleva el nombre del canal para no cruzar hilos
// entre corridas que compartan agente.
func Ejecutar(nombreCanal string, enviar Enviar) []string {
	var fallos []string
	for _, caso := range Bateria {
		for i, turno := range caso.Turnos {
			sesion := "paridad-" + nombreCanal + "-" + caso.Nombre
			if turno.Sesion != "" {
				sesion += "-" + turno.Sesion
			}
			got, err := enviar(sesion, turno.Mensaje)
			if err != nil {
				fallos = append(fallos, fmt.Sprintf("%s turno %d: error del canal: %v",
					caso.Nombre, i+1, err))
				continue
			}
			for _, want := range turno.Contiene {
				if !strings.Contains(got, want) {
					fallos = append(fallos, fmt.Sprintf("%s turno %d: falta %q en %q",
						caso.Nombre, i+1, want, recorta(got)))
				}
			}
			for _, bad := range turno.NoContiene {
				if strings.Contains(got, bad) {
					fallos = append(fallos, fmt.Sprintf("%s turno %d: no debía contener %q en %q",
						caso.Nombre, i+1, bad, recorta(got)))
				}
			}
		}
	}
	return fallos
}

func recorta(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > 160 {
		return string(r[:160]) + "…"
	}
	return s
}

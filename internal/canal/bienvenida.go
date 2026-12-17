package canal

import "strings"

// Bienvenida es el saludo de primer contacto en WhatsApp y
// Telegram (frente P1 instaladores): DOS opciones claras y nada
// más que aprender. Es determinista, cuesta 0 tokens y el mismo
// texto en ambos canales para que la persona no reaprenda nada
// al cambiar de canal. No pide responder «1» o «2»: se escribe
// directamente lo que se quiere, en lenguaje normal.
const Bienvenida = "¡Hola! Soy Chase 🐶, tu agente liviano. Elige una de estas dos opciones y escríbeme en lenguaje normal, sin comandos que aprender:\n" +
	"1) Pregúntame algo: «¿cuánto llevo hoy?» o «convierte 2 cargas a kilos».\n" +
	"2) Pídeme una tarea: «recuérdame en 2 minutos tomar agua» o «anota que mi talla es M».\n" +
	"Lo frecuente cuesta 0 tokens."

// EsSaludo detecta el saludo que dispara la bienvenida en
// WhatsApp (Telegram usa /start): hola, menú, ayuda o start,
// solos o con signo. Un mensaje con contenido («hola, ¿cuánto
// es 2+2?») NO es saludo: va al agente como siempre, la
// bienvenida nunca se interpone a una pregunta real.
func EsSaludo(texto string) bool {
	t := strings.ToLower(strings.TrimSpace(texto))
	t = strings.Trim(t, "¡!¿?.,;: ")
	t = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u").Replace(t)
	switch t {
	case "hola", "menu", "ayuda", "start", "/start", "bienvenida", "buenas", "buenos dias", "buenas tardes", "buenas noches":
		return true
	}
	return false
}

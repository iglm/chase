package agent

import "github.com/iglm/chase/internal/session"

// cierreNoAnswer: un «no» seco cierra el tema, no abre un
// interrogatorio (Lucas, 2026-12-19: ante su «no» Chase preguntó
// «¿"No" a qué, exactamente?»). Solo exactos de cierre; un «no»
// con contenido detrás («no, mejor el otro») sigue al modelo.
func cierreNoAnswer(msg string, sess *session.Session) (Reply, bool) {
	switch normLow(msg) {
	case "no", "no gracias", "no, gracias", "nada", "asi esta bien", "así está bien",
		"dejalo asi", "déjalo así", "no quiero", "no hace falta", "ninguno", "ninguna":
		return Reply{Text: "Entendido 🐶, lo dejo así. Dime qué sigue cuando quieras.", Route: "deterministic", Origin: origenSistema}, true
	}
	return Reply{}, false
}

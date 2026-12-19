package agent

import "github.com/iglm/chase/internal/devdiag"

// deviceDiagAnswer activa el diagnóstico real del equipo donde
// Chase corre (celular en Termux primero) cuando la persona lo
// pide en lenguaje natural: «repara mi celular», «mi celular está
// lento», «no quiero comprar celular nuevo». Es local, a 0 tokens
// y sin modelo; antes estas frases se iban al modelo y volvían
// genéricas gastando tokens, como le pasó a Lucas en su Oppo.
func deviceDiagAnswer(msg string) (Reply, bool) {
	if !devdiag.Intent(msg) {
		return Reply{}, false
	}
	return Reply{Text: devdiag.Diagnose(), Route: "diagnostico-equipo"}, true
}

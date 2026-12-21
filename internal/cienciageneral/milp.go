package cienciageneral

import "fmt"

// MILP/HiGHS queda FUERA de esta oleada, declarado: la exploración lo
// marcó condicional a un plásmido Wasm firmado verificado (HiGHS MIT
// compilado a Wasm, firmado y con manifiesto), que todavía no existe en
// la casa. Sin ese plásmido no se implementa un solver MILP propio
// improvisado ni se enlaza HiGHS por cgo, porque rompería el binario sin
// cgo y la filosofía de plásmidos. Cuando el plásmido firmado exista y
// se verifique su firma, esta función es el punto de entrada a sustituir.

// ProblemaMILP describe (solo como contrato) un problema de asignación o
// mezclas: minimizar c'x sujeto a A x <= b, x >= 0, con variables
// enteras marcadas. No se resuelve en esta oleada.
type ProblemaMILP struct {
	C       []float64
	A       [][]float64
	B       []float64
	Enteras []bool
}

// ResolverMILP siempre devuelve ErrFuera con la razón declarada.
func ResolverMILP(_ ProblemaMILP) ([]float64, float64, error) {
	return nil, 0, fmt.Errorf("%w: MILP/HiGHS exige plásmido Wasm firmado verificado, aún inexistente; no se improvisa solver ni se usa cgo", ErrFuera)
}

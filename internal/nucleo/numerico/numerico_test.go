package numerico

import (
	"math"
	"testing"
)

func cerca(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestResolverMinimosEigenSVDCholesky(t *testing.T) {
	x, err := Resolver(Matriz{{2, 1}, {1, 3}}, []float64{5, 10})
	if err != nil || !cerca(x[0], 1) || !cerca(x[1], 3) {
		t.Fatal(x, err)
	}
	if _, err := Resolver(Matriz{{1, 2}, {2, 4}}, []float64{1, 2}); err == nil {
		t.Fatal("singular no detectada")
	}
	// y = 1 + 2t exacto
	beta, err := MinimosCuadrados(Matriz{{1, 0}, {1, 1}, {1, 2}, {1, 3}},
		[]float64{1, 3, 5, 7}, 0)
	if err != nil || !cerca(beta[0], 1) || !cerca(beta[1], 2) {
		t.Fatal(beta, err)
	}
	valores, vectores, err := EigenSimetrico(Matriz{{2, 1}, {1, 2}})
	if err != nil || !cerca(valores[0], 3) || !cerca(valores[1], 1) {
		t.Fatal(valores, err)
	}
	// A·v0 = 3·v0
	v := vectores[0]
	if !cerca(2*v[0]+v[1], 3*v[0]) {
		t.Fatal("vector propio", v)
	}
	sv, err := ValoresSingulares(Matriz{{3, 0}, {0, 2}})
	if err != nil || !cerca(sv[0], 3) || !cerca(sv[1], 2) {
		t.Fatal(sv, err)
	}
	l, err := Cholesky(Matriz{{4, 2}, {2, 3}})
	if err != nil {
		t.Fatal(err)
	}
	prod, _ := Multiplicar(l, Transpuesta(l))
	if !cerca(prod[0][0], 4) || !cerca(prod[1][0], 2) || !cerca(prod[1][1], 3) {
		t.Fatal(prod)
	}
	if _, err := Cholesky(Matriz{{1, 2}, {2, 1}}); err == nil {
		t.Fatal("no definida positiva no detectada")
	}
}

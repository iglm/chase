package tools

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strings"
)

func SolveQuadratic(a, b, c float64) (string, error) {
	if math.Abs(a) < 1e-14 {
		if math.Abs(b) < 1e-14 {
			return "", errors.New("no es una ecuación válida (a=0 y b=0)")
		}
		x := -c / b
		return fmt.Sprintf("Resultado — Ecuación lineal (a=0): x = %s", FormatFloatClean(x, 6)), nil
	}
	disc := b*b - 4*a*c
	vx := -b / (2 * a)
	vy := a*vx*vx + b*vx + c

	var roots string
	if disc > 1e-12 {
		r1 := (-b + math.Sqrt(disc)) / (2 * a)
		r2 := (-b - math.Sqrt(disc)) / (2 * a)
		roots = fmt.Sprintf("Dos raíces reales: x₁ = %s, x₂ = %s", FormatFloatClean(r1, 6), FormatFloatClean(r2, 6))
	} else if math.Abs(disc) <= 1e-12 {
		r := -b / (2 * a)
		roots = fmt.Sprintf("Raíz real doble: x = %s", FormatFloatClean(r, 6))
	} else {
		realPart := -b / (2 * a)
		imagPart := math.Sqrt(-disc) / (2 * a)
		roots = fmt.Sprintf("Dos raíces complejas: x₁ = %s + %si, x₂ = %s - %si",
			FormatFloatClean(realPart, 6), FormatFloatClean(math.Abs(imagPart), 6),
			FormatFloatClean(realPart, 6), FormatFloatClean(math.Abs(imagPart), 6))
	}
	return fmt.Sprintf("Resultado — %s\n• Desglose: Ecuación %gx² + %gx + %g = 0 | Discriminante (Δ) = %s | Vértice = (%s, %s)\n• Fórmula: x = (-b ± √(b² - 4ac)) / 2a",
		roots, a, b, c, FormatFloatClean(disc, 6), FormatFloatClean(vx, 6), FormatFloatClean(vy, 6)), nil
}

// SolveLinearSystem resuelve Ax = b mediante eliminación gaussiana con pivoteo parcial (soporta 2x2, 3x3 y NxN).
func SolveLinearSystem(A [][]float64, b []float64) ([]float64, error) {
	n := len(b)
	if n == 0 || len(A) != n {
		return nil, errors.New("dimensiones inválidas")
	}
	M := make([][]float64, n)
	for i := 0; i < n; i++ {
		if len(A[i]) != n {
			return nil, errors.New("la matriz debe ser cuadrada")
		}
		M[i] = make([]float64, n+1)
		copy(M[i], A[i])
		M[i][n] = b[i]
	}

	for k := 0; k < n; k++ {
		pivotRow := k
		maxVal := math.Abs(M[k][k])
		for i := k + 1; i < n; i++ {
			if math.Abs(M[i][k]) > maxVal {
				maxVal = math.Abs(M[i][k])
				pivotRow = i
			}
		}
		if maxVal < 1e-12 {
			return nil, errors.New("el sistema no tiene solución única (determinante cero: incompatible o indeterminado)")
		}
		M[k], M[pivotRow] = M[pivotRow], M[k]

		for i := k + 1; i < n; i++ {
			factor := M[i][k] / M[k][k]
			for j := k; j <= n; j++ {
				M[i][j] -= factor * M[k][j]
			}
		}
	}

	x := make([]float64, n)
	for i := n - 1; i >= 0; i-- {
		sum := M[i][n]
		for j := i + 1; j < n; j++ {
			sum -= M[i][j] * x[j]
		}
		x[i] = sum / M[i][i]
	}
	return x, nil
}

func BigFactorial(n int64) (*big.Int, error) {
	if n < 0 || n > 5000 {
		return nil, errors.New("n debe estar entre 0 y 5000")
	}
	if n == 0 {
		return big.NewInt(1), nil
	}
	return new(big.Int).MulRange(1, n), nil
}

func BigCombinations(n, k int64) (*big.Int, error) {
	if n < 0 || k < 0 || k > n {
		return nil, errors.New("se requiere 0 <= k <= n")
	}
	if n > 10000 {
		return nil, errors.New("n máximo permitido: 10000")
	}
	return new(big.Int).Binomial(n, k), nil
}

func BigGCDAndLCM(nums []int64) (*big.Int, *big.Int, error) {
	if len(nums) < 2 {
		return nil, nil, errors.New("se requieren al menos 2 enteros")
	}
	gcd := big.NewInt(0)
	lcm := big.NewInt(1)
	for _, v := range nums {
		if v == 0 {
			return nil, nil, errors.New("los valores no pueden ser cero para MCM")
		}
		bv := new(big.Int).Abs(big.NewInt(v))
		if gcd.Sign() == 0 {
			gcd.Set(bv)
			lcm.Set(bv)
		} else {
			g := new(big.Int).GCD(nil, nil, gcd, bv)
			gcd.Set(g)
			prod := new(big.Int).Mul(lcm, bv)
			g2 := new(big.Int).GCD(nil, nil, lcm, bv)
			lcm.Quo(prod, g2)
		}
	}
	return gcd, lcm, nil
}

// PrimeFactorize descompone n >= 2 en factores primos con multiplicidad.
func PrimeFactorize(n int64) ([]string, bool, error) {
	if n < 2 {
		return nil, false, errors.New("se requiere un entero >= 2")
	}
	isPrime := big.NewInt(n).ProbablyPrime(20)
	rem := n
	var factors []string
	for p := int64(2); p*p <= rem; p++ {
		exp := 0
		for rem%p == 0 {
			exp++
			rem /= p
		}
		if exp == 1 {
			factors = append(factors, fmt.Sprintf("%d", p))
		} else if exp > 1 {
			factors = append(factors, fmt.Sprintf("%d^%d", p, exp))
		}
	}
	if rem > 1 {
		factors = append(factors, fmt.Sprintf("%d", rem))
	}
	return factors, isPrime, nil
}

var reQuad = regexp.MustCompile(`(?i)([+-]?\s*\d*(?:[.,]\d+)?)\s*x\^?2\s*([+-]\s*\d*(?:[.,]\d+)?)\s*x\s*([+-]\s*\d+(?:[.,]\d+)?)\s*=\s*0`)

func parseCoeff(s string) float64 {
	clean := strings.ReplaceAll(strings.TrimSpace(s), " ", "")
	if clean == "" || clean == "+" {
		return 1
	}
	if clean == "-" {
		return -1
	}
	v, _ := ParseFlexibleNumber(clean)
	return v
}

func RunMathAdvanced(input string) (string, bool) {
	low := strings.ToLower(strings.TrimSpace(input))

	if m := reQuad.FindStringSubmatch(input); len(m) == 4 {
		a := parseCoeff(m[1])
		b := parseCoeff(m[2])
		c := parseCoeff(m[3])
		res, err := SolveQuadratic(a, b, c)
		if err != nil {
			return "Error: " + err.Error(), true
		}
		return res, true
	}

	if strings.Contains(low, "sistema lineal") || strings.Contains(low, "ecuaciones lineales") {
		nums := ExtractNumbers(input)
		var A [][]float64
		var b []float64
		switch len(nums) {
		case 6: // 2x2: a11, a12, b1, a21, a22, b2
			A = [][]float64{{nums[0], nums[1]}, {nums[3], nums[4]}}
			b = []float64{nums[2], nums[5]}
		case 12: // 3x3: 3 filas de 4 números
			A = [][]float64{
				{nums[0], nums[1], nums[2]},
				{nums[4], nums[5], nums[6]},
				{nums[8], nums[9], nums[10]},
			}
			b = []float64{nums[3], nums[7], nums[11]}
		default:
			return "Para sistema lineal indica 6 números (2×2: a1,b1,c1, a2,b2,c2) o 12 números (3×3).", true
		}
		sol, err := SolveLinearSystem(A, b)
		if err != nil {
			return "Error: " + err.Error(), true
		}
		if len(sol) == 2 {
			return fmt.Sprintf("Resultado — Sistema 2×2: x = %s, y = %s\n• Método: Eliminación gaussiana con pivoteo parcial",
				FormatFloatClean(sol[0], 6), FormatFloatClean(sol[1], 6)), true
		}
		return fmt.Sprintf("Resultado — Sistema 3×3: x = %s, y = %s, z = %s\n• Método: Eliminación gaussiana con pivoteo parcial",
			FormatFloatClean(sol[0], 6), FormatFloatClean(sol[1], 6), FormatFloatClean(sol[2], 6)), true
	}

	if strings.Contains(low, "factorial") {
		nums := ExtractNumbers(input)
		if len(nums) < 1 {
			return "Indica un entero n (ejemplo: factorial de 25).", true
		}
		n := int64(math.Round(nums[0]))
		f, err := BigFactorial(n)
		if err != nil {
			return "Error: " + err.Error(), true
		}
		return fmt.Sprintf("Resultado — %d! = %s\n• Precisión exacta arbitraria (math/big)", n, f.String()), true
	}

	if strings.Contains(low, "combinaciones") || strings.Contains(low, "permutaciones") {
		nums := ExtractNumbers(input)
		if len(nums) < 2 {
			return "Indica n y k (ejemplo: combinaciones de 52 en 5).", true
		}
		n, k := int64(nums[0]), int64(nums[1])
		comb, err := BigCombinations(n, k)
		if err != nil {
			return "Error: " + err.Error(), true
		}
		if strings.Contains(low, "permutaciones") {
			factK := new(big.Int).MulRange(1, k)
			perm := new(big.Int).Mul(comb, factK)
			return fmt.Sprintf("Resultado — Permutaciones P(%d, %d) = %s\n• Fórmula: n! / (n-k)!", n, k, perm.String()), true
		}
		return fmt.Sprintf("Resultado — Combinaciones C(%d, %d) = %s\n• Fórmula: n! / [k!·(n-k)!]", n, k, comb.String()), true
	}

	if strings.Contains(low, "factoriza") || strings.Contains(low, "es primo") {
		nums := ExtractNumbers(input)
		if len(nums) < 1 {
			return "Indica un entero >= 2 (ejemplo: factoriza 360).", true
		}
		n := int64(math.Round(nums[0]))
		factors, isPrime, err := PrimeFactorize(n)
		if err != nil {
			return "Error: " + err.Error(), true
		}
		return fmt.Sprintf("Resultado — Análisis de %d: primo = %v | Factorización = %s",
			n, isPrime, strings.Join(factors, " × ")), true
	}

	if strings.Contains(low, "mcd") || strings.Contains(low, "mcm") || strings.Contains(low, "máximo común divisor") {
		nums := ExtractNumbers(input)
		if len(nums) < 2 {
			return "Indica al menos dos números enteros (ejemplo: mcd y mcm de 48, 180 y 240).", true
		}
		ints := make([]int64, len(nums))
		for i, v := range nums {
			ints[i] = int64(math.Round(v))
		}
		gcd, lcm, err := BigGCDAndLCM(ints)
		if err != nil {
			return "Error: " + err.Error(), true
		}
		return fmt.Sprintf("Resultado para %v:\n• Máximo Común Divisor (MCD): %s\n• Mínimo Común Múltiplo (MCM): %s",
			ints, gcd.String(), lcm.String()), true
	}

	return "", false
}

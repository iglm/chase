// Package onnxpuerta es la puerta de plásmido para modelos ONNX:
// verifica un modelo contra un manifiesto firmado (hash, tamaño, lista
// blanca de operadores, sin datos externos, límites de nodos/elementos)
// antes de que cualquier motor (tract/candle/Wasm) lo toque, y ejecuta
// un subconjunto diminuto y acotado de operadores para modelos pequeños
// de prueba de cualquier dominio (documentos, fraude tabular,
// embeddings, imagen): MatMul, Gemm, Add, Relu, Sigmoid, Tanh, Softmax,
// Transpose,
// Identity) sobre tensores float32.
//
// Fuera declarado: inferencia general ONNX (convoluciones, atención,
// cuantización) es del plásmido Wasm firmado, no de este paquete; la
// verificación criptográfica de la firma la hace el anfitrión con la
// llave pública de la casa, aquí se exige su presencia y el hash exacto.
// Solo biblioteca estándar: el parser protobuf es propio y mínimo.
package onnxpuerta

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"sort"
)

// Tensor float32 denso.
type Tensor struct {
	Forma []int
	Datos []float32
}

func (t Tensor) Elementos() int {
	n := 1
	for _, d := range t.Forma {
		n *= d
	}
	return n
}

// Nodo del grafo.
type Nodo struct {
	Op       string
	Entradas []string
	Salidas  []string
	Attrs    map[string]float64 // atributos escalares float/int
	AttrsInt map[string][]int64
}

// Modelo parseado (solo lo que la puerta necesita).
type Modelo struct {
	VersionIR     int64
	Opsets        map[string]int64
	Nodos         []Nodo
	Iniciales     map[string]Tensor
	Entradas      []string
	Salidas       []string
	DatosExternos bool // algún tensor referencia archivo externo
}

// Manifiesto del plásmido: lo que la casa firmó.
type Manifiesto struct {
	SHA256        string
	Firma         string // firma del manifiesto; verificarla es del anfitrión
	MaxBytes      int
	MaxNodos      int
	MaxElementos  int // por tensor
	OpsPermitidos []string
	ExigirFirma   bool
}

// Informe de la puerta.
type Informe struct {
	Aprobado bool
	Motivos  []string
	Ops      []string // operadores presentes, ordenados
	Nodos    int
	SHA256   string
}

// ---- parser protobuf mínimo (wire format) ----

type campo struct {
	numero int
	tipo   int // 0 varint, 1 64bit, 2 len, 5 32bit
	varint uint64
	bytes  []byte
}

func leerVarint(b []byte, pos *int) (uint64, error) {
	var v uint64
	var despl uint
	for {
		if *pos >= len(b) {
			return 0, errors.New("onnxpuerta: protobuf truncado")
		}
		c := b[*pos]
		*pos++
		v |= uint64(c&0x7f) << despl
		if c&0x80 == 0 {
			return v, nil
		}
		despl += 7
		if despl > 63 {
			return 0, errors.New("onnxpuerta: varint demasiado largo")
		}
	}
}

func parsearCampos(b []byte) ([]campo, error) {
	var campos []campo
	pos := 0
	for pos < len(b) {
		clave, err := leerVarint(b, &pos)
		if err != nil {
			return nil, err
		}
		c := campo{numero: int(clave >> 3), tipo: int(clave & 7)}
		switch c.tipo {
		case 0:
			v, err := leerVarint(b, &pos)
			if err != nil {
				return nil, err
			}
			c.varint = v
		case 1:
			if pos+8 > len(b) {
				return nil, errors.New("onnxpuerta: protobuf truncado (64bit)")
			}
			c.bytes = b[pos : pos+8]
			pos += 8
		case 2:
			l, err := leerVarint(b, &pos)
			if err != nil {
				return nil, err
			}
			if pos+int(l) > len(b) {
				return nil, errors.New("onnxpuerta: protobuf truncado (len)")
			}
			c.bytes = b[pos : pos+int(l)]
			pos += int(l)
		case 5:
			if pos+4 > len(b) {
				return nil, errors.New("onnxpuerta: protobuf truncado (32bit)")
			}
			c.bytes = b[pos : pos+4]
			pos += 4
		default:
			return nil, fmt.Errorf("onnxpuerta: wire type %d no soportado", c.tipo)
		}
		campos = append(campos, c)
	}
	return campos, nil
}

func varintsEmpaquetados(b []byte) ([]uint64, error) {
	var salida []uint64
	pos := 0
	for pos < len(b) {
		v, err := leerVarint(b, &pos)
		if err != nil {
			return nil, err
		}
		salida = append(salida, v)
	}
	return salida, nil
}

// Parsear lee un ModelProto ONNX (subconjunto necesario para la puerta).
func Parsear(datos []byte) (Modelo, error) {
	var m Modelo
	m.Opsets = map[string]int64{}
	m.Iniciales = map[string]Tensor{}
	campos, err := parsearCampos(datos)
	if err != nil {
		return m, err
	}
	for _, c := range campos {
		switch c.numero {
		case 1: // ir_version
			m.VersionIR = int64(c.varint)
		case 7: // graph
			if err := parsearGrafo(c.bytes, &m); err != nil {
				return m, err
			}
		case 8: // opset_import
			sub, err := parsearCampos(c.bytes)
			if err != nil {
				return m, err
			}
			dominio := ""
			var version int64
			for _, s := range sub {
				if s.numero == 1 {
					dominio = string(s.bytes)
				}
				if s.numero == 2 {
					version = int64(s.varint)
				}
			}
			m.Opsets[dominio] = version
		}
	}
	if len(m.Nodos) == 0 {
		return m, errors.New("onnxpuerta: modelo sin nodos (¿no es ONNX?)")
	}
	return m, nil
}

func parsearGrafo(b []byte, m *Modelo) error {
	campos, err := parsearCampos(b)
	if err != nil {
		return err
	}
	for _, c := range campos {
		switch c.numero {
		case 1: // node
			nodo, err := parsearNodo(c.bytes)
			if err != nil {
				return err
			}
			m.Nodos = append(m.Nodos, nodo)
		case 5: // initializer
			nombre, tensor, externo, err := parsearTensor(c.bytes)
			if err != nil {
				return err
			}
			if externo {
				m.DatosExternos = true
			}
			m.Iniciales[nombre] = tensor
		case 11: // input (ValueInfoProto: name=1)
			sub, err := parsearCampos(c.bytes)
			if err != nil {
				return err
			}
			for _, s := range sub {
				if s.numero == 1 {
					m.Entradas = append(m.Entradas, string(s.bytes))
				}
			}
		case 12: // output
			sub, err := parsearCampos(c.bytes)
			if err != nil {
				return err
			}
			for _, s := range sub {
				if s.numero == 1 {
					m.Salidas = append(m.Salidas, string(s.bytes))
				}
			}
		}
	}
	return nil
}

func parsearNodo(b []byte) (Nodo, error) {
	n := Nodo{Attrs: map[string]float64{}, AttrsInt: map[string][]int64{}}
	campos, err := parsearCampos(b)
	if err != nil {
		return n, err
	}
	for _, c := range campos {
		switch c.numero {
		case 1:
			n.Entradas = append(n.Entradas, string(c.bytes))
		case 2:
			n.Salidas = append(n.Salidas, string(c.bytes))
		case 4:
			n.Op = string(c.bytes)
		case 5: // attribute
			sub, err := parsearCampos(c.bytes)
			if err != nil {
				return n, err
			}
			nombre := ""
			for _, s := range sub {
				switch s.numero {
				case 1:
					nombre = string(s.bytes)
				case 2: // f (fixed32)
					if len(s.bytes) == 4 {
						n.Attrs[nombre] = float64(math.Float32frombits(binary.LittleEndian.Uint32(s.bytes)))
					}
				case 3: // i (varint)
					n.Attrs[nombre] = float64(int64(s.varint))
				case 7: // ints empaquetados
					vals, err := varintsEmpaquetados(s.bytes)
					if err == nil {
						lista := make([]int64, len(vals))
						for i, v := range vals {
							lista[i] = int64(v)
						}
						n.AttrsInt[nombre] = lista
					}
				}
			}
		}
	}
	return n, nil
}

// TensorProto: dims=1 (empaquetado), data_type=2, float_data=4, name=8,
// raw_data=9, external_data=13, data_location=14.
func parsearTensor(b []byte) (string, Tensor, bool, error) {
	var t Tensor
	nombre := ""
	externo := false
	tipoDato := int64(1) // float por defecto
	var crudo []byte
	campos, err := parsearCampos(b)
	if err != nil {
		return "", t, false, err
	}
	for _, c := range campos {
		switch c.numero {
		case 1:
			if c.tipo == 2 {
				vals, err := varintsEmpaquetados(c.bytes)
				if err != nil {
					return "", t, false, err
				}
				for _, v := range vals {
					t.Forma = append(t.Forma, int(int64(v)))
				}
			} else {
				t.Forma = append(t.Forma, int(int64(c.varint)))
			}
		case 2:
			tipoDato = int64(c.varint)
		case 4: // float_data: empaquetado fixed32 o suelto
			if c.tipo == 2 {
				for i := 0; i+4 <= len(c.bytes); i += 4 {
					t.Datos = append(t.Datos, math.Float32frombits(binary.LittleEndian.Uint32(c.bytes[i:])))
				}
			} else if len(c.bytes) == 4 {
				t.Datos = append(t.Datos, math.Float32frombits(binary.LittleEndian.Uint32(c.bytes)))
			}
		case 8:
			nombre = string(c.bytes)
		case 9:
			crudo = c.bytes
		case 13, 14:
			externo = true
		}
	}
	if len(crudo) > 0 {
		if tipoDato != 1 {
			return nombre, t, externo, fmt.Errorf("onnxpuerta: tensor %q con data_type %d no float32; fuera del subconjunto", nombre, tipoDato)
		}
		t.Datos = nil
		for i := 0; i+4 <= len(crudo); i += 4 {
			t.Datos = append(t.Datos, math.Float32frombits(binary.LittleEndian.Uint32(crudo[i:])))
		}
	}
	if len(t.Forma) == 0 {
		t.Forma = []int{len(t.Datos)}
	}
	return nombre, t, externo, nil
}

// Verificar aplica la compuerta del manifiesto. No ejecuta nada.
func Verificar(datos []byte, man Manifiesto) Informe {
	suma := sha256.Sum256(datos)
	inf := Informe{SHA256: hex.EncodeToString(suma[:])}
	if man.MaxBytes > 0 && len(datos) > man.MaxBytes {
		inf.Motivos = append(inf.Motivos, fmt.Sprintf("tamaño %d > máximo %d", len(datos), man.MaxBytes))
	}
	if man.SHA256 == "" {
		inf.Motivos = append(inf.Motivos, "manifiesto sin SHA256: nada entra sin hash firmado")
	} else if man.SHA256 != inf.SHA256 {
		inf.Motivos = append(inf.Motivos, "SHA256 no coincide con el manifiesto firmado")
	}
	if man.ExigirFirma && man.Firma == "" {
		inf.Motivos = append(inf.Motivos, "manifiesto sin firma")
	}
	m, err := Parsear(datos)
	if err != nil {
		inf.Motivos = append(inf.Motivos, "no parsea como ONNX: "+err.Error())
		return inf
	}
	inf.Nodos = len(m.Nodos)
	if man.MaxNodos > 0 && len(m.Nodos) > man.MaxNodos {
		inf.Motivos = append(inf.Motivos, fmt.Sprintf("nodos %d > máximo %d", len(m.Nodos), man.MaxNodos))
	}
	if m.DatosExternos {
		inf.Motivos = append(inf.Motivos, "el modelo referencia datos externos: prohibido en plásmido")
	}
	permitidos := map[string]bool{}
	for _, op := range man.OpsPermitidos {
		permitidos[op] = true
	}
	presentes := map[string]bool{}
	for _, n := range m.Nodos {
		presentes[n.Op] = true
		if len(man.OpsPermitidos) > 0 && !permitidos[n.Op] {
			inf.Motivos = append(inf.Motivos, fmt.Sprintf("operador no permitido: %s", n.Op))
		}
	}
	for op := range presentes {
		inf.Ops = append(inf.Ops, op)
	}
	sort.Strings(inf.Ops)
	if man.MaxElementos > 0 {
		for nombre, t := range m.Iniciales {
			if t.Elementos() > man.MaxElementos {
				inf.Motivos = append(inf.Motivos, fmt.Sprintf("tensor %q con %d elementos > máximo %d", nombre, t.Elementos(), man.MaxElementos))
			}
		}
	}
	inf.Aprobado = len(inf.Motivos) == 0
	return inf
}

// ---- intérprete diminuto acotado ----

const maxElementosEjecucion = 1_000_000

// Ejecutar corre el subconjunto soportado. Falla cerrado ante cualquier
// operador fuera del subconjunto: eso lo hace el plásmido, no esto.
func Ejecutar(datos []byte, entradas map[string]Tensor) (map[string]Tensor, error) {
	m, err := Parsear(datos)
	if err != nil {
		return nil, err
	}
	if m.DatosExternos {
		return nil, errors.New("onnxpuerta: datos externos prohibidos")
	}
	valores := map[string]Tensor{}
	for nombre, t := range m.Iniciales {
		valores[nombre] = t
	}
	for nombre, t := range entradas {
		if t.Elementos() > maxElementosEjecucion {
			return nil, fmt.Errorf("onnxpuerta: entrada %q supera %d elementos", nombre, maxElementosEjecucion)
		}
		valores[nombre] = t
	}
	for _, nodo := range m.Nodos {
		salida, err := ejecutarNodo(nodo, valores)
		if err != nil {
			return nil, err
		}
		if len(nodo.Salidas) == 0 {
			return nil, fmt.Errorf("onnxpuerta: nodo %s sin salida", nodo.Op)
		}
		valores[nodo.Salidas[0]] = salida
	}
	resultado := map[string]Tensor{}
	for _, nombre := range m.Salidas {
		t, ok := valores[nombre]
		if !ok {
			return nil, fmt.Errorf("onnxpuerta: salida %q no producida", nombre)
		}
		resultado[nombre] = t
	}
	if len(resultado) == 0 && len(m.Nodos) > 0 {
		ultimo := m.Nodos[len(m.Nodos)-1]
		resultado[ultimo.Salidas[0]] = valores[ultimo.Salidas[0]]
	}
	return resultado, nil
}

func ejecutarNodo(n Nodo, valores map[string]Tensor) (Tensor, error) {
	obtener := func(i int) (Tensor, error) {
		if i >= len(n.Entradas) {
			return Tensor{}, fmt.Errorf("onnxpuerta: nodo %s sin entrada %d", n.Op, i)
		}
		t, ok := valores[n.Entradas[i]]
		if !ok {
			return Tensor{}, fmt.Errorf("onnxpuerta: tensor %q no disponible", n.Entradas[i])
		}
		return t, nil
	}
	switch n.Op {
	case "Identity":
		return obtener(0)
	case "Relu", "Sigmoid", "Tanh":
		a, err := obtener(0)
		if err != nil {
			return Tensor{}, err
		}
		salida := Tensor{Forma: append([]int(nil), a.Forma...), Datos: make([]float32, len(a.Datos))}
		for i, v := range a.Datos {
			switch n.Op {
			case "Relu":
				salida.Datos[i] = float32(math.Max(0, float64(v)))
			case "Sigmoid":
				salida.Datos[i] = float32(1 / (1 + math.Exp(-float64(v))))
			case "Tanh":
				salida.Datos[i] = float32(math.Tanh(float64(v)))
			}
		}
		return salida, nil
	case "Softmax":
		a, err := obtener(0)
		if err != nil {
			return Tensor{}, err
		}
		if len(a.Forma) != 2 {
			return Tensor{}, errors.New("onnxpuerta: Softmax acotado a 2D")
		}
		filas, cols := a.Forma[0], a.Forma[1]
		salida := Tensor{Forma: append([]int(nil), a.Forma...), Datos: make([]float32, len(a.Datos))}
		for f := 0; f < filas; f++ {
			max := float64(a.Datos[f*cols])
			for c := 1; c < cols; c++ {
				max = math.Max(max, float64(a.Datos[f*cols+c]))
			}
			suma := 0.0
			for c := 0; c < cols; c++ {
				salida.Datos[f*cols+c] = float32(math.Exp(float64(a.Datos[f*cols+c]) - max))
				suma += float64(salida.Datos[f*cols+c])
			}
			for c := 0; c < cols; c++ {
				salida.Datos[f*cols+c] /= float32(suma)
			}
		}
		return salida, nil
	case "Add":
		a, err := obtener(0)
		if err != nil {
			return Tensor{}, err
		}
		b, err := obtener(1)
		if err != nil {
			return Tensor{}, err
		}
		return sumarBroadcast(a, b)
	case "MatMul":
		a, err := obtener(0)
		if err != nil {
			return Tensor{}, err
		}
		b, err := obtener(1)
		if err != nil {
			return Tensor{}, err
		}
		return matMul(a, b)
	case "Gemm":
		a, err := obtener(0)
		if err != nil {
			return Tensor{}, err
		}
		b, err := obtener(1)
		if err != nil {
			return Tensor{}, err
		}
		if n.Attrs["transA"] != 0 || n.Attrs["transB"] != 0 {
			return Tensor{}, errors.New("onnxpuerta: Gemm con transposición fuera del subconjunto")
		}
		prod, err := matMul(a, b)
		if err != nil {
			return Tensor{}, err
		}
		alpha := float32(1)
		if v, ok := n.Attrs["alpha"]; ok {
			alpha = float32(v)
		}
		for i := range prod.Datos {
			prod.Datos[i] *= alpha
		}
		if len(n.Entradas) > 2 {
			c, err := obtener(2)
			if err != nil {
				return Tensor{}, err
			}
			beta := float32(1)
			if v, ok := n.Attrs["beta"]; ok {
				beta = float32(v)
			}
			for i := range c.Datos {
				c.Datos[i] *= beta
			}
			return sumarBroadcast(prod, c)
		}
		return prod, nil
	case "Transpose":
		a, err := obtener(0)
		if err != nil {
			return Tensor{}, err
		}
		if len(a.Forma) != 2 {
			return Tensor{}, errors.New("onnxpuerta: Transpose acotado a 2D")
		}
		filas, cols := a.Forma[0], a.Forma[1]
		salida := Tensor{Forma: []int{cols, filas}, Datos: make([]float32, len(a.Datos))}
		for f := 0; f < filas; f++ {
			for c := 0; c < cols; c++ {
				salida.Datos[c*filas+f] = a.Datos[f*cols+c]
			}
		}
		return salida, nil
	default:
		return Tensor{}, fmt.Errorf("onnxpuerta: operador %s fuera del subconjunto acotado; corresponde al plásmido Wasm firmado", n.Op)
	}
}

func matMul(a, b Tensor) (Tensor, error) {
	if len(a.Forma) != 2 || len(b.Forma) != 2 {
		return Tensor{}, errors.New("onnxpuerta: MatMul acotado a 2D")
	}
	filas, k := a.Forma[0], a.Forma[1]
	k2, cols := b.Forma[0], b.Forma[1]
	if k != k2 {
		return Tensor{}, fmt.Errorf("onnxpuerta: MatMul incompatible %v x %v", a.Forma, b.Forma)
	}
	if filas*cols > maxElementosEjecucion {
		return Tensor{}, errors.New("onnxpuerta: resultado supera el límite de elementos")
	}
	salida := Tensor{Forma: []int{filas, cols}, Datos: make([]float32, filas*cols)}
	for i := 0; i < filas; i++ {
		for kk := 0; kk < k; kk++ {
			av := a.Datos[i*k+kk]
			for j := 0; j < cols; j++ {
				salida.Datos[i*cols+j] += av * b.Datos[kk*cols+j]
			}
		}
	}
	return salida, nil
}

// sumarBroadcast soporta misma forma, vector fila [cols] o escalar [1].
func sumarBroadcast(a, b Tensor) (Tensor, error) {
	salida := Tensor{Forma: append([]int(nil), a.Forma...), Datos: append([]float32(nil), a.Datos...)}
	switch {
	case len(b.Datos) == len(a.Datos):
		for i := range salida.Datos {
			salida.Datos[i] += b.Datos[i]
		}
	case len(b.Datos) == 1:
		for i := range salida.Datos {
			salida.Datos[i] += b.Datos[0]
		}
	case len(a.Forma) == 2 && len(b.Datos) == a.Forma[1]:
		for i := range salida.Datos {
			salida.Datos[i] += b.Datos[i%a.Forma[1]]
		}
	default:
		return Tensor{}, fmt.Errorf("onnxpuerta: Add con formas %v y %v fuera del broadcast acotado", a.Forma, b.Forma)
	}
	return salida, nil
}

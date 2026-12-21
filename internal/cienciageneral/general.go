package cienciageneral

// Nombres generales de dominio: la oleada 6 es estadística y ciencia
// general para cualquier dominio (salud, educación, industria, ambiente,
// negocios, investigación social y también agricultura, que es un
// dominio de aplicación más, no el límite). Las funciones nacieron con
// algunos nombres de su primer ejemplo de uso (el campo); estos alias
// dan el nombre general sin romper la API existente.

// DisenoBloquesCompletosAlAzar es el nombre general de DisenoDBCA
// (diseño en bloques completos al azar: ensayos clínicos por centro,
// pruebas de producto por lote, experimentos de laboratorio por tanda).
func DisenoBloquesCompletosAlAzar(tratamientos []string, bloques int, semilla int64, serieBloque bool) (*Diseno, error) {
	return DisenoDBCA(tratamientos, bloques, semilla, serieBloque)
}

// DisenoCompletamenteAlAzar es el nombre general de DisenoDCA.
func DisenoCompletamenteAlAzar(tratamientos []string, repeticiones, columnas int, semilla int64) (*Diseno, error) {
	return DisenoDCA(tratamientos, repeticiones, columnas, semilla)
}

// DisenoFactorialBloques es el nombre general de DisenoFactorialDBCA.
func DisenoFactorialBloques(factores []Factor, bloques int, semilla int64) (*Diseno, error) {
	return DisenoFactorialDBCA(factores, bloques, semilla)
}

// RegistroExperimentalCSV es el nombre general de LibroCampoCSV: la hoja
// de registro de cada unidad experimental, en cualquier dominio.
func (d *Diseno) RegistroExperimentalCSV() string { return d.LibroCampoCSV() }

// AreaBajoCurvaProgreso es el nombre general de AUDPC: área bajo una
// curva de progreso en el tiempo (severidad, síntomas, adopción,
// desgaste, aprendizaje), por trapecios.
func AreaBajoCurvaProgreso(tiempos, valores []float64) (float64, error) {
	return AUDPC(tiempos, valores)
}

// AreaBajoCurvaProgresoRelativa es el nombre general de AUDPCRelativo.
func AreaBajoCurvaProgresoRelativa(tiempos, valores []float64, valorMaximo float64) (float64, error) {
	return AUDPCRelativo(tiempos, valores, valorMaximo)
}

// EstabilidadGenotipoAmbiente es el nombre general de AMMI para tablas
// de interacción unidad x contexto en cualquier dominio (variedad x
// localidad, producto x mercado, tratamiento x centro).
func EstabilidadUnidadContexto(tabla [][]float64) (*ResultadoAMMI, error) {
	return AMMI(tabla)
}

package regresion

type Caso struct{ Nombre, Entrada, Esperado string }

func Casos() []Caso {
	return []Caso{
		{"no soportado", "x.bin", "rechazo inmediato, filita vacía"},
		{"pdf escaneado", "informe.pdf sin texto", "va a OCR o se declara, nunca «ya lo leí»"},
		{"factura jpg", "factura.jpg", "OCR total 8.469,12 a 0 tokens"},
		{"sin OCR", "foto.jpg sin plásmido", "declara en preflight, no encola"},
		{"reenvío", "mismo archivo dos veces", "segunda devuelve resultado, no reprocesa"},
		{"mezcla", "pdf+excel+bin+jpg", "cada uno estado final o rechazo"},
		{"pregunta rápida", "17*24+5 en medio", "413 sin esperar la filita"},
		{"misión pegada", "análisis que no termina", "latido 45s, plazo 10min, declara y sigue"},
		{"cancelar corriendo", "cancela la misión", "para lo que corre y lo declara"},
		{"excel grande", "1.000.000 filas", "total exacto, sucias reportadas"},
		{"precio colombiano", "2.100 kg x 9.500", "19.950.000 pesos"},
		{"doi inventado", "10.5281/zenodo.99999999", "no consta, sin inventar cita"},
		{"trm", "TRM hoy", "fuente oficial con fecha o fallo cerrado"},
		{"gpx segmentos", "salto de 1 km", "444,8 m sin contar el salto"},
		{"kml hueco", "polígono con hueco", "36.948 m2 = 3,6948 ha"},
	}
}

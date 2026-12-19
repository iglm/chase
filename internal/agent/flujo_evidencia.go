package agent

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/iglm/chase/internal/flujoevidencia"
)

// flujoEvidenciaAnswer ejecuta la estructura general de flujo de
// documentos (cosecha 2026-12-19): bandeja local o texto pegado,
// extracción con fuente, clasificación, diferencias, faltantes,
// vencimientos, totales con evidencia y Excel con fórmulas.
// Genérico para cualquier dominio; no es contabilidad ni presenta
// nada ante terceros. La consulta puede ser una ruta local o
// documentos separados por ---DOCUMENTO---; si empieza por
// «excel:» además guarda el .xlsx en ~/Chase y devuelve la ruta.
func flujoEvidenciaAnswer(consulta string) (string, bool) {
	consulta = strings.TrimSpace(consulta)
	quiereExcel := false
	if strings.HasPrefix(strings.ToLower(consulta), "excel:") {
		quiereExcel = true
		consulta = strings.TrimSpace(consulta[len("excel:"):])
	}
	var docs []flujoevidencia.Documento
	if strings.Contains(consulta, "---DOCUMENTO---") || strings.Contains(consulta, "\n") {
		docs = flujoevidencia.SepararTexto(consulta)
	} else {
		leidos, err := flujoevidencia.LeerCarpeta(consulta)
		if err != nil {
			return "", false
		}
		docs = leidos
	}
	if len(docs) == 0 {
		return "", false
	}
	res := flujoevidencia.Procesar(docs, time.Now())
	salida := res.Explicar()
	if quiereExcel {
		data, err := res.Excel()
		if err != nil {
			return salida + "\nEl Excel no se pudo generar: " + err.Error(), true
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return salida, true
		}
		dir := filepath.Join(home, "Chase")
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return salida, true
		}
		sum := sha256.Sum256(data)
		ruta := filepath.Join(dir, "flujo-evidencia-"+hex.EncodeToString(sum[:4])+".xlsx")
		if err := os.WriteFile(ruta, data, 0o600); err == nil {
			salida += "\nExcel con fórmulas vivas guardado en " + ruta + "\n"
		}
	}
	return salida, true
}

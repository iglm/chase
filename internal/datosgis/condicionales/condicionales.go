// Package condicionales: puertas declaradas de la oleada 8.
// DuckDB, Bleve, PROJ, GDAL/GEOS, ruteo, Pandoc, FFmpeg, LibreOffice,
// video QA y accesibilidad por voz NO entran al núcleo: motor fuera, en
// servidor/desktop, y solo con activo verificado (hash + firma + no
// revocado). Sin activo verificado, la respuesta es el error declarado,
// nunca una simulación que finja el motor.
package condicionales

import (
	"crypto/ed25519"
	"errors"
	"fmt"

	"github.com/iglm/chase/internal/datosgis/plasmidos"
)

type Puerta struct {
	Capacidad string
	Motor     string
	Destino   string // servidor | desktop
	Razon     string
}

func Puertas() []Puerta {
	return []Puerta{
		{"SQL analítico sobre Parquet grande", "DuckDB", "servidor/desktop", "C++ pesado; nunca cgo en el núcleo"},
		{"Búsqueda facetas/geo/vector", "Bleve", "desktop/servidor", "índice pesado; BM25 propio cubre el núcleo"},
		{"MAGNA-SIRGAS/UTM riguroso", "PROJ", "wasm/desktop", "datum riguroso exige motor probado"},
		{"GIS serio 100 formatos/overlay", "GDAL/GEOS", "servidor", "XL; QGIS/servidor, no Termux"},
		{"Ruteo offline entre fincas", "Valhalla/OSRM", "servidor", "XL; grafos viales pesados"},
		{"Markdown a DOCX/EPUB/LaTeX con CSL", "Pandoc", "desktop/servidor", "Haskell GPL como subproceso declarado"},
		{"Audio/video completo", "FFmpeg", "desktop/servidor", "LGPL/GPL según build; subproceso declarado"},
		{"DOCX/XLSX/PPTX de terceros", "LibreOffice headless", "servidor", "fidelidad de formato exige el motor real"},
		{"Video/cursos QA audiovisual", "FFmpeg+voz", "servidor/desktop", "subprocesos declarados con compuertas"},
		{"Accesibilidad y localización por voz", "voz TTS/STT", "desktop/servidor", "audio/subtítulos con motor de voz declarado"},
	}
}

var ErrMotorFuera = errors.New("motor condicional fuera del núcleo: puerta declarada, sin activo verificado")

// Autorizar verifica el activo firmado del motor; si pasa, el llamador puede
// lanzar el subproceso en su destino. Este paquete no ejecuta motores.
func Autorizar(p Puerta, contrato plasmidos.Contrato, activo []byte, publica ed25519.PublicKey, revocados map[string]bool) error {
	if contrato.Nombre == "" || len(activo) == 0 {
		return fmt.Errorf("%w: %s (%s) en %s — %s", ErrMotorFuera, p.Capacidad, p.Motor, p.Destino, p.Razon)
	}
	if err := plasmidos.Verificar(contrato, activo, publica, revocados); err != nil {
		return fmt.Errorf("%w: %v", ErrMotorFuera, err)
	}
	return nil
}

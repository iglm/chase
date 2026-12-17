package desktopbackend

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Manifiesto es el estado de una carpeta: ruta relativa -> sha256 (D30).
type Manifiesto map[string]string

// ManifiestoDeCarpeta hashea todos los archivos de una carpeta (streaming).
func ManifiestoDeCarpeta(raiz string) (Manifiesto, error) {
	m := Manifiesto{}
	err := filepath.WalkDir(raiz, func(ruta string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		f, err := os.Open(ruta)
		if err != nil {
			return err
		}
		h := sha256.New()
		_, err = io.Copy(h, f)
		f.Close()
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(raiz, ruta)
		m[rel] = hex.EncodeToString(h.Sum(nil))
		return nil
	})
	return m, err
}

// AccionSync es una acción del plan de sincronización local (D30).
type AccionSync struct {
	Tipo string `json:"tipo"` // copiar-a-remoto, copiar-a-local, conflicto, borrar-remoto, borrar-local
	Ruta string `json:"ruta"`
}

// PlanSync compara local y remoto contra la base común de la última
// sincronización. Si ambos cambiaron el mismo archivo desde la base, es
// conflicto visible: nunca se pisa una versión en silencio (D30).
func PlanSync(base, local, remoto Manifiesto) []AccionSync {
	rutas := map[string]bool{}
	for r := range base {
		rutas[r] = true
	}
	for r := range local {
		rutas[r] = true
	}
	for r := range remoto {
		rutas[r] = true
	}
	var acciones []AccionSync
	for r := range rutas {
		b, l, rem := base[r], local[r], remoto[r]
		cambioLocal, cambioRemoto := l != b, rem != b
		switch {
		case !cambioLocal && !cambioRemoto:
		case cambioLocal && cambioRemoto:
			if l != rem {
				acciones = append(acciones, AccionSync{"conflicto", r})
			}
		case cambioLocal:
			if l == "" {
				acciones = append(acciones, AccionSync{"borrar-remoto", r})
			} else {
				acciones = append(acciones, AccionSync{"copiar-a-remoto", r})
			}
		case cambioRemoto:
			if rem == "" {
				acciones = append(acciones, AccionSync{"borrar-local", r})
			} else {
				acciones = append(acciones, AccionSync{"copiar-a-local", r})
			}
		}
	}
	sort.Slice(acciones, func(i, j int) bool { return acciones[i].Ruta < acciones[j].Ruta })
	return acciones
}

// Conflictos filtra las acciones de conflicto para mostrarlas en la UI.
func Conflictos(acciones []AccionSync) []AccionSync {
	var out []AccionSync
	for _, a := range acciones {
		if a.Tipo == "conflicto" {
			out = append(out, a)
		}
	}
	return out
}

// AplicarSync ejecuta el plan entre dos carpetas (red local montada o USB).
// En conflicto conserva ambas versiones: la remota entra como
// «nombre.conflicto-<equipo>» junto a la local (prueba D30).
func AplicarSync(acciones []AccionSync, dirLocal, dirRemoto, equipoRemoto string) error {
	copiar := func(desde, hasta string) error {
		if err := os.MkdirAll(filepath.Dir(hasta), 0o755); err != nil {
			return err
		}
		in, err := os.Open(desde)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.Create(hasta)
		if err != nil {
			return err
		}
		defer out.Close()
		_, err = io.Copy(out, in)
		return err
	}
	for _, a := range acciones {
		local := filepath.Join(dirLocal, a.Ruta)
		remoto := filepath.Join(dirRemoto, a.Ruta)
		var err error
		switch a.Tipo {
		case "copiar-a-remoto":
			err = copiar(local, remoto)
		case "copiar-a-local":
			err = copiar(remoto, local)
		case "borrar-remoto":
			err = os.Remove(remoto)
		case "borrar-local":
			err = os.Remove(local)
		case "conflicto":
			ext := filepath.Ext(local)
			copia := strings.TrimSuffix(local, ext) + fmt.Sprintf(".conflicto-%s", equipoRemoto) + ext
			err = copiar(remoto, copia)
		default:
			err = fmt.Errorf("acción desconocida: %s", a.Tipo)
		}
		if err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

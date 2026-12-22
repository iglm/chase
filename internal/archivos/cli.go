package archivos

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
)

// Uso es la ayuda corta del subcomando chase archivos.
const Uso = "uso: chase archivos listar <carpeta> [desde] [limite] | previa <archivo> [bytes] | archivo <zip|tar|tar.gz> | buscar <raiz> <texto> | copiar <origen> <destino> [--mover] [--sobrescribir] | cuarentena <archivo> <dir-cuarentena> | restaurar <ruta-en-cuarentena>"

// Run ejecuta el subcomando y devuelve JSON legible para humanos y
// verificadores. Las operaciones que escriben exigen subcomando
// explicito; listar/previa/archivo/buscar son solo lectura.
func Run(ctx context.Context, args []string) (string, error) {
	if len(args) == 0 {
		return Uso, nil
	}
	enc := func(v any) (string, error) {
		b, err := json.MarshalIndent(v, "", "  ")
		return string(b), err
	}
	switch strings.ToLower(args[0]) {
	case "listar", "list", "ls":
		if len(args) < 2 {
			return "", fmt.Errorf("%s", Uso)
		}
		desde, limite := 0, 500
		if len(args) > 2 {
			desde, _ = strconv.Atoi(args[2])
		}
		if len(args) > 3 {
			limite, _ = strconv.Atoi(args[3])
		}
		p, err := Listar(ctx, args[1], desde, limite)
		if err != nil {
			return "", err
		}
		return enc(p)
	case "previa", "preview":
		if len(args) < 2 {
			return "", fmt.Errorf("%s", Uso)
		}
		max := 8192
		if len(args) > 2 {
			max, _ = strconv.Atoi(args[2])
		}
		p, err := VistaPrevia(args[1], max)
		if err != nil {
			return "", err
		}
		return enc(p)
	case "archivo", "archive":
		if len(args) < 2 {
			return "", fmt.Errorf("%s", Uso)
		}
		entradas, err := ListarArchivo(args[1])
		if err != nil {
			return "", err
		}
		return enc(entradas)
	case "buscar", "search":
		if len(args) < 3 {
			return "", fmt.Errorf("%s", Uso)
		}
		res, err := BuscarPorNombre(ctx, args[1], strings.Join(args[2:], " "), 200)
		if err != nil {
			return "", err
		}
		return enc(res)
	case "copiar", "copy", "mover", "move":
		if len(args) < 3 {
			return "", fmt.Errorf("%s", Uso)
		}
		mover := args[0] == "mover" || args[0] == "move"
		sobrescribir := false
		for _, a := range args[3:] {
			if a == "--mover" {
				mover = true
			}
			if a == "--sobrescribir" {
				sobrescribir = true
			}
		}
		plan, err := PlanearCopia(args[1], args[2], mover)
		if err != nil {
			return "", err
		}
		rec, err := AplicarCopia(ctx, plan, sobrescribir)
		if err != nil {
			return "", err
		}
		return enc(rec)
	case "cuarentena", "quarantine":
		if len(args) < 3 {
			return "", fmt.Errorf("%s", Uso)
		}
		rec, err := Cuarentena(args[1], args[2])
		if err != nil {
			return "", err
		}
		return enc(rec)
	case "restaurar", "restore":
		if len(args) < 2 {
			return "", fmt.Errorf("%s", Uso)
		}
		rec, err := Restaurar(filepath.Clean(args[1]))
		if err != nil {
			return "", err
		}
		return enc(rec)
	default:
		return "", fmt.Errorf("%s", Uso)
	}
}

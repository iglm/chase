package main

import (
	"fmt"
	"github.com/iglm/chase/internal/chase"
	"os"
	"path/filepath"
)

func main() {
	dir := os.Getenv("CHASE_DIR")
	if dir == "" {
		casa, _ := os.UserHomeDir()
		dir = filepath.Join(casa, ".chase")
	}
	salida, err := chase.Nuevo(dir).Ejecutar(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "Chase:", err)
		os.Exit(1)
	}
	fmt.Println(salida)
}

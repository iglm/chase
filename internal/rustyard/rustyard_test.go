package rustyard

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// binarioFalso crea un ejecutable falso que anota cada llamada
// en un archivo contador y responde según el subcomando.
func binarioFalso(t *testing.T) (bin, contador string) {
	t.Helper()
	dir := t.TempDir()
	contador = filepath.Join(dir, "llamadas.txt")
	bin = filepath.Join(dir, "rustyard")
	script := "#!/bin/sh\n" +
		"echo \"$@\" >> \"" + contador + "\"\n" +
		"case \"$1\" in\n" +
		"  search) echo \"ripgrep: alternativa Rust a grep, drop-in\" ;;\n" +
		"  compare) echo \"zed vs helix: tabla de caracteristicas\" ;;\n" +
		"  install) echo \"instalado $2 (checksum verificado)\" ;;\n" +
		"  *) echo \"uso\" ;;\n" +
		"esac\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin, contador
}

func llamadas(t *testing.T, contador string) []string {
	t.Helper()
	data, err := os.ReadFile(contador)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.FieldsFunc(strings.TrimSpace(string(data)), func(r rune) bool { return r == '\n' })
}

func TestBuscarSinConfirmacionNoInstala(t *testing.T) {
	bin, contador := binarioFalso(t)
	c := &Cliente{Bin: bin, SinEfectos: true}
	out, err := c.Buscar(context.Background(), "grep")
	if err != nil || !strings.Contains(out, "ripgrep") {
		t.Fatalf("buscar: out=%q err=%v", out, err)
	}
	out, err = c.Comparar(context.Background(), "zed", "helix")
	if err != nil || !strings.Contains(out, "zed vs helix") {
		t.Fatalf("comparar: out=%q err=%v", out, err)
	}
	for _, l := range llamadas(t, contador) {
		if strings.HasPrefix(l, "install") {
			t.Fatalf("buscar/comparar instaló algo: %v", llamadas(t, contador))
		}
	}
}

func TestInstalarSinFraseExactaNoCorre(t *testing.T) {
	bin, contador := binarioFalso(t)
	c := &Cliente{Bin: bin, SinEfectos: true}
	for _, frase := range []string{
		"", "sí", "instala ripgrep", "confirmo instalar helix con rustyard",
		"confirmo instalar ripgrep", "por favor confirmo instalar ripgrep con rustyard gracias",
	} {
		if _, err := c.Instalar(context.Background(), "ripgrep", frase); err == nil {
			t.Errorf("frase %q no debería instalar", frase)
		}
	}
	if n := len(llamadas(t, contador)); n != 0 {
		t.Fatalf("sin frase exacta corrió la CLI %d veces: %v", n, llamadas(t, contador))
	}
}

func TestInstalarConFraseCorreUnaVez(t *testing.T) {
	bin, contador := binarioFalso(t)
	c := &Cliente{Bin: bin, SinEfectos: true}
	out, err := c.Instalar(context.Background(), "ripgrep", "Confirmo instalar ripgrep con rustyard.")
	if err != nil || !strings.Contains(out, "instalado ripgrep") {
		t.Fatalf("instalar con frase: out=%q err=%v", out, err)
	}
	ls := llamadas(t, contador)
	if len(ls) != 1 || ls[0] != "install ripgrep" {
		t.Fatalf("debió correr una sola vez install ripgrep: %v", ls)
	}
}

func TestInstalarConRegistroDeEfectos(t *testing.T) {
	bin, contador := binarioFalso(t)
	dir := t.TempDir()
	t.Setenv("CHASE_EFECTOS_DIR", dir)
	c := &Cliente{Bin: bin}
	out, err := c.Instalar(context.Background(), "eza", FraseConfirmacion("eza"))
	if err != nil || !strings.Contains(out, "instalado eza") {
		t.Fatalf("instalar con WAL: out=%q err=%v", out, err)
	}
	if ls := llamadas(t, contador); len(ls) != 1 {
		t.Fatalf("llamadas: %v", ls)
	}
	// El WAL de efectos quedó asentado en disco.
	entradas, _ := filepath.Glob(filepath.Join(dir, "*"))
	if len(entradas) == 0 {
		t.Fatalf("el registro de efectos no asentó nada en %s", dir)
	}
}

func TestCLIAusenteMensajeHumano(t *testing.T) {
	c := &Cliente{Bin: filepath.Join(t.TempDir(), "rustyard-que-no-existe"), SinEfectos: true}
	if _, ok := c.Ruta(); ok {
		t.Fatal("no debería encontrar la CLI")
	}
	estado := c.Estado()
	for _, esperado := range []string{"no está instalado", "rustyard.store/install.sh", "frase exacta"} {
		if !strings.Contains(estado, esperado) {
			t.Errorf("mensaje humano sin %q: %s", esperado, estado)
		}
	}
	if _, err := c.Buscar(context.Background(), "grep"); err == nil {
		t.Error("buscar sin CLI debería explicar, no inventar")
	}
	if _, err := c.Instalar(context.Background(), "ripgrep", FraseConfirmacion("ripgrep")); err == nil {
		t.Error("instalar sin CLI debería explicar, no fingir")
	}
}

func TestNombresInvalidos(t *testing.T) {
	bin, contador := binarioFalso(t)
	c := &Cliente{Bin: bin, SinEfectos: true}
	for _, app := range []string{"../etc", "a b", "a;rm", "-rf", ""} {
		if _, err := c.Instalar(context.Background(), app, FraseConfirmacion(app)); err == nil {
			t.Errorf("app %q debería rechazarse", app)
		}
	}
	if n := len(llamadas(t, contador)); n != 0 {
		t.Fatalf("corrió con nombres inválidos: %v", llamadas(t, contador))
	}
}

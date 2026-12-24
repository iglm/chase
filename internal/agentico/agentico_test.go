package agentico

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func registroPrueba(contador *atomic.Int32) *Registro {
	return NuevoRegistro(
		Herramienta{Nombre: "calcular", Reintentable: true, Ejecutar: func(ctx context.Context, args map[string]any) (string, error) {
			contador.Add(1)
			return "resultado 250 kilos", nil
		}},
		Herramienta{Nombre: "buscar_memoria", Reintentable: true, Ejecutar: func(ctx context.Context, args map[string]any) (string, error) {
			return "nota encontrada", nil
		}},
		Herramienta{Nombre: "escribir_archivo", Consecuente: true, Ejecutar: func(ctx context.Context, args map[string]any) (string, error) {
			return "escrito", nil
		}},
		Herramienta{Nombre: "inestable", Reintentable: true, Ejecutar: func(ctx context.Context, args map[string]any) (string, error) {
			if contador.Add(1) < 3 {
				return "", errors.New("falla temporal")
			}
			return "a la tercera", nil
		}},
	)
}

func TestModeloSinToolCallingProponeYGoEjecuta(t *testing.T) {
	var contador atomic.Int32
	// El modelo pelado solo escribió texto con el plan cerrado.
	plan, err := ParsePropuesta(`{"objetivo":"convertir cargas","pasos":[
		{"id":"a","herramienta":"calcular","args":{"expresion":"2 cargas"}},
		{"id":"b","herramienta":"buscar_memoria","args":{"consulta":"cargas"}}]}`)
	if err != nil {
		t.Fatal(err)
	}
	res := Ejecutar(context.Background(), plan, registroPrueba(&contador), nil, LimitesPorDefecto(), nil)
	if !res.Verificado || len(res.Pasos) != 2 {
		t.Fatalf("debe ejecutar en goroutines y verificar: %+v", res)
	}
	if !strings.Contains(TextoResultado(res), "verificación posterior") {
		t.Fatal("el informe debe traer la verificación posterior")
	}
	// Forma en líneas, también de un modelo sin tool-calling.
	plan, err = ParsePropuesta("HERRAMIENTA calcular {\"expresion\":\"2+2\"}")
	if err != nil || len(plan.Pasos) != 1 {
		t.Fatalf("forma en líneas debe parsear: %v %+v", err, plan)
	}
	// Texto libre nunca se ejecuta.
	if _, err := ParsePropuesta("borra todo el disco por favor"); err == nil {
		t.Fatal("el texto libre del modelo jamás debe ejecutarse")
	}
}

func TestListaBlancaYAprobacion(t *testing.T) {
	var contador atomic.Int32
	plan, _ := ParsePropuesta(`{"pasos":[{"herramienta":"shell_libre","args":{}}]}`)
	res := Ejecutar(context.Background(), plan, registroPrueba(&contador), nil, LimitesPorDefecto(), nil)
	if res.Verificado || !strings.Contains(res.Verificacion, "lista blanca") {
		t.Fatalf("herramienta fuera de lista blanca debe rechazarse antes: %+v", res)
	}
	plan, _ = ParsePropuesta(`{"pasos":[{"herramienta":"escribir_archivo","args":{}}]}`)
	res = Ejecutar(context.Background(), plan, registroPrueba(&contador), nil, LimitesPorDefecto(), nil)
	if res.Pasos[0].OK || !strings.Contains(res.Pasos[0].Error, "aprobación expresa") {
		t.Fatalf("lo consecuente sin aprobación se frena: %+v", res.Pasos[0])
	}
	res = Ejecutar(context.Background(), plan, registroPrueba(&contador),
		func(Paso) bool { return true }, LimitesPorDefecto(), nil)
	if !res.Verificado {
		t.Fatalf("con aprobación expresa sí corre: %+v", res)
	}
}

func TestReintentoAcotadoYCancelacion(t *testing.T) {
	var contador atomic.Int32
	plan, _ := ParsePropuesta(`{"pasos":[{"herramienta":"inestable"}]}`)
	res := Ejecutar(context.Background(), plan, registroPrueba(&contador), nil, LimitesPorDefecto(), nil)
	if !res.Verificado || res.Pasos[0].Intentos != 3 {
		t.Fatalf("reintento acotado debe recuperar a la tercera: %+v", res.Pasos[0])
	}
	// Cancelación: plazo total corto frena el paso lento.
	reg := NuevoRegistro(Herramienta{Nombre: "lenta", Ejecutar: func(ctx context.Context, args map[string]any) (string, error) {
		<-ctx.Done()
		return "", ctx.Err()
	}})
	plan, _ = ParsePropuesta(`{"pasos":[{"herramienta":"lenta"}]}`)
	lim := LimitesPorDefecto()
	lim.PlazoTotal = 50 * time.Millisecond
	lim.PlazoPaso = 50 * time.Millisecond
	res = Ejecutar(context.Background(), plan, reg, nil, lim, nil)
	if res.Verificado || res.Pasos[0].OK {
		t.Fatalf("el plazo debe cancelar de verdad: %+v", res)
	}
	// Dependencia fallida frena al dependiente con motivo.
	plan, _ = ParsePropuesta(`{"pasos":[{"id":"a","herramienta":"escribir_archivo"},{"id":"b","herramienta":"calcular","depende_de":["a"]}]}`)
	res = Ejecutar(context.Background(), plan, registroPrueba(&contador), nil, LimitesPorDefecto(), nil)
	if res.Pasos[1].OK || !strings.Contains(res.Pasos[1].Error, "dependencia") {
		t.Fatalf("el dependiente debe frenarse declarado: %+v", res.Pasos[1])
	}
}

func TestScriptsAutorizadosEnAlcance(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "nota.txt"), []byte("hola finca\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	lim := LimitesPorDefecto()
	// Sin aprobación no corre nada.
	if _, err := EjecutarScript(context.Background(), Script{Tipo: "shell", Comando: "cat nota.txt", AlcanceDir: dir}, lim); err == nil {
		t.Fatal("script sin aprobación debe frenarse")
	}
	salida, err := EjecutarScript(context.Background(), Script{Tipo: "shell", Comando: "cat nota.txt", AlcanceDir: dir, Aprobado: true}, lim)
	if err != nil || !strings.Contains(salida, "hola finca") {
		t.Fatalf("shell de lista blanca en alcance debe correr: %q %v", salida, err)
	}
	// Metacaracteres y escape de alcance: frenados.
	for _, comando := range []string{"cat nota.txt; rm -rf /", "cat /etc/passwd", "rm nota.txt", "cat ../fuera.txt"} {
		if _, err := EjecutarScript(context.Background(), Script{Tipo: "shell", Comando: comando, AlcanceDir: dir, Aprobado: true}, lim); err == nil {
			t.Fatalf("comando peligroso debe frenarse: %s", comando)
		}
	}
	// Script Go aprobado dentro del alcance. Plazo amplio: compilar
	// con GOCACHE frío bajo la suite completa en equipos de 1-2
	// núcleos supera los 30 s por defecto (falso rojo M-393); lo que
	// se prueba es la autorización y el alcance, no la velocidad.
	lim.PlazoPaso = 3 * time.Minute
	salida, err = EjecutarScript(context.Background(), Script{Tipo: "go", AlcanceDir: dir, Aprobado: true,
		Codigo: "package main\nimport \"fmt\"\nfunc main(){ fmt.Println(\"script go autorizado\") }\n"}, lim)
	if err != nil || !strings.Contains(salida, "script go autorizado") {
		t.Fatalf("script Go aprobado debe correr: %q %v", salida, err)
	}
}

// C5+A4 (auditoría Gemini 2026-12-23, M-393): un enlace simbólico
// dentro del alcance que apunta fuera no se puede leer, una bandera
// con ruta embebida se frena, y la salida se acota durante la
// ejecución, no después de cargarla entera en RAM.
func TestShellEscapeSymlinkBanderaYSalidaAcotada(t *testing.T) {
	dir := t.TempDir()
	fuera := t.TempDir()
	if err := os.WriteFile(filepath.Join(fuera, "secreto.txt"), []byte("fuera\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(fuera, "secreto.txt"), filepath.Join(dir, "enlace.txt")); err != nil {
		t.Skipf("sin enlaces simbólicos en este equipo: %v", err)
	}
	lim := LimitesPorDefecto()
	for _, comando := range []string{
		"cat enlace.txt",
		"wc --files0-from=" + filepath.Join(fuera, "secreto.txt"),
		"cat -",
	} {
		if salida, err := EjecutarScript(context.Background(), Script{Tipo: "shell", Comando: comando, AlcanceDir: dir, Aprobado: true}, lim); err == nil {
			t.Fatalf("escape debe frenarse: %s -> %q", comando, salida)
		}
	}
	// limitedBuffer descarta el exceso al vuelo y lo declara.
	b := nuevoLimitedBuffer(10)
	if n, err := b.Write([]byte(strings.Repeat("x", 100000))); err != nil || n != 100000 {
		t.Fatalf("Write debe aceptar y descartar el exceso: n=%d err=%v", n, err)
	}
	if len(b.String()) > 200 || !strings.Contains(b.String(), "recortada") {
		t.Fatalf("salida no acotada o sin declarar recorte: %d bytes", len(b.String()))
	}
}

// B1 (M-398): el script Go aprobado corre con GOTOOLCHAIN=local
// (nunca descarga otra versión de Go por la red) y GOPROXY=off.
func TestScriptGoToolchainLocal(t *testing.T) {
	dir := t.TempDir()
	lim := LimitesPorDefecto()
	lim.PlazoPaso = 3 * time.Minute
	salida, err := EjecutarScript(context.Background(), Script{Tipo: "go", AlcanceDir: dir, Aprobado: true,
		Codigo: "package main\nimport (\"fmt\"; \"os\")\nfunc main(){ fmt.Println(os.Getenv(\"GOTOOLCHAIN\"), os.Getenv(\"GOPROXY\"), os.Getenv(\"GOWORK\")) }\n"}, lim)
	if err != nil {
		t.Skipf("sin compilador Go utilizable en este equipo: %v", err)
	}
	if !strings.Contains(salida, "local off off") {
		t.Fatalf("entorno del script Go no acotado: %q", salida)
	}
}

package main

// chase modelo — elección de fuente de modelo (Lucas,
// 2026-12-23, M-386): automático según el equipo, Hugging Face
// con licencia a la vista antes de descargar, Ollama o
// llama.cpp si ya corren, API pegando la clave, determinista
// sin modelo, y la capa agéntica en Go para modelos sin
// tool-calling. La misma elección vive en el chat y en Chase
// Desktop; ChaseOS la lee con chase doctor --json.

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/iglm/chase/internal/agentico"
	"github.com/iglm/chase/internal/envfile"
	"github.com/iglm/chase/internal/fuentemodelo"
	"github.com/iglm/chase/internal/localmodel"
	"github.com/iglm/chase/internal/setup"
	"github.com/iglm/chase/internal/tools"
)

const ayudaModelo = `Chase modelo — escoge de dónde sale tu modelo, o deja que Chase decida según tu equipo:
  chase modelo fuentes                     todas las fuentes explicadas
  chase modelo automatico [--si]           detecta RAM, núcleos, arquitectura y GPU, recomienda y, si confirmas, lo deja listo
  chase modelo huggingface <usuario/repo> [archivo.gguf] [--descargar] [--confirmo-licencia]
                                           muestra la licencia antes de descargar; sin token obligatorio, descarga reanudable y verificada
  chase modelo ollama                      usa Ollama si ya corre; si no, guía oficial sin obligarte a instalarlo
  chase modelo llamacpp                    usa tu llama-server si corre, o el motor propio de Chase con el GGUF probado
  chase modelo api                         asistente guiado para pegar tu clave API
  chase modelo determinista                sin modelo: solo herramientas locales en Go a cero tokens
  chase modelo runtime                     motores locales detectados y guía verificada si no hay ninguno
  chase modelo agentico [propuesta-json]   capa agéntica en Go para modelos sin tool-calling: el modelo propone texto y Chase ejecuta con lista blanca, aprobación y verificación
En el chat vale en palabras normales: «fuentes de modelo», «modelo automático», «usa Ollama», «capa agéntica».`

func dirModelos() string {
	if dir := os.Getenv("CHASE_LOCAL_MODEL_DIR"); dir != "" {
		return dir
	}
	if pd := envfile.PortableConfigPath(); pd != "" {
		return filepath.Join(filepath.Dir(filepath.Dir(pd)), "modelos")
	}
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, ".chase", "modelos")
	}
	return "modelos"
}

func confirmar(pregunta string) bool {
	fmt.Print(pregunta + " [s/N]: ")
	linea, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	switch strings.ToLower(strings.TrimSpace(linea)) {
	case "s", "si", "sí", "y", "yes":
		return true
	}
	return false
}

func runModelo(args []string) error {
	if len(args) == 0 {
		fmt.Println(ayudaModelo)
		fmt.Println()
		fmt.Println(fuentemodelo.TextoFuentes())
		return nil
	}
	si := false
	var resto []string
	for _, a := range args[1:] {
		if a == "--si" || a == "--yes" || a == "-y" {
			si = true
			continue
		}
		resto = append(resto, a)
	}
	switch strings.ToLower(args[0]) {
	case "ayuda", "help", "--help", "-h":
		fmt.Println(ayudaModelo)
		return nil
	case "fuentes", "fuente":
		fmt.Println(fuentemodelo.TextoFuentes())
		return nil
	case "runtime", "runtimes", "motores":
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		fmt.Println(fuentemodelo.TextoRuntimes(fuentemodelo.DetectarRuntimes(ctx)))
		return nil
	case "automatico", "automático", "auto":
		return runModeloAutomatico(si)
	case "huggingface", "hugging-face", "hf":
		return runModeloHF(resto, si)
	case "ollama":
		return runMotorLocal("ollama", si)
	case "llamacpp", "llama.cpp", "llama-cpp":
		return runMotorLocal("llamacpp", si)
	case "api":
		_, err := setup.Run(setup.Config{ReadSecret: readSecret})
		return err
	case "determinista", "sin-modelo":
		if err := mergeChaseEnv([]string{"CHASE_MODEL_SOURCE=determinista"}); err != nil {
			return err
		}
		fmt.Println("Listo: fuente determinista declarada en tu configuración. Chase trabaja con sus herramientas locales en Go a cero tokens, sin descargas, sin clave y sin internet; tu modelo configurado queda guardado por si vuelves a escogerlo con «chase modelo fuentes».")
		return nil
	case "agentico", "agéntico":
		return runAgentico(resto)
	default:
		return fmt.Errorf("fuente de modelo no reconocida %q; ejecuta «chase modelo ayuda» para ver las opciones", args[0])
	}
}

func runModeloAutomatico(si bool) error {
	h := localmodel.Detect()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	corriendo := localmodel.Probe(ctx, nil)
	cancel()
	apiOK := os.Getenv("OPENROUTER_API_KEY") != "" || os.Getenv("CHASE_API_KEY") != ""
	dec := fuentemodelo.PlanAutomatico(h, corriendo, apiOK)
	fmt.Println("Modo automático de fuente de modelo.")
	fmt.Println(dec.Explicacion)
	fmt.Println("Siguiente paso:", dec.Siguiente)
	if !si && !confirmar("¿Lo dejo así?") {
		fmt.Println("Sin cambios. Si prefieres escoger tú, ejecuta «chase modelo fuentes».")
		return nil
	}
	switch dec.Fuente {
	case "ollama", "llamacpp", "lmstudio", "jan", "gpt4all", "localai", "vllm":
		return runMotorLocal(dec.Fuente, true)
	case "huggingface":
		// Ruta probada existente: descarga el GGUF recomendado
		// y el motor propio, los prueba y persiste la fuente.
		if err := runLocalModel([]string{"--si"}); err != nil {
			return err
		}
		return mergeChaseEnv([]string{"CHASE_MODEL_SOURCE=automatico-huggingface"})
	case "api":
		if apiOK {
			fmt.Println("Sigues con tu API actual; nada que descargar ni cambiar.")
			return mergeChaseEnv([]string{"CHASE_MODEL_SOURCE=automatico-api"})
		}
		_, err := setup.Run(setup.Config{ReadSecret: readSecret})
		return err
	}
	return nil
}

func runMotorLocal(id string, si bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	for _, e := range localmodel.Probe(ctx, nil) {
		if e.ID == id {
			if err := mergeChaseEnv(append(e.EnvLines(), "CHASE_MODEL_SOURCE="+id)); err != nil {
				return err
			}
			fmt.Printf("Listo: detecté %s corriendo en %s y Chase quedó apuntando a ese motor, sin descargar nada y sin internet. Simplemente ejecuta: chase\n", e.Name, e.BaseURL)
			return nil
		}
	}
	for _, r := range fuentemodelo.DetectarRuntimes(ctx) {
		if r.ID == id {
			fmt.Printf("%s todavía no está corriendo en este equipo (%s).\n%s\n", r.Nombre, r.Detalle, r.Guia)
			break
		}
	}
	if id == "llamacpp" {
		fmt.Println("La salida sin instalar nada es el motor propio de Chase con el modelo probado de Hugging Face para tu RAM.")
		if si || confirmar("¿Descargo el modelo recomendado y el motor propio?") {
			if err := runLocalModel([]string{"--si"}); err != nil {
				return err
			}
			return mergeChaseEnv([]string{"CHASE_MODEL_SOURCE=llamacpp"})
		}
		return nil
	}
	fmt.Println("Sin cambios. Si quieres modelo local ya sin instalar Ollama, ejecuta «chase modelo automatico» y te recomiendo el GGUF probado de Hugging Face para tu RAM.")
	return nil
}

func runModeloHF(args []string, si bool) error {
	descargar, confirmoLicencia := false, si
	var pos []string
	for _, a := range args {
		switch a {
		case "--descargar", "--download":
			descargar = true
		case "--confirmo-licencia":
			confirmoLicencia = true
		default:
			pos = append(pos, a)
		}
	}
	if len(pos) == 0 {
		fmt.Println(localmodel.Describe(localmodel.Detect(), os.Getenv("CHASE_LANG")))
		fmt.Println("Para un repo concreto: chase modelo huggingface <usuario/repo> [archivo.gguf] [--descargar]. Te muestro la licencia antes de bajar nada y no necesitas token para repos públicos.")
		return nil
	}
	repo, archivo := pos[0], ""
	if len(pos) > 1 {
		archivo = pos[1]
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	m, err := fuentemodelo.ConsultarHF(ctx, nil, "", repo, archivo)
	cancel()
	if err != nil {
		return err
	}
	// La licencia se muestra siempre antes de cualquier descarga.
	fmt.Println(m.TextoLicencia())
	if archivo == "" {
		if len(m.Archivos) == 0 {
			fmt.Println("Ese repo no publica archivos GGUF, así que el motor local no lo puede correr tal cual; busca la versión «-GGUF» del mismo modelo.")
			return nil
		}
		fmt.Println("Archivos GGUF que publica, del más liviano al más pesado:")
		for _, ar := range m.Archivos {
			huella := ""
			if ar.SHA256 != "" {
				huella = ", huella SHA-256 declarada"
			}
			fmt.Printf("• %s (%.0f MB%s)\n", ar.Nombre, float64(ar.Bytes)/1e6, huella)
		}
		fmt.Printf("Escoge uno que quepa en tu RAM: chase modelo huggingface %s <archivo.gguf> --descargar\n", repo)
		return nil
	}
	if !descargar {
		fmt.Printf("Sin descargar nada todavía. Para bajarlo con esa licencia: chase modelo huggingface %s %s --descargar\n", repo, archivo)
		return nil
	}
	if !confirmoLicencia && !confirmar("¿Confirmas la licencia mostrada y descargo el modelo?") {
		fmt.Println("Sin descargar nada: la licencia manda y tu confirmación también.")
		return nil
	}
	dir := dirModelos()
	ultimo := int64(-1)
	dlCtx, stopDL := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopDL()
	dst, err := fuentemodelo.DescargarHF(dlCtx, nil, m, dir, func(hecho, total int64) {
		if total > 0 {
			pct := hecho * 100 / total
			if pct/10 != ultimo/10 {
				ultimo = pct
				fmt.Printf("\r  %d%%", pct)
			}
		}
	})
	if err != nil {
		return err
	}
	fmt.Println("\nDescargado y verificado según lo que la fuente declara. Preparando el motor local propio (una sola vez, verificado)…")
	bin, err := localmodel.EnsureEngine(dir, nil)
	if err != nil {
		return err
	}
	eng, err := localmodel.StartEngine(bin, dst)
	if err != nil {
		return err
	}
	eng.Stop()
	if err := mergeChaseEnv(append(fuentemodelo.EnvLinesHF(m, dst), "CHASE_API_BASE=")); err != nil {
		return err
	}
	fmt.Printf("Listo y probado: %s quedó descargado de Hugging Face con licencia %s y Chase lo corre con su motor local propio, sin internet ni costo por uso. Simplemente ejecuta: chase\n", m.Escogido.Nombre, m.Licencia)
	return nil
}

func runAgentico(args []string) error {
	fmt.Println(agentico.Descripcion())
	propuesta := strings.TrimSpace(strings.Join(args, " "))
	confirmoScript := false
	alcance := ""
	var limpio []string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--confirmo-script":
			confirmoScript = true
		case "--alcance":
			if i+1 < len(args) {
				alcance = args[i+1]
				i++
			}
		default:
			limpio = append(limpio, args[i])
		}
	}
	propuesta = strings.TrimSpace(strings.Join(limpio, " "))
	if propuesta == "" {
		fmt.Println("Pruébala con una propuesta en texto, como la que escribiría un modelo pelado sin tool-calling:")
		fmt.Println(`  chase modelo agentico '{"objetivo":"convertir","pasos":[{"herramienta":"calcular","args":{"expresion":"2 cargas a kilos"}}]}'`)
		fmt.Println("Herramientas de esta superficie: calcular, estado_equipo, script_shell y script_go (los scripts exigen --confirmo-script y --alcance <carpeta>). En el chat, «plan agentico: {...}» corre sobre el catálogo cerrado completo de Chase.")
		return nil
	}
	plan, err := agentico.ParsePropuesta(propuesta)
	if err != nil {
		return err
	}
	reg := agentico.NuevoRegistro(
		agentico.Herramienta{Nombre: "calcular", Reintentable: true,
			Ejecutar: func(ctx context.Context, args map[string]any) (string, error) {
				expr, _ := args["expresion"].(string)
				if expr == "" {
					expr, _ = args["consulta"].(string)
				}
				out, ok := tools.TryIn(expr, envfile.DefaultCerebro())
				if !ok {
					return "", fmt.Errorf("expresión no calculable por las herramientas locales: %q", expr)
				}
				return out, nil
			}},
		agentico.Herramienta{Nombre: "estado_equipo", Reintentable: true,
			Ejecutar: func(ctx context.Context, args map[string]any) (string, error) {
				h := localmodel.Detect()
				dec := fuentemodelo.PlanAutomatico(h, localmodel.Probe(ctx, nil), false)
				return dec.Explicacion, nil
			}},
		agentico.Herramienta{Nombre: "script_shell", Consecuente: true,
			Ejecutar: func(ctx context.Context, args map[string]any) (string, error) {
				comando, _ := args["comando"].(string)
				return agentico.EjecutarScript(ctx, agentico.Script{
					Tipo: "shell", Comando: comando, AlcanceDir: alcance,
					Aprobado: confirmoScript}, agentico.LimitesPorDefecto())
			}},
		agentico.Herramienta{Nombre: "script_go", Consecuente: true,
			Ejecutar: func(ctx context.Context, args map[string]any) (string, error) {
				codigo, _ := args["codigo"].(string)
				return agentico.EjecutarScript(ctx, agentico.Script{
					Tipo: "go", Codigo: codigo, AlcanceDir: alcance,
					Aprobado: confirmoScript}, agentico.LimitesPorDefecto())
			}},
	)
	aprobar := func(paso agentico.Paso) bool { return confirmoScript }
	agCtx, stopAg := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopAg()
	res := agentico.Ejecutar(agCtx, plan, reg, aprobar, agentico.LimitesPorDefecto(), nil)
	fmt.Println(agentico.TextoResultado(res))
	if !res.Verificado {
		return fmt.Errorf("la verificación posterior no quedó verde; revisa el motivo de cada paso")
	}
	return nil
}

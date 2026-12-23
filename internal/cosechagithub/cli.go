package cosechagithub

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const Ayuda = `Chase cosecha — cosecha GitHub P0/P1 segura (M-386), todo local y a cero tokens:
  chase cosecha doctor                 autoprueba completa en texto
  chase doctor --json                  autoprueba en JSON (contrato ChaseOS y vitrina)
  chase cosecha memoria buscar <texto> busca en la memoria local con BM25
  chase cosecha memoria agregar <titulo> | <texto>
  chase cosecha memoria exportar       memoria completa en Markdown
  chase cosecha mcp catalogo           catálogo MCP seguro de ejemplo con licencias
  chase cosecha presupuesto <topeCOP> <costoCOP>
  chase cosecha navegador <url> <leer|captura|pdf>   valida un plan aprobado (no navega solo)
  chase cosecha modelo-local           detecta Ollama/LocalAI opcionales sin instalar nada
  chase cosecha formulario             muestra el formulario de terminal de ejemplo
  chase cosecha automatizacion         ejemplo declarativo reanudable
  chase cosecha panel [127.0.0.1:8091] panel local ligero en loopback
  chase cosecha latest <vX.Y> <asset...>  manifiesto latest.json para la vitrina
  chase cosecha vigilar <carpeta>      vigila una carpeta autorizada (Ctrl+C para salir)
  chase cosecha snapshot <origen> <destino>  versionado con manifiesto de hashes
La configuración compartida vive en CHASE_COSECHA_DIR (o ~/.chase/cosecha);
Chase Desktop expone lo mismo en /api/cosecha/doctor.`

func almacen() (*Almacen, error) {
	return AbrirAlmacen(filepath.Join(Dir(), "memoria.jsonl"))
}

// Run ejecuta `chase cosecha …`.
func Run(args []string) (string, error) {
	if len(args) == 0 {
		return Ayuda, nil
	}
	switch args[0] {
	case "ayuda", "help", "--help", "-h":
		return Ayuda, nil
	case "doctor":
		inf := Doctor()
		var sb strings.Builder
		fmt.Fprintf(&sb, "Chase %s en %s/%s — autoprueba de la cosecha GitHub: %v\n", inf.Version, inf.GOOS, inf.GOARCH, map[bool]string{true: "todo verde", false: "hay fallos"}[inf.OK])
		for _, c := range inf.Chequeos {
			estado := "bien"
			if !c.OK {
				estado = "FALLO"
			}
			fmt.Fprintf(&sb, "- %s: %s (%s)\n", c.Nombre, estado, c.Detalle)
		}
		if !inf.OK {
			return sb.String(), fmt.Errorf("la autoprueba encontró fallos; revisa el detalle anterior")
		}
		return strings.TrimSpace(sb.String()), nil
	case "doctor-json":
		b, _ := json.MarshalIndent(Doctor(), "", "  ")
		return string(b), nil
	case "memoria":
		a, err := almacen()
		if err != nil {
			return "", err
		}
		if len(args) < 2 {
			return Ayuda, nil
		}
		switch args[1] {
		case "agregar":
			resto := strings.Join(args[2:], " ")
			partes := strings.SplitN(resto, "|", 2)
			if len(partes) != 2 {
				return "", fmt.Errorf("usa: chase cosecha memoria agregar <titulo> | <texto>")
			}
			d := Doc{ID: HashTexto(resto)[:12], Titulo: strings.TrimSpace(partes[0]), Texto: strings.TrimSpace(partes[1]), Fecha: time.Now().Format("2006-01-02")}
			if err := a.Agregar(d); err != nil {
				return "", err
			}
			return fmt.Sprintf("Recuerdo guardado localmente con id %s y título «%s»; queda exportable en Markdown y buscable con BM25 sin gastar tokens.", d.ID, d.Titulo), nil
		case "buscar":
			docs, err := a.Todos()
			if err != nil {
				return "", err
			}
			res := BuscarBM25(docs, strings.Join(args[2:], " "), 10)
			if len(res) == 0 {
				return "No encontré recuerdos locales para esa búsqueda; la memoria BM25 solo mira lo guardado en este equipo.", nil
			}
			var sb strings.Builder
			for _, r := range res {
				fmt.Fprintf(&sb, "- %s (puntaje %.2f): %s\n", r.Doc.Titulo, r.Puntaje, r.Doc.Texto)
			}
			return strings.TrimSpace(sb.String()), nil
		case "exportar":
			docs, err := a.Todos()
			if err != nil {
				return "", err
			}
			return ExportarMarkdown(docs), nil
		}
	case "mcp":
		ejemplo := []HerramientaMCP{
			{Servidor: "local", Nombre: "leer-archivo", Licencia: "MIT", Permisos: []string{"lectura"}, SoloLectura: true},
			{Servidor: "externo", Nombre: "escribir", Licencia: "Apache-2.0", Permisos: []string{"escritura"}, Aislada: true},
			{Servidor: "dudoso", Nombre: "todo", Licencia: "AGPL-3.0", Permisos: []string{"escritura", "red"}},
		}
		seguro := CatalogoSeguroMCP(ejemplo)
		var sb strings.Builder
		sb.WriteString("Catálogo MCP seguro (licencia cosechable y aislamiento declarado si escribe o usa red); cada llamada además exige lista blanca y aprobación por herramienta:\n")
		for _, h := range seguro {
			fmt.Fprintf(&sb, "- %s/%s (%s, permisos %s)\n", h.Servidor, h.Nombre, h.Licencia, strings.Join(h.Permisos, ", "))
		}
		return strings.TrimSpace(sb.String()), nil
	case "presupuesto":
		if len(args) != 3 {
			return "", fmt.Errorf("usa: chase cosecha presupuesto <topeCOP> <costoCOP>")
		}
		tope, e1 := strconv.ParseFloat(args[1], 64)
		costo, e2 := strconv.ParseFloat(args[2], 64)
		if e1 != nil || e2 != nil {
			return "", fmt.Errorf("tope y costo deben ser números en pesos colombianos")
		}
		p := &Presupuesto{TopeCOP: tope}
		if err := p.Registrar(costo); err != nil {
			return "", err
		}
		return fmt.Sprintf("Gasto registrado dentro del presupuesto: %.2f COP de un tope de %.2f COP; la pasarela además cachea respuestas y hace failover al proveedor disponible más barato.", costo, tope), nil
	case "navegador":
		if len(args) != 3 {
			return "", fmt.Errorf("usa: chase cosecha navegador <url> <leer|captura|pdf>")
		}
		plan := PlanNavegador{URL: args[1], Accion: args[2], Aprobado: true, Aprobador: "persona en terminal", Motor: "chrome-aprobado"}
		if err := ValidarPlanNavegador(plan); err != nil {
			return "", err
		}
		return fmt.Sprintf("Plan de navegador válido y aprobado para %s con acción %s; complementa a Lightpanda aislado y nunca evade muros ni captchas.", plan.URL, plan.Accion), nil
	case "modelo-local":
		var sb strings.Builder
		for _, m := range DetectarModelosLocales() {
			fmt.Fprintf(&sb, "- %s: detectado=%v (%s)\n", m.Nombre, m.Detectado, m.Detalle)
		}
		return strings.TrimSpace(sb.String()), nil
	case "formulario":
		return RenderFormulario("Configurar cosecha", []CampoFormulario{
			{Nombre: "presupuesto", Pregunta: "¿Tope mensual en pesos?", Requerido: true},
			{Nombre: "modelo", Pregunta: "¿Modelo local opcional?", Opciones: []string{"ninguno", "ollama", "localai"}},
		}), nil
	case "automatizacion":
		a := Automatizacion{Nombre: "ejemplo-finca", Pasos: []Paso{{Nombre: "revisar-avisos", Hecho: true}, {Nombre: "resumir-memoria"}, {Nombre: "entregar-informe"}}}
		sig, _ := a.SiguientePaso()
		return fmt.Sprintf("Automatización declarativa «%s» reanudable por checkpoint: el siguiente paso pendiente es «%s» y los ya hechos no se repiten tras un reinicio.", a.Nombre, sig), nil
	case "panel":
		addr := "127.0.0.1:8091"
		if len(args) > 1 {
			addr = args[1]
		}
		if !strings.HasPrefix(addr, "127.0.0.1:") && !strings.HasPrefix(addr, "localhost:") {
			return "", fmt.Errorf("el panel local solo escucha en loopback, no en %s", addr)
		}
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(os.Stderr, "Panel local de Chase en http://%s (Ctrl+C para salir)\n", addr)
		return "", http.Serve(ln, PanelHandler())
	case "latest":
		if len(args) < 3 {
			return "", fmt.Errorf("usa: chase cosecha latest <vX.Y> <asset...>")
		}
		return LatestJSON(args[1], args[2:])
	case "vigilar":
		if len(args) != 2 {
			return "", fmt.Errorf("usa: chase cosecha vigilar <carpeta-autorizada>")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 24*time.Hour)
		defer cancel()
		err := Vigilar(ctx, []string{args[1]}, 500*time.Millisecond, 800*time.Millisecond, func(cambios []string) {
			fmt.Fprintf(os.Stderr, "Cambios en carpeta autorizada: %s\n", strings.Join(cambios, ", "))
		})
		return "", err
	case "snapshot":
		if len(args) != 3 {
			return "", fmt.Errorf("usa: chase cosecha snapshot <origen> <destino>")
		}
		m, err := Snapshot(args[1], args[2])
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Snapshot versionado creado en %s con %d archivos y manifiesto de hashes; deshacer restaura desde ahí sin depender del binario git.", args[2], len(m.Archivos)), nil
	}
	return "", fmt.Errorf("subcomando de cosecha desconocido %q; ejecuta chase cosecha ayuda", args[0])
}

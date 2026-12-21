package tools

// Oleada 5 — núcleo confiable y memoria (0.31): almacén BM25 en
// disco con índice perezoso, vectores, RAG general multiusuario con
// colecciones aisladas y cita/abstención, memoria con procedencia,
// DAG reversible, evaluación, sincronía offline, respaldo probado,
// permisos con auditoría, observabilidad, firma de plásmidos, BPE,
// numérico, proyectos, multiagente y cliente MCP gobernado. Go
// nativo propio, solo biblioteca estándar, binario único; Wasm solo
// como plásmido firmado declarado (firma.VerificarCarga). Chase es
// para el planeta: cada usuario indexa sus propios documentos en su
// colección; la agricultura es un dominio más. Despacho explícito
// «nucleo: …» a 0 tokens y herramienta del modelo herramienta_nucleo;
// la conversación abierta no se secuestra.

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/iglm/chase/internal/nucleo/almacen"
	"github.com/iglm/chase/internal/nucleo/bpe"
	"github.com/iglm/chase/internal/nucleo/dag"
	"github.com/iglm/chase/internal/nucleo/firma"
	"github.com/iglm/chase/internal/nucleo/numerico"
	"github.com/iglm/chase/internal/nucleo/permisos"
	"github.com/iglm/chase/internal/nucleo/presupuesto"
	"github.com/iglm/chase/internal/nucleo/rag"
	"github.com/iglm/chase/internal/nucleo/sincronia"
)

// Oleada5Catalog declara la familia núcleo para catálogo y ayuda.
func Oleada5Catalog() []Tool {
	return []Tool{{
		Name:        "oleada-nucleo",
		Aliases:     []string{"oleada-nucleo", "nucleo", "rag"},
		Description: "Núcleo confiable y memoria (oleada 5): RAG general multiusuario con colecciones aisladas por usuario, cita fuente/DOI/página/fragmento y abstención sin evidencia; almacén BM25 en disco con índice perezoso y presupuesto RAM (arranque ≤1 MiB, primera consulta ≤16 MiB, ≤256 KiB por sesión extra, caché ≤8 MiB); vectores/coseno, BPE, numérico (resolver Ax=b, eigen, SVD), DAG reversible, permisos con auditoría encadenada, firma de plásmidos Wasm, sincronía offline, respaldo con restauración probada, memoria con procedencia, proyectos, multiagente con árbitro, evaluación y MCP gobernado. Despacho explícito «nucleo: …» o herramienta del modelo, 0 tokens.",
		Examples: []string{
			"nucleo: rag: El café se siembra en almácigo ;; La roya ataca la hoja ?? ¿dónde se siembra el café?",
			"nucleo: coseno: 1 2 3 | 4 5 6",
			"nucleo: presupuesto",
		},
	}}
}

func tryOleada5(payload, folded string) (string, bool) {
	if !strings.HasPrefix(folded, "nucleo:") {
		return "", false
	}
	rest := strings.TrimSpace(payload[len("nucleo:"):])
	low := fold(rest)
	switch {
	case strings.HasPrefix(low, "rag"):
		return oleada5RAG(rest)
	case strings.HasPrefix(low, "coseno"):
		partes := strings.SplitN(rest, "|", 2)
		if len(partes) != 2 {
			return "nucleo: coseno así: «nucleo: coseno: 1 2 3 | 4 5 6»", true
		}
		a := aFloat32(cienciaNumeros(partes[0]))
		b := aFloat32(cienciaNumeros(partes[1]))
		c, ok := almacen.Coseno(a, b)
		if !ok {
			return "nucleo: coseno necesita dos vectores de igual dimensión no nulos.", true
		}
		return fmt.Sprintf("Coseno (0 tokens): %g.", c), true
	case strings.HasPrefix(low, "bpe"):
		txt := trasDosPuntos(rest)
		if txt == "" {
			return "nucleo: bpe así: «nucleo: bpe: <texto>»", true
		}
		tok := bpe.Entrenar(txt, 64)
		return fmt.Sprintf("BPE byte-level (0 tokens): %d tokens para %d bytes, vocabulario %d.", tok.Contar(txt), len(txt), tok.TamanoVocabulario()), true
	case strings.HasPrefix(low, "resolver"):
		return oleada5Resolver(rest)
	case strings.HasPrefix(low, "presupuesto"):
		p := presupuesto.Declarado
		return fmt.Sprintf("Presupuesto RAM oleada 5 (0 tokens): arranque ≤%d MiB, primera consulta ≤%d MiB, ≤%d KiB por sesión extra (1 vs 10), caché ≤%d MiB, descarga tras idle %s. Índice perezoso: nada residente al arrancar.", p.ArranqueMaxBytes>>20, p.PrimeraConsultaMaxBytes>>20, p.PorSesionExtraMaxBytes>>10, p.CacheTechoBytes>>20, p.IdleDescarga), true
	case strings.HasPrefix(low, "dag"):
		return oleada5DAG(rest)
	case strings.HasPrefix(low, "permisos"):
		// «nucleo: permisos: lector lectura» / «editor destructiva»
		f := strings.Fields(low)
		if len(f) < 3 {
			return "nucleo: permisos así: «nucleo: permisos: lector lectura» (roles lector/editor/dueno; clases lectura/escritura/externa/destructiva)", true
		}
		aud := permisos.NuevoAuditor(permisos.PoliticaPorDefecto())
		aud.RegistrarHerramienta("herramienta", permisos.Clase(f[2]))
		d := aud.Autorizar("usuario", f[1], "herramienta")
		return fmt.Sprintf("Permisos (0 tokens): rol %s clase %s permitida=%v (%s); auditoría encadenada verificada=%v.", f[1], f[2], d.Permitida, d.Motivo, permisos.VerificarCadena(aud.Registro())), true
	case strings.HasPrefix(low, "firma"):
		txt := trasDosPuntos(rest)
		return fmt.Sprintf("Hash de plásmido SHA-256 (0 tokens): %s. La carga Wasm exige manifiesto firmado verificado (hash, revocación, expiración, permisos); sin eso no se carga.", firma.HashBinario([]byte(txt))), true
	case strings.HasPrefix(low, "sincronia"):
		// «nucleo: sincronia: a=1,b=2 | a=3,c=1»
		partes := strings.SplitN(rest, "|", 2)
		if len(partes) != 2 {
			return "nucleo: sincronia así: «nucleo: sincronia: a=1,b=2 | a=3,c=1»", true
		}
		va, vb := parseVectorVersion(partes[0]), parseVectorVersion(partes[1])
		return fmt.Sprintf("Sincronía offline (0 tokens): relación=%v, fusión=%v (idempotente y conmutativa; conflictos se declaran, nunca se pisan en silencio).", sincronia.Comparar(va, vb), sincronia.Fusionar(va, vb)), true
	}
	return "nucleo: rag, coseno, bpe, resolver, presupuesto, dag, permisos, firma o sincronia, con datos. Ejemplo: «nucleo: rag: <documentos separados por ;;> ?? <pregunta>».", true
}

func aFloat32(xs []float64) []float32 {
	out := make([]float32, len(xs))
	for i, x := range xs {
		out[i] = float32(x)
	}
	return out
}

func trasDosPuntos(rest string) string {
	if i := strings.Index(rest, ":"); i >= 0 {
		return strings.TrimSpace(rest[i+1:])
	}
	return strings.TrimSpace(rest)
}

func parseVectorVersion(s string) sincronia.Vector {
	v := sincronia.Vector{}
	for _, par := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' }) {
		kv := strings.SplitN(par, "=", 2)
		if len(kv) == 2 {
			if n, err := strconv.ParseUint(kv[1], 10, 64); err == nil {
				v[strings.TrimSpace(kv[0])] = n
			}
		}
	}
	return v
}

// oleada5RAG: colección propia del usuario construida desde los
// documentos dados, con cita y abstención. Formato:
// «nucleo: rag: doc1 ;; doc2 ?? pregunta»
func oleada5RAG(rest string) (string, bool) {
	cuerpo := trasDosPuntos(rest)
	partes := strings.SplitN(cuerpo, "??", 2)
	if len(partes) != 2 || strings.TrimSpace(partes[1]) == "" {
		return "nucleo: rag así: «nucleo: rag: <documento 1> ;; <documento 2> ?? <pregunta>» (tu colección, tus documentos; cito la fuente o me abstengo)", true
	}
	docs := strings.Split(partes[0], ";;")
	dir, err := os.MkdirTemp("", "chase-rag-*")
	if err != nil {
		return "nucleo: rag: " + err.Error(), true
	}
	defer os.RemoveAll(dir)
	alm, err := almacen.Abrir(filepath.Join(dir, "coleccion"))
	if err != nil {
		return "nucleo: rag: " + err.Error(), true
	}
	defer alm.Cerrar()
	g := rag.NuevoGestor(alm)
	if err := g.CrearColeccion(rag.Coleccion{ID: "coleccion-usuario", Dueno: "usuario", Nombre: "Colección del usuario"}); err != nil {
		return "nucleo: rag: " + err.Error(), true
	}
	for i, d := range docs {
		if strings.TrimSpace(d) == "" {
			continue
		}
		if _, err := g.IngerirTexto("coleccion-usuario", "usuario", fmt.Sprintf("documento-%d", i+1), "", "", strings.TrimSpace(d)); err != nil {
			return "nucleo: rag: " + err.Error(), true
		}
	}
	if err := g.Reconstruir(); err != nil {
		return "nucleo: rag: " + err.Error(), true
	}
	resp, err := g.Consultar("coleccion-usuario", "usuario", strings.TrimSpace(partes[1]), 3)
	if err != nil {
		return "nucleo: rag: " + err.Error(), true
	}
	if resp.Abstenida {
		return fmt.Sprintf("RAG (0 tokens): me abstengo — %s.", resp.Motivo), true
	}
	var b strings.Builder
	b.WriteString("RAG con evidencia citada (0 tokens):")
	for _, c := range resp.Citas {
		fmt.Fprintf(&b, "\n- %s %s (puntaje %g)", c.Extracto, c.String(), c.Puntaje)
	}
	return b.String(), true
}

func oleada5Resolver(rest string) (string, bool) {
	// «nucleo: resolver: 2 1; 1 3 = 5 10»
	cuerpo := trasDosPuntos(rest)
	partes := strings.SplitN(cuerpo, "=", 2)
	if len(partes) != 2 {
		return "nucleo: resolver así: «nucleo: resolver: 2 1; 1 3 = 5 10»", true
	}
	var a numerico.Matriz
	for _, fila := range strings.Split(partes[0], ";") {
		if nums := cienciaNumeros(fila); len(nums) > 0 {
			a = append(a, nums)
		}
	}
	x, err := numerico.Resolver(a, cienciaNumeros(partes[1]))
	if err != nil {
		return "nucleo: resolver: " + err.Error(), true
	}
	return fmt.Sprintf("Ax=b resuelto (0 tokens): x=%v.", x), true
}

func oleada5DAG(rest string) (string, bool) {
	// «nucleo: dag: a; b>a; c>a,b» (b depende de a)
	cuerpo := trasDosPuntos(rest)
	var pasos []dag.Paso
	for _, trozo := range strings.Split(cuerpo, ";") {
		trozo = strings.TrimSpace(trozo)
		if trozo == "" {
			continue
		}
		id, deps := trozo, []string(nil)
		if i := strings.Index(trozo, ">"); i >= 0 {
			id = strings.TrimSpace(trozo[:i])
			for _, d := range strings.Split(trozo[i+1:], ",") {
				if d = strings.TrimSpace(d); d != "" {
					deps = append(deps, d)
				}
			}
		}
		pasos = append(pasos, dag.Paso{ID: id, DependeDe: deps, Ejecutar: func() (string, error) { return "ok", nil }})
	}
	plan, err := dag.NuevoPlan(pasos)
	if err != nil {
		return "nucleo: dag: " + err.Error(), true
	}
	return fmt.Sprintf("DAG verificable (0 tokens): orden topológico %s; cada paso exige evidencia y ante fallo revierte en orden inverso.", strings.Join(plan.Orden(), " → ")), true
}

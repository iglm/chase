package cosecha

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var memoriaAhora = time.Date(2026, 12, 17, 6, 36, 0, 0, time.UTC)

func TestMemoriaRelevoRoundTrip(t *testing.T) {
	original := Relevo{
		Objetivo:   "Cerrar el chunk de memoria",
		Decisiones: []string{"Solo stdlib", "Prefijos por area"},
		Archivos:   []string{"internal/cosecha/memoria.go"},
		Pruebas:    []string{"go test ./internal/cosecha/"},
		Abierto:    []string{"Integrar con el resto de chunks"},
		Fecha:      memoriaAhora,
	}
	md := RelevoRenderMarkdown(original)
	for _, titulo := range []string{"## Objetivo", "## Decisiones", "## Archivos", "## Pruebas", "## Abierto"} {
		if !strings.Contains(md, titulo) {
			t.Fatalf("markdown sin %q:\n%s", titulo, md)
		}
	}
	leido, err := RelevoParseMarkdown(md)
	if err != nil {
		t.Fatal(err)
	}
	if leido.Objetivo != original.Objetivo || len(leido.Decisiones) != 2 ||
		len(leido.Archivos) != 1 || len(leido.Pruebas) != 1 || len(leido.Abierto) != 1 {
		t.Fatalf("round-trip distinto: %+v", leido)
	}
	if !leido.Fecha.Equal(memoriaAhora) {
		t.Fatalf("fecha = %v, quiero %v", leido.Fecha, memoriaAhora)
	}
}

func TestMemoriaRelevoParseBasicoYArchivo(t *testing.T) {
	texto := "# Relevo\n\n## Objetivo\n\nRetomar la cosecha\n\n## Decisiones\n\n- [x] Hecha\n* Otra\n\n## Abierto\n\n- (ninguno)\n"
	r, err := RelevoParseMarkdown(texto)
	if err != nil {
		t.Fatal(err)
	}
	if r.Objetivo != "Retomar la cosecha" || len(r.Decisiones) != 2 || len(r.Abierto) != 0 {
		t.Fatalf("parse basico mal: %+v", r)
	}
	if _, err := RelevoParseMarkdown("## Decisiones\n\n- sin objetivo\n"); err == nil {
		t.Fatal("relevo sin objetivo debio fallar")
	}
	ruta := filepath.Join(t.TempDir(), "sub", "relevo.md")
	if err := RelevoGuardarArchivo(ruta, r); err != nil {
		t.Fatal(err)
	}
	desdeDisco, err := RelevoCargarArchivo(ruta)
	if err != nil || desdeDisco.Objetivo != r.Objetivo {
		t.Fatalf("archivo: %+v err=%v", desdeDisco, err)
	}
}

func TestMemoriaCorreccionReglaPropuestaNoActiva(t *testing.T) {
	regla, err := CorreccionProponerRegla(Correccion{
		ID: "c1", Original: "responder corto", Corregido: "explicar bien",
		Contexto: "respuestas", Fecha: memoriaAhora, Confianza: 0.9,
	}, memoriaAhora, 0)
	if err != nil {
		t.Fatal(err)
	}
	if regla.Estado != CorreccionEstadoPropuesta || CorreccionReglaActiva(regla, memoriaAhora) {
		t.Fatalf("la propuesta nacio activa: %+v", regla)
	}
	if !strings.Contains(regla.Regla, "explicar bien") || !strings.Contains(regla.Regla, "no: responder corto") {
		t.Fatalf("regla mal derivada: %q", regla.Regla)
	}
	if !regla.Caducidad.Equal(memoriaAhora.Add(CorreccionVigenciaDefecto)) || regla.Confianza != 0.9 {
		t.Fatalf("caducidad/confianza mal: %+v", regla)
	}
	// Sin persona no se activa.
	if err := CorreccionAprobarRegla(&regla, "  ", memoriaAhora); !errors.Is(err, CorreccionErrorSinAprobacion) {
		t.Fatalf("aprobar sin persona: err=%v", err)
	}
	if err := CorreccionAprobarRegla(&regla, "Lucas", memoriaAhora); err != nil {
		t.Fatal(err)
	}
	if !CorreccionReglaActiva(regla, memoriaAhora) {
		t.Fatal("aprobada por Lucas debio quedar activa")
	}
	// Tras la caducidad deja de estar activa aunque fue aprobada.
	if CorreccionReglaActiva(regla, memoriaAhora.Add(CorreccionVigenciaDefecto+time.Hour)) {
		t.Fatal("regla vencida sigue activa")
	}
	if activas := CorreccionReglasActivas([]CorreccionRegla{regla}, memoriaAhora); len(activas) != 1 {
		t.Fatalf("activas=%d", len(activas))
	}
}

func TestMemoriaCorreccionVencidaYRechazada(t *testing.T) {
	regla, err := CorreccionProponerRegla(
		Correccion{Corregido: "usar audio"}, memoriaAhora, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if regla.Confianza != 0.5 {
		t.Fatalf("confianza por defecto = %v", regla.Confianza)
	}
	tarde := memoriaAhora.Add(2 * time.Hour)
	if err := CorreccionAprobarRegla(&regla, "Lucas", tarde); err == nil {
		t.Fatal("aprobar vencida debio fallar")
	}
	if regla.Estado != CorreccionEstadoVencida {
		t.Fatalf("estado=%q", regla.Estado)
	}
	otra, _ := CorreccionProponerRegla(Correccion{Corregido: "x"}, memoriaAhora, 0)
	if err := CorreccionRechazarRegla(&otra, "Lucas"); err != nil || CorreccionReglaActiva(otra, memoriaAhora) {
		t.Fatalf("rechazada activa o err: %+v %v", otra, err)
	}
	if _, err := CorreccionProponerRegla(Correccion{Corregido: "x", Confianza: 2}, memoriaAhora, 0); err == nil {
		t.Fatal("confianza >1 debio fallar")
	}
}

func memoriaEscribir(t *testing.T, ruta, contenido string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, []byte(contenido), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestMemoriaProyectoIndiceYBusqueda(t *testing.T) {
	raiz := t.TempDir()
	memoriaEscribir(t, filepath.Join(raiz, "MAPA.md"), "# Mapa\ncafe cafe platano\n")
	memoriaEscribir(t, filepath.Join(raiz, "decisiones.md"), "# Decisiones\ncafe con sombra\n")
	memoriaEscribir(t, filepath.Join(raiz, "ESTADO.md"), "# Estado\ncosecha en curso\n")
	memoriaEscribir(t, filepath.Join(raiz, "foto.png"), "cafe")
	memoriaEscribir(t, filepath.Join(raiz, ".oculto", "secreto.md"), "cafe")

	indice, err := ProyectoIndexar(raiz, "finca")
	if err != nil {
		t.Fatal(err)
	}
	if len(indice.Archivos) != 3 {
		t.Fatalf("archivos=%d (%+v)", len(indice.Archivos), indice.Archivos)
	}
	resumen := ProyectoResumen(indice)
	if resumen[ProyectoTipoMapa] != 1 || resumen[ProyectoTipoDecisiones] != 1 || resumen[ProyectoTipoEstado] != 1 {
		t.Fatalf("resumen=%v", resumen)
	}
	resultados := ProyectoBuscar(indice, "café", 0) // con acento, 0 tokens
	if len(resultados) != 2 || resultados[0].Ruta != "MAPA.md" {
		t.Fatalf("busqueda=%+v", resultados)
	}
	if got := ProyectoBuscar(indice, "inexistente", 0); len(got) != 0 {
		t.Fatalf("busqueda vacia dio %+v", got)
	}
	ruta := filepath.Join(t.TempDir(), "indice.json")
	if err := ProyectoGuardarIndice(ruta, indice); err != nil {
		t.Fatal(err)
	}
	cargado, err := ProyectoCargarIndice(ruta)
	if err != nil || len(ProyectoBuscar(cargado, "cosecha", 0)) != 1 {
		t.Fatalf("indice cargado no busca: %v %+v", err, cargado)
	}
}

func TestMemoriaProyectoHabilidades(t *testing.T) {
	raiz := t.TempDir()
	memoriaEscribir(t, filepath.Join(raiz, "libros", "SKILL.md"),
		"---\nname: libros-tecnicos\ndescription: Produce libros de cafe y platano\ntags: libros, pdf\n---\n# Libros\n")
	memoriaEscribir(t, filepath.Join(raiz, "excel", "SKILL.md"),
		"# Excel de finca\n\nCuentas de la finca.\n")
	memoriaEscribir(t, filepath.Join(raiz, "notas.md"), "# No es habilidad\n")

	indice, err := ProyectoIndexarHabilidades(raiz)
	if err != nil {
		t.Fatal(err)
	}
	if len(indice.Habilidades) != 2 {
		t.Fatalf("habilidades=%+v", indice.Habilidades)
	}
	if got := ProyectoBuscarHabilidades(indice, "pdf libros"); len(got) == 0 || got[0].Nombre != "libros-tecnicos" {
		t.Fatalf("busqueda habilidades=%+v", got)
	}
	if got := ProyectoBuscarHabilidades(indice, "excel"); len(got) != 1 {
		t.Fatalf("busqueda excel=%+v", got)
	}
}

func TestMemoriaHechosEditarJSON(t *testing.T) {
	var almacen HechoAlmacen
	hecho, err := HechoAgregar(&almacen, Hecho{
		Ambito: HechoAmbitoFinca, Sujeto: "Lote El Venado", Clave: "area",
		Valor: "2 ha", Fuente: "Lucas", Fecha: memoriaAhora, Confianza: 0.95,
	})
	if err != nil {
		t.Fatal(err)
	}
	if hecho.ID != "lote-el-venado-area" {
		t.Fatalf("id=%q", hecho.ID)
	}
	if _, err := HechoAgregar(&almacen, Hecho{
		Ambito: HechoAmbitoPersona, Sujeto: "Lucas", Clave: "distrito",
		Valor: "Rio Pijao", Fuente: "Lucas", Fecha: memoriaAhora, Confianza: 1,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := HechoAgregar(&almacen, Hecho{
		Ambito: "otro", Sujeto: "x", Clave: "y", Valor: "z", Fuente: "f",
	}); err == nil {
		t.Fatal("ambito invalido debio fallar")
	}
	if v, ok := HechoVer(almacen, hecho.ID); !ok || v.Valor != "2 ha" {
		t.Fatalf("ver=%+v %v", v, ok)
	}
	if lista := HechoListar(almacen, HechoAmbitoFinca, ""); len(lista) != 1 {
		t.Fatalf("listar finca=%+v", lista)
	}
	corregido, err := HechoCorregir(&almacen, hecho.ID, "2.5 ha", "medicion GPS", 0.99, memoriaAhora.Add(time.Hour))
	if err != nil || corregido.Valor != "2.5 ha" || corregido.Fuente != "medicion GPS" {
		t.Fatalf("corregir=%+v %v", corregido, err)
	}
	if _, err := HechoCorregir(&almacen, "no-existe", "x", "y", 0.5, memoriaAhora); !errors.Is(err, HechoErrorNoEncontrado) {
		t.Fatalf("corregir inexistente err=%v", err)
	}

	ruta := filepath.Join(t.TempDir(), "hechos.json")
	if err := HechoGuardarJSON(ruta, almacen); err != nil {
		t.Fatal(err)
	}
	cargado, err := HechoCargarJSON(ruta)
	if err != nil || len(cargado.Hechos) != 2 {
		t.Fatalf("cargar=%+v %v", cargado, err)
	}
	if !HechoBorrar(&cargado, hecho.ID) || HechoBorrar(&cargado, hecho.ID) {
		t.Fatal("borrar debio ser true y luego false")
	}
	vacio, err := HechoCargarJSON(filepath.Join(t.TempDir(), "no-existe.json"))
	if err != nil || len(vacio.Hechos) != 0 {
		t.Fatalf("primera vez=%+v %v", vacio, err)
	}
	datos, err := HechoCodificarJSON(almacen)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := HechoDecodificarJSON(datos); err != nil {
		t.Fatal(err)
	}
}

func TestMemoriaPerfilesSeparados(t *testing.T) {
	campo, casa, trabajo := PerfilCampo(), PerfilCasa(), PerfilTrabajo()
	if PerfilPuede(campo, PerfilAccionRed) || PerfilPuede(campo, PerfilAccionEnviar) {
		t.Fatal("campo debio ser offline")
	}
	if !PerfilPuede(casa, PerfilAccionRed) || PerfilPuede(casa, PerfilAccionEjecutar) {
		t.Fatal("casa mal separada")
	}
	if !PerfilPuede(trabajo, PerfilAccionEnviar) {
		t.Fatal("trabajo debio poder enviar")
	}
	for _, p := range []Perfil{campo, casa, trabajo} {
		if PerfilPuede(p, PerfilAccionGastar) {
			t.Fatalf("perfil %s gasta de fabrica", p.Nombre)
		}
		if err := PerfilValidar(p); err != nil {
			t.Fatal(err)
		}
	}
	if p, err := PerfilPorNombre("CAMPO"); err != nil || p.Nombre != "campo" {
		t.Fatalf("por nombre=%+v %v", p, err)
	}
	if _, err := PerfilPorNombre("playa"); err == nil {
		t.Fatal("perfil desconocido debio fallar")
	}
	conGasto, err := PerfilConPermiso(trabajo, PerfilAccionGastar, true)
	if err != nil || !conGasto.Gastar || trabajo.Gastar {
		t.Fatalf("con permiso muto el original: %+v / %+v / %v", conGasto, trabajo, err)
	}
	if _, err := PerfilConPermiso(campo, PerfilAccionEnviar, true); err == nil {
		t.Fatal("enviar sin red debio fallar")
	}
	if _, err := PerfilConPermiso(campo, "volar", true); !errors.Is(err, PerfilErrorAccionDesconocida) {
		t.Fatalf("accion desconocida err=%v", err)
	}
	if PerfilPuede(campo, "volar") {
		t.Fatal("accion desconocida no puede dar permiso")
	}
}

func TestMemoriaMisionCheckpointReanudable(t *testing.T) {
	c, err := MisionNuevoCheckpoint("m-1", "Aplicar cosecha", []string{"disenar", "implementar", "probar"})
	if err != nil {
		t.Fatal(err)
	}
	if siguiente, ok := MisionSiguientePaso(c); !ok || siguiente != "disenar" {
		t.Fatalf("siguiente=%q %v", siguiente, ok)
	}
	if err := MisionMarcarPasoVerificado(&c, "disenar", "", memoriaAhora); !errors.Is(err, MisionErrorSinEvidencia) {
		t.Fatalf("sin evidencia err=%v", err)
	}
	if err := MisionMarcarPasoVerificado(&c, "probar", "salto", memoriaAhora); err == nil {
		t.Fatal("saltarse pasos debio fallar")
	}
	if err := MisionMarcarPasoVerificado(&c, "disenar", "diseno en memoria.go", memoriaAhora); err != nil {
		t.Fatal(err)
	}
	// Idempotente al reanudar: re-verificar no rompe ni pisa la evidencia.
	if err := MisionMarcarPasoVerificado(&c, "disenar", "otra", memoriaAhora); err != nil {
		t.Fatal(err)
	}
	if c.Pasos[0].Evidencia != "diseno en memoria.go" {
		t.Fatalf("evidencia pisada: %+v", c.Pasos[0])
	}
	verificados, total, pct := MisionProgreso(c)
	if verificados != 1 || total != 3 || pct < 33 || pct > 34 {
		t.Fatalf("progreso=%d/%d %.1f", verificados, total, pct)
	}

	ruta := filepath.Join(t.TempDir(), "checkpoint.json")
	if err := MisionGuardarCheckpoint(ruta, c); err != nil {
		t.Fatal(err)
	}
	reanudada, err := MisionCargarCheckpoint(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if siguiente, _ := MisionSiguientePaso(reanudada); siguiente != "implementar" {
		t.Fatalf("reanudada sigue en %q", siguiente)
	}
	for _, paso := range []string{"implementar", "probar"} {
		if err := MisionMarcarPasoVerificado(&reanudada, paso, "evidencia "+paso, memoriaAhora); err != nil {
			t.Fatal(err)
		}
	}
	if !MisionCompleta(reanudada) {
		t.Fatal("mision debio quedar completa")
	}
	if _, err := MisionNuevoCheckpoint("m-2", "x", []string{"a", "A"}); err == nil {
		t.Fatal("pasos duplicados debieron fallar")
	}
}

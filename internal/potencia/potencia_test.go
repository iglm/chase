package potencia

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// ---------------------------------------------------------------------
// Decisión de descarga.
// ---------------------------------------------------------------------

func TestDecidirPesadaAlServidor(t *testing.T) {
	d := Decidir(Tarea{Tipo: "transcribir"}, Entorno{EnLinea: true, ServidorConfigurado: true, BateriaPct: 80})
	if d.Ruta != "servidor" || !d.Pesada {
		t.Fatalf("pesada con señal y servidor: ruta %q pesada %v, quiero servidor/true (%s)", d.Ruta, d.Pesada, d.Motivo)
	}
	if d.Motivo == "" {
		t.Fatal("el motivo no puede venir vacío")
	}
}

func TestDecidirPesadaAColaSinSenalOSinServidor(t *testing.T) {
	sinSenal := Decidir(Tarea{Tipo: "ocr"}, Entorno{EnLinea: false, ServidorConfigurado: true, BateriaPct: 80})
	if sinSenal.Ruta != "cola" || !sinSenal.Pesada {
		t.Fatalf("pesada sin señal: ruta %q, quiero cola (%s)", sinSenal.Ruta, sinSenal.Motivo)
	}
	sinServidor := Decidir(Tarea{Tipo: "resumir"}, Entorno{EnLinea: true, ServidorConfigurado: false, BateriaPct: 80})
	if sinServidor.Ruta != "cola" || !sinServidor.Pesada {
		t.Fatalf("pesada sin servidor: ruta %q, quiero cola (%s)", sinServidor.Ruta, sinServidor.Motivo)
	}
}

func TestDecidirLigeraLocal(t *testing.T) {
	d := Decidir(Tarea{Tipo: "chat", Texto: "hola"}, Entorno{EnLinea: true, ServidorConfigurado: true, BateriaPct: 80})
	if d.Ruta != "local" || d.Pesada {
		t.Fatalf("ligera: ruta %q pesada %v, quiero local/false (%s)", d.Ruta, d.Pesada, d.Motivo)
	}
}

func TestDecidirPesadaPorTamanoYTexto(t *testing.T) {
	entorno := Entorno{EnLinea: true, ServidorConfigurado: true, BateriaPct: 80}
	if d := Decidir(Tarea{Tipo: "chat", Bytes: 8 << 20}, entorno); !d.Pesada || d.Ruta != "servidor" {
		t.Fatalf("8 MiB debe ser pesada al servidor, salió %+v", d)
	}
	if d := Decidir(Tarea{Tipo: "chat", Bytes: (8 << 20) - 1}, entorno); d.Pesada {
		t.Fatalf("menos de 8 MiB no es pesada por tamaño, salió %+v", d)
	}
	if d := Decidir(Tarea{Tipo: "chat", Texto: strings.Repeat("a", 20000)}, entorno); !d.Pesada || d.Ruta != "servidor" {
		t.Fatalf("20000 caracteres debe ser pesada al servidor, salió %+v", d)
	}
	for _, tipo := range []string{"video", "comprimir", "pdf", "excel-precios", "modelo-grande", "buscar-precios"} {
		if d := Decidir(Tarea{Tipo: tipo}, entorno); !d.Pesada {
			t.Fatalf("el tipo %q debe contar como pesado", tipo)
		}
	}
}

func TestDecidirBateriaBajaRefuerzaServidor(t *testing.T) {
	ligera := Decidir(Tarea{Tipo: "chat"}, Entorno{EnLinea: true, ServidorConfigurado: true, BateriaPct: 10})
	if ligera.Ruta != "servidor" || ligera.Pesada {
		t.Fatalf("ligera con batería al 10 %% y servidor: ruta %q pesada %v, quiero servidor/false", ligera.Ruta, ligera.Pesada)
	}
	if !strings.Contains(ligera.Motivo, "batería") {
		t.Fatalf("el motivo debe nombrar la batería: %q", ligera.Motivo)
	}
	cargando := Decidir(Tarea{Tipo: "chat"}, Entorno{EnLinea: true, ServidorConfigurado: true, BateriaPct: 10, Cargando: true})
	if cargando.Ruta != "local" {
		t.Fatalf("ligera cargando debe quedarse local, salió %q", cargando.Ruta)
	}
	pesada := Decidir(Tarea{Tipo: "video"}, Entorno{EnLinea: false, BateriaPct: 5})
	if pesada.Ruta != "cola" || !strings.Contains(pesada.Motivo, "batería") {
		t.Fatalf("pesada sin señal y batería baja: cola con motivo de batería, salió %+v", pesada)
	}
}

// ---------------------------------------------------------------------
// Cliente del servidor propio.
// ---------------------------------------------------------------------

func TestConfigDesdeEnvNormaliza(t *testing.T) {
	env := map[string]string{
		"CHASE_PUBLIC_API_URL":   "https://servidor.example.com/",
		"CHASE_AGENT_API_TOKEN":  "token-de-prueba",
		"CHASE_SERVIDOR_MODELO":  "",
		"CHASE_SERVIDOR_URL":     "",
		"CHASE_SERVIDOR_TOKEN":   "",
		"CHASE_SERVIDOR_MODELO2": "ignorado",
	}
	c := ConfigDesdeEnv(func(k string) string { return env[k] })
	if c.BaseURL != "https://servidor.example.com/v1" {
		t.Fatalf("BaseURL = %q, quiero https://servidor.example.com/v1", c.BaseURL)
	}
	if c.Token != "token-de-prueba" || c.Modelo != "chase" {
		t.Fatalf("token/modelo = %q/%q, quiero token-de-prueba/chase", c.Token, c.Modelo)
	}
	if !c.Configurado() {
		t.Fatal("https con token debe contar como configurado")
	}

	env["CHASE_SERVIDOR_URL"] = "https://otro.example.com/v1/chat/completions"
	env["CHASE_SERVIDOR_TOKEN"] = "token-preferido"
	env["CHASE_SERVIDOR_MODELO"] = "modelo-propio"
	c = ConfigDesdeEnv(func(k string) string { return env[k] })
	if c.BaseURL != "https://otro.example.com/v1" || c.Token != "token-preferido" || c.Modelo != "modelo-propio" {
		t.Fatalf("las variables CHASE_SERVIDOR_* mandan: salió %+v", c)
	}
}

func TestConfiguradoExigeHTTPSsalvoLoopback(t *testing.T) {
	casos := []struct {
		url    string
		token  string
		quiero bool
	}{
		{"https://servidor.example.com/v1", "t", true},
		{"http://servidor.example.com/v1", "t", false},
		{"http://127.0.0.1:8080/v1", "t", true},
		{"http://localhost:8080/v1", "t", true},
		{"http://[::1]:8080/v1", "t", true},
		{"https://servidor.example.com/v1", "", false},
		{"", "t", false},
		{"no-es-url", "t", false},
	}
	for _, caso := range casos {
		c := Config{BaseURL: caso.url, Token: caso.token}
		if c.Configurado() != caso.quiero {
			t.Fatalf("Configurado(%q, token %q) = %v, quiero %v", caso.url, caso.token, c.Configurado(), caso.quiero)
		}
	}
}

func TestEjecutarContraServidorDePrueba(t *testing.T) {
	const token = "token-secreto-de-prueba"
	var auth, idempotencia, ruta string
	var cuerpo peticionChat
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		idempotencia = r.Header.Get("Idempotency-Key")
		ruta = r.URL.Path
		datos, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(datos, &cuerpo); err != nil {
			t.Errorf("cuerpo no es JSON válido: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"resumen listo"}}]}`)
	}))
	defer srv.Close()

	c := Config{BaseURL: srv.URL, Token: token, Modelo: "chase", HTTP: srv.Client()}
	// httptest sirve por http en loopback: debe contar como configurado.
	if !c.Configurado() {
		t.Fatal("http en loopback con token debe contar como configurado")
	}
	salida, err := c.Ejecutar(context.Background(), Tarea{Tipo: "resumir"}, "resume esto")
	if err != nil {
		t.Fatalf("Ejecutar falló: %v", err)
	}
	if salida != "resumen listo" {
		t.Fatalf("salida = %q, quiero «resumen listo»", salida)
	}
	if ruta != "/v1/chat/completions" {
		t.Fatalf("ruta = %q, quiero /v1/chat/completions", ruta)
	}
	if auth != "Bearer "+token {
		t.Fatalf("Authorization = %q, quiero Bearer con el token", auth)
	}
	suma := sha256.Sum256([]byte("resumir" + "resume esto"))
	if idempotencia != hex.EncodeToString(suma[:]) {
		t.Fatalf("Idempotency-Key = %q, quiero el sha256 de tipo+instruccion", idempotencia)
	}
	if cuerpo.Model != "chase" || len(cuerpo.Messages) != 2 || cuerpo.Messages[1].Content != "resume esto" {
		t.Fatalf("cuerpo inesperado: %+v", cuerpo)
	}
}

func TestEjecutarErrorNoFiltraToken(t *testing.T) {
	const token = "token-que-no-debe-salir"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		// Un servidor descuidado devuelve el token en el error.
		io.WriteString(w, "fallo interno con "+r.Header.Get("Authorization"))
	}))
	defer srv.Close()

	c := Config{BaseURL: srv.URL + "/v1", Token: token, HTTP: srv.Client()}
	_, err := c.Ejecutar(context.Background(), Tarea{Tipo: "resumir"}, "resume esto")
	if err == nil {
		t.Fatal("un 500 debe devolver error")
	}
	if strings.Contains(err.Error(), token) {
		t.Fatalf("el error filtra el token: %q", err.Error())
	}
	if !strings.Contains(err.Error(), "500") {
		t.Fatalf("el error debe nombrar el estado: %q", err.Error())
	}
}

func TestEjecutarSinConfigurarExplicaComo(t *testing.T) {
	_, err := Config{}.Ejecutar(context.Background(), Tarea{Tipo: "resumir"}, "resume esto")
	if err == nil {
		t.Fatal("sin configurar debe devolver error")
	}
	for _, quiero := range []string{"/api", "CHASE_SERVIDOR_URL", "CHASE_SERVIDOR_TOKEN"} {
		if !strings.Contains(err.Error(), quiero) {
			t.Fatalf("el error debe mencionar %q: %q", quiero, err.Error())
		}
	}
}

// ---------------------------------------------------------------------
// Desahogo: escaneo, plan y papelera.
// ---------------------------------------------------------------------

func escribir(t *testing.T, ruta string, contenido []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, contenido, 0o644); err != nil {
		t.Fatal(err)
	}
}

func relleno(n int, b byte) []byte {
	return []byte(strings.Repeat(string(b), n))
}

// montarArbol crea un árbol de prueba con un candidato de cada
// categoría y ruido que debe quedar fuera.
func montarArbol(t *testing.T) string {
	t.Helper()
	raiz := t.TempDir()
	escribir(t, filepath.Join(raiz, "pelicula.mp4"), relleno(2048, 'v'))
	escribir(t, filepath.Join(raiz, "Download", "paquete.bin"), relleno(2048, 'd'))
	escribir(t, filepath.Join(raiz, "app.apk"), relleno(2048, 'a'))
	escribir(t, filepath.Join(raiz, "a-copia.bin"), relleno(1024, 'x'))
	escribir(t, filepath.Join(raiz, "b-copia.bin"), relleno(1024, 'x'))
	escribir(t, filepath.Join(raiz, ".cache", "residuo.tmp"), relleno(300, 'c'))
	// Ruido que no debe entrar: oculto, sistema Android, chico, enlace.
	escribir(t, filepath.Join(raiz, ".oculto", "grande.mp4"), relleno(4096, 'o'))
	escribir(t, filepath.Join(raiz, "Android", "data", "grande.mp4"), relleno(4096, 's'))
	escribir(t, filepath.Join(raiz, "Android", "obb", "grande.mp4"), relleno(4096, 's'))
	escribir(t, filepath.Join(raiz, "nota.txt"), relleno(10, 'n'))
	if err := os.Symlink(filepath.Join(raiz, "pelicula.mp4"), filepath.Join(raiz, "enlace.mp4")); err != nil {
		t.Skipf("sin enlaces simbólicos en este equipo: %v", err)
	}
	return raiz
}

func opcionesChicas() Opciones {
	return Opciones{
		MinVideo:     1000,
		MinDescarga:  1000,
		MinDuplicado: 500,
		MinAPK:       1000,
		MaxEntradas:  1000,
		Plazo:        10 * time.Second,
	}
}

func porCategoria(cands []Candidato) map[string][]Candidato {
	m := map[string][]Candidato{}
	for _, c := range cands {
		m[c.Categoria] = append(m[c.Categoria], c)
	}
	return m
}

func TestEscanearCategoriasYExclusiones(t *testing.T) {
	raiz := montarArbol(t)
	cands, err := Escanear(context.Background(), []string{raiz}, opcionesChicas())
	if err != nil {
		t.Fatalf("Escanear falló: %v", err)
	}
	grupos := porCategoria(cands)
	for _, categoria := range []string{"video-grande", "descarga-grande", "instalador-apk", "temporal-cache", "duplicado"} {
		if len(grupos[categoria]) != 1 {
			t.Fatalf("categoría %s: %d candidatos, quiero 1 (todos: %+v)", categoria, len(grupos[categoria]), cands)
		}
	}
	for _, c := range cands {
		if strings.Contains(c.Ruta, ".oculto") || strings.Contains(c.Ruta, "Android") ||
			strings.HasSuffix(c.Ruta, "enlace.mp4") || strings.HasSuffix(c.Ruta, "nota.txt") {
			t.Fatalf("candidato que no debía entrar: %+v", c)
		}
		if len(c.ID) != 12 {
			t.Fatalf("ID %q debe tener 12 hex", c.ID)
		}
	}
	// Orden de mayor a menor.
	for i := 1; i < len(cands); i++ {
		if cands[i-1].Bytes < cands[i].Bytes {
			t.Fatalf("candidatos sin ordenar por tamaño: %+v", cands)
		}
	}
	// El duplicado es la copia extra, no la primera, y trae hash.
	dup := grupos["duplicado"][0]
	if filepath.Base(dup.Ruta) != "b-copia.bin" {
		t.Fatalf("duplicado = %s, quiero b-copia.bin (la primera se conserva)", dup.Ruta)
	}
	esperado := sha256.Sum256(relleno(1024, 'x'))
	if dup.Hash != hex.EncodeToString(esperado[:]) {
		t.Fatalf("hash del duplicado = %q, quiero el sha256 completo", dup.Hash)
	}
}

func TestEscanearIDEstable(t *testing.T) {
	raiz := montarArbol(t)
	uno, err := Escanear(context.Background(), []string{raiz}, opcionesChicas())
	if err != nil {
		t.Fatal(err)
	}
	dos, err := Escanear(context.Background(), []string{raiz}, opcionesChicas())
	if err != nil {
		t.Fatal(err)
	}
	if len(uno) != len(dos) {
		t.Fatalf("dos escaneos seguidos difieren: %d y %d", len(uno), len(dos))
	}
	for i := range uno {
		if uno[i].ID != dos[i].ID {
			t.Fatalf("ID inestable en %s: %q y %q", uno[i].Ruta, uno[i].ID, dos[i].ID)
		}
	}
}

func TestPlanDesahogoNoBorra(t *testing.T) {
	raiz := montarArbol(t)
	cands, err := Escanear(context.Background(), []string{raiz}, opcionesChicas())
	if err != nil {
		t.Fatal(err)
	}
	plan := PlanDesahogo(cands, 20, 128)
	for _, quiero := range []string{"90 GB", "Total recuperable", "No se ha borrado ni movido nada", "CONFIRMO MOVER A PAPELERA"} {
		if !strings.Contains(plan, quiero) {
			t.Fatalf("el plan debe mencionar %q:\n%s", quiero, plan)
		}
	}
	if !strings.Contains(plan, cands[0].ID) || !strings.Contains(plan, "1. [") {
		t.Fatalf("el plan debe numerar con ID:\n%s", plan)
	}
	for _, c := range cands {
		if _, err := os.Stat(c.Ruta); err != nil {
			t.Fatalf("el plan tocó %s: %v", c.Ruta, err)
		}
	}
	// Meta general del 15 % fuera de los ~128 GB.
	if plan := PlanDesahogo(cands, 5, 64); !strings.Contains(plan, "15 %") {
		t.Fatalf("con 64 GB la meta es el 15 %% libre:\n%s", plan)
	}
}

func TestEjecutarDesahogoSinFraseNoToca(t *testing.T) {
	raiz := montarArbol(t)
	cands, err := Escanear(context.Background(), []string{raiz}, opcionesChicas())
	if err != nil {
		t.Fatal(err)
	}
	papelera := filepath.Join(raiz, "papelera")
	ids := []string{cands[0].ID}
	for _, frase := range []string{"", "sí, bórralo", "CONFIRMO MOVER A PAPELERA", "confirmo mover a papelera " + ids[0]} {
		movidos, bytesMovidos, err := EjecutarDesahogo(cands, ids, frase, papelera)
		if err == nil {
			t.Fatalf("frase %q no debe mover nada", frase)
		}
		if len(movidos) != 0 || bytesMovidos != 0 {
			t.Fatalf("frase %q movió algo: %+v", frase, movidos)
		}
	}
	if _, err := os.Stat(cands[0].Ruta); err != nil {
		t.Fatalf("sin frase exacta el archivo debe seguir: %v", err)
	}
	if _, err := os.Stat(papelera); !os.IsNotExist(err) {
		t.Fatalf("sin frase exacta ni la papelera se crea, stat dio %v", err)
	}
}

func TestEjecutarDesahogoConFraseMueveAPapelera(t *testing.T) {
	raiz := montarArbol(t)
	cands, err := Escanear(context.Background(), []string{raiz}, opcionesChicas())
	if err != nil {
		t.Fatal(err)
	}
	// Dos ítems, en un orden dado que la frase debe respetar.
	elegidos := []Candidato{cands[1], cands[0]}
	ids := []string{elegidos[0].ID, elegidos[1].ID}
	papelera := filepath.Join(raiz, "papelera")

	// La frase con el orden cambiado no vale y no toca nada.
	if _, _, err := EjecutarDesahogo(cands, ids, "CONFIRMO MOVER A PAPELERA "+ids[1]+","+ids[0], papelera); err == nil {
		t.Fatal("la frase debe llevar los ID en el orden dado")
	}

	frase := "CONFIRMO MOVER A PAPELERA " + strings.Join(ids, ",")
	movidos, bytesMovidos, err := EjecutarDesahogo(cands, ids, frase, papelera)
	if err != nil {
		t.Fatalf("EjecutarDesahogo falló: %v", err)
	}
	if len(movidos) != 2 || bytesMovidos != elegidos[0].Bytes+elegidos[1].Bytes {
		t.Fatalf("movidos = %+v (%d bytes), quiero 2 ítems y %d bytes", movidos, bytesMovidos, elegidos[0].Bytes+elegidos[1].Bytes)
	}
	for _, c := range elegidos {
		if _, err := os.Stat(c.Ruta); !os.IsNotExist(err) {
			t.Fatalf("%s debía salir de su sitio, stat dio %v", c.Ruta, err)
		}
		destino := filepath.Join(papelera, c.ID+"-"+filepath.Base(c.Ruta))
		info, err := os.Stat(destino)
		if err != nil {
			t.Fatalf("destino %s no existe: %v", destino, err)
		}
		if info.Size() != c.Bytes {
			t.Fatalf("destino %s pesa %d, quiero %d", destino, info.Size(), c.Bytes)
		}
	}
	info, err := os.Stat(papelera)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o700 {
		t.Fatalf("papelera con permisos %o, quiero 700", info.Mode().Perm())
	}
}

func TestEjecutarDesahogoAbortaSiCambio(t *testing.T) {
	raiz := montarArbol(t)
	cands, err := Escanear(context.Background(), []string{raiz}, opcionesChicas())
	if err != nil {
		t.Fatal(err)
	}
	objetivo := cands[0]
	// El archivo cambia tras el escaneo: ya no es lo que se confirmó.
	escribir(t, objetivo.Ruta, relleno(4096, 'z'))
	papelera := filepath.Join(raiz, "papelera")
	frase := "CONFIRMO MOVER A PAPELERA " + objetivo.ID
	movidos, _, err := EjecutarDesahogo(cands, []string{objetivo.ID}, frase, papelera)
	if err == nil {
		t.Fatal("un archivo cambiado debe abortar el ítem")
	}
	if len(movidos) != 0 {
		t.Fatalf("no debió moverse nada: %+v", movidos)
	}
	if _, err := os.Stat(objetivo.Ruta); err != nil {
		t.Fatalf("el archivo cambiado debe quedarse donde estaba: %v", err)
	}
}

// ---------------------------------------------------------------------
// Guía ColorOS y tablero.
// ---------------------------------------------------------------------

func TestGuiaColorOS(t *testing.T) {
	guia := GuiaColorOS(Datos{LibreGB: 40, TotalGB: 128, RAMGB: 8, BateriaPct: 70})
	for _, quiero := range []string{"0,5x", "90 Hz", "+2 GB", "Sin restricciones", "Inicio automático",
		"90 GB", "potencia estado", "diagnostica mi celular", "permiso especial"} {
		if !strings.Contains(guia, quiero) {
			t.Fatalf("la guía debe mencionar %q:\n%s", quiero, guia)
		}
	}
	ahogada := GuiaColorOS(Datos{LibreGB: 4, TotalGB: 128, RAMGB: 8, BateriaPct: 70})
	if !strings.Contains(ahogada, "apaga la RAM virtual") {
		t.Fatalf("con el almacenamiento ahogado la RAM virtual se apaga:\n%s", ahogada)
	}
}

func TestTextoPotencia(t *testing.T) {
	texto := TextoPotencia(Entorno{EnLinea: true, BateriaPct: 15, RAMLibreGB: 0.5, AlmacenLibreGB: 8}, false)
	for _, quiero := range []string{"🟢", "🔴", "CHASE_SERVIDOR_URL", "CHASE_SERVIDOR_TOKEN",
		"«potencia mi celular»", "«desahoga mi celular»", "«guía coloros»", "«manda al servidor: ...»"} {
		if !strings.Contains(texto, quiero) {
			t.Fatalf("el tablero debe mencionar %q:\n%s", quiero, texto)
		}
	}
	conServidor := TextoPotencia(Entorno{EnLinea: true, ServidorConfigurado: true, BateriaPct: 90, RAMLibreGB: 4, AlmacenLibreGB: 60}, true)
	if !strings.Contains(conServidor, "Servidor propio: configurado") {
		t.Fatalf("con servidor el tablero lo dice:\n%s", conServidor)
	}
	if strings.Contains(conServidor, "CHASE_SERVIDOR_TOKEN") {
		t.Fatalf("con servidor ya activo no hace falta repetir la activación:\n%s", conServidor)
	}
}

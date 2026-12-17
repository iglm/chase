package offlinesync

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// semanaCampo simula 7 días de campo sin señal: cada día un
// GPX, un KML, un audio y una foto como blobs deterministas.
func semanaCampo(t *testing.T, dir string) []string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	var paths []string
	old := time.Date(2026, 12, 7, 6, 0, 0, 0, time.UTC)
	for dia := 1; dia <= 7; dia++ {
		blobs := map[string][]byte{
			fmt.Sprintf("ruta-dia%d.gpx", dia): []byte(fmt.Sprintf(
				`<?xml version="1.0"?><gpx><trk><name>día %d</name><trkpt lat="4.23" lon="-76.28"/></trk></gpx>`, dia)),
			fmt.Sprintf("lote-dia%d.kml", dia): []byte(fmt.Sprintf(
				`<?xml version="1.0"?><kml><Placemark><name>lote día %d</name></Placemark></kml>`, dia)),
			fmt.Sprintf("nota-dia%d.m4a", dia): append([]byte("\x00\x00\x00\x18ftypM4A "),
				bytes.Repeat([]byte{byte(dia)}, 4096)...),
			fmt.Sprintf("foto-dia%d.jpg", dia): append([]byte("\xff\xd8\xff\xe0JFIF\x00"),
				bytes.Repeat([]byte{byte(100 + dia)}, 8192)...),
		}
		for name, data := range blobs {
			p := filepath.Join(dir, name)
			if err := os.WriteFile(p, data, 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.Chtimes(p, old, old); err != nil {
				t.Fatal(err)
			}
			paths = append(paths, p)
		}
	}
	return paths
}

func dirFiles(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		h, err := hashFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		out[e.Name()] = h
	}
	return out
}

func TestSemanaCampoSyncDobleUnRegistroPorBlob(t *testing.T) {
	root := t.TempDir()
	origDir := filepath.Join(root, "campo")
	paths := semanaCampo(t, origDir)
	if len(paths) != 28 {
		t.Fatalf("semana simulada: %d archivos, quiero 28", len(paths))
	}
	before := dirFiles(t, origDir)

	store, err := Open(filepath.Join(root, "almacen"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range paths {
		e, created, err := store.AddFile(p)
		if err != nil || !created || e.State != Pending {
			t.Fatalf("AddFile %s: %+v created=%v err=%v", p, e, created, err)
		}
	}
	// Tipos de campo clasificados.
	kinds := map[string]int{}
	entries, _ := store.List()
	for _, e := range entries {
		kinds[e.Kind]++
	}
	for _, k := range []string{"gpx", "kml", "audio", "foto"} {
		if kinds[k] != 7 {
			t.Fatalf("kind %s = %d, quiero 7 (%v)", k, kinds[k], kinds)
		}
	}
	if problems, err := store.Verify(); err != nil || len(problems) != 0 {
		t.Fatalf("Verify: %v %v", problems, err)
	}

	destDir := filepath.Join(root, "destino")
	rep, err := store.Sync(DirDestination{Dir: destDir})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Attempted != 28 || rep.Sent != 28 || rep.Failed != 0 || rep.Remaining != 0 {
		t.Fatalf("primer sync: %+v", rep)
	}
	got := dirFiles(t, destDir)
	if len(got) != 28 {
		t.Fatalf("destino con %d archivos, quiero 28", len(got))
	}
	for name, h := range before {
		if got[name] != h {
			t.Fatalf("destino %s huella %s, original %s", name, got[name], h)
		}
	}

	// Sync doble: la segunda corrida no intenta ni escribe nada.
	rep, err = store.Sync(DirDestination{Dir: destDir})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Attempted != 0 || rep.Sent != 0 || rep.Remaining != 0 {
		t.Fatalf("segundo sync debió ser no-op: %+v", rep)
	}
	if after := dirFiles(t, destDir); len(after) != 28 {
		t.Fatalf("tras sync doble destino con %d archivos", len(after))
	}

	// Reconectar y reintentar todo (re-agregar la semana entera):
	// created=false en los 28 y sigue habiendo 1 registro por blob.
	for _, p := range paths {
		if _, created, err := store.AddFile(p); err != nil || created {
			t.Fatalf("re-AddFile %s created=%v err=%v", p, created, err)
		}
	}
	rep, err = store.Sync(DirDestination{Dir: destDir})
	if err != nil || rep.Attempted != 0 {
		t.Fatalf("sync tras reintentos: %+v err=%v", rep, err)
	}
	if after := dirFiles(t, destDir); len(after) != 28 {
		t.Fatalf("tras reintentos destino con %d archivos, quiero 28", len(after))
	}
	st, err := store.Stats()
	if err != nil || st.Sent != 28 || st.Pending != 0 || st.Objects != 28 {
		t.Fatalf("stats: %+v err=%v", st, err)
	}

	// Originales intactos: contenido y fecha sin tocar.
	if after := dirFiles(t, origDir); fmt.Sprint(after) != fmt.Sprint(before) {
		t.Fatal("los originales de campo cambiaron")
	}
	for _, p := range paths {
		fi, err := os.Stat(p)
		if err != nil || fi.ModTime().Year() != 2026 || fi.ModTime().Day() != 7 {
			t.Fatalf("original %s con fecha tocada: %v %v", p, fi, err)
		}
	}
}

func TestConflictoMismoNombreDistintoHashConservaAmbos(t *testing.T) {
	root := t.TempDir()
	destDir := filepath.Join(root, "destino")
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		t.Fatal(err)
	}
	original := []byte("foto que ya estaba en destino")
	if err := os.WriteFile(filepath.Join(destDir, "foto.jpg"), original, 0o644); err != nil {
		t.Fatal(err)
	}

	store, err := Open(filepath.Join(root, "almacen"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	nueva := []byte("foto distinta con el mismo nombre")
	e, created, err := store.Add("foto.jpg", "", nueva)
	if err != nil || !created {
		t.Fatalf("Add: %+v %v %v", e, created, err)
	}
	rep, err := store.Sync(DirDestination{Dir: destDir})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Sent != 1 || rep.Conflicts != 1 || rep.Failed != 0 {
		t.Fatalf("sync con conflicto: %+v", rep)
	}
	files := dirFiles(t, destDir)
	if len(files) != 2 {
		t.Fatalf("destino con %d archivos, quiero ambos conservados: %v", len(files), files)
	}
	// El original del destino quedó intacto, byte a byte.
	got, err := os.ReadFile(filepath.Join(destDir, "foto.jpg"))
	if err != nil || !bytes.Equal(got, original) {
		t.Fatalf("original sobrescrito: %q err=%v", got, err)
	}
	entries, _ := store.List()
	if len(entries) != 1 || entries[0].State != Sent || !entries[0].Conflict ||
		!strings.HasPrefix(entries[0].RemoteName, "foto.") ||
		!strings.HasSuffix(entries[0].RemoteName, ".jpg") {
		t.Fatalf("registro de conflicto: %+v", entries)
	}
	got, err = os.ReadFile(filepath.Join(destDir, entries[0].RemoteName))
	if err != nil || !bytes.Equal(got, nueva) {
		t.Fatalf("copia de conflicto: %q err=%v", got, err)
	}
	// Sync doble tras conflicto: no aparece un tercer archivo.
	if rep, err := store.Sync(DirDestination{Dir: destDir}); err != nil || rep.Attempted != 0 {
		t.Fatalf("segundo sync: %+v %v", rep, err)
	}
	if files := dirFiles(t, destDir); len(files) != 2 {
		t.Fatalf("tras sync doble: %v", files)
	}
}

func TestDosRegistrosMismoNombreDistintoHashAmbosEntregados(t *testing.T) {
	root := t.TempDir()
	store, err := Open(filepath.Join(root, "almacen"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, data := range [][]byte{[]byte("versión uno"), []byte("versión dos distinta")} {
		if _, created, err := store.Add("nota.m4a", "", data); err != nil || !created {
			t.Fatalf("Add: created=%v err=%v", created, err)
		}
	}
	destDir := filepath.Join(root, "destino")
	rep, err := store.Sync(DirDestination{Dir: destDir})
	if err != nil || rep.Sent != 2 || rep.Conflicts != 1 || rep.Remaining != 0 {
		t.Fatalf("sync: %+v err=%v", rep, err)
	}
	if files := dirFiles(t, destDir); len(files) != 2 {
		t.Fatalf("destino: %v", files)
	}
}

// destinoQueEntregaYFalla simula el corte justo después de
// entregar: el archivo llegó pero la confirmación se perdió.
type destinoQueEntregaYFalla struct {
	inner DirDestination
	falla bool
}

func (d *destinoQueEntregaYFalla) Put(name, hash string, data []byte) (PutResult, error) {
	res, err := d.inner.Put(name, hash, data)
	if err == nil && d.falla {
		d.falla = false
		return PutResult{}, errors.New("se cayó la conexión tras entregar")
	}
	return res, err
}

func TestReintentoTrasEntregaSinConfirmarUnSoloRegistro(t *testing.T) {
	root := t.TempDir()
	store, err := Open(filepath.Join(root, "almacen"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.Add("ruta.gpx", "", []byte("<gpx/>")); err != nil {
		t.Fatal(err)
	}
	destDir := filepath.Join(root, "destino")
	dest := &destinoQueEntregaYFalla{inner: DirDestination{Dir: destDir}, falla: true}

	rep, err := store.Sync(dest)
	if err != nil || rep.Failed != 1 || rep.Remaining != 1 {
		t.Fatalf("primer sync: %+v err=%v", rep, err)
	}
	entries, _ := store.List()
	if entries[0].State != Failed || entries[0].Attempts != 1 || entries[0].LastError == "" {
		t.Fatalf("estado tras fallo: %+v", entries[0])
	}
	// Reconecta y reintenta: ya estaba por huella, 1 solo archivo.
	rep, err = store.Sync(dest)
	if err != nil || rep.AlreadyPresent != 1 || rep.Sent != 0 || rep.Remaining != 0 {
		t.Fatalf("reintento: %+v err=%v", rep, err)
	}
	if files := dirFiles(t, destDir); len(files) != 1 {
		t.Fatalf("destino duplicado: %v", files)
	}
	entries, _ = store.List()
	if entries[0].State != Sent || entries[0].Attempts != 2 || entries[0].RemoteName != "ruta.gpx" {
		t.Fatalf("estado final: %+v", entries[0])
	}
}

func TestSendingHuerfanoSeRecuperaAlReabrir(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "almacen")
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	store, err := Open(dir, Options{SendLease: time.Minute, Now: func() time.Time { return now }})
	if err != nil {
		t.Fatal(err)
	}
	e, _, err := store.Add("lote.kml", "", []byte("<kml/>"))
	if err != nil {
		t.Fatal(err)
	}
	// Simula muerte del proceso a mitad de entrega: sending
	// persistido y nunca confirmado.
	if err := store.finish(e.ID, Sending, PutResult{}, nil); err != nil {
		t.Fatal(err)
	}
	// Reabrir con el arriendo fresco: se respeta, no se reclama.
	now = now.Add(30 * time.Second)
	store, err = Open(dir, Options{SendLease: time.Minute, Now: func() time.Time { return now }})
	if err != nil {
		t.Fatal(err)
	}
	if entries, _ := store.List(); entries[0].State != Sending {
		t.Fatalf("sending fresco no debió recuperarse: %+v", entries[0])
	}
	// Arriendo vencido: vuelve a pending y el sync lo entrega 1 vez.
	now = now.Add(2 * time.Minute)
	store, err = Open(dir, Options{SendLease: time.Minute, Now: func() time.Time { return now }})
	if err != nil {
		t.Fatal(err)
	}
	if entries, _ := store.List(); entries[0].State != Pending {
		t.Fatalf("sending huérfano debió volver a pending: %+v", entries[0])
	}
	destDir := filepath.Join(root, "destino")
	rep, err := store.Sync(DirDestination{Dir: destDir})
	if err != nil || rep.Sent != 1 || rep.Remaining != 0 {
		t.Fatalf("sync tras recuperación: %+v err=%v", rep, err)
	}
	if files := dirFiles(t, destDir); len(files) != 1 {
		t.Fatalf("destino: %v", files)
	}
}

func TestConcurrenciaAddYSyncSinDuplicados(t *testing.T) {
	root := t.TempDir()
	store, err := Open(filepath.Join(root, "almacen"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	data := []byte("misma foto desde ocho goroutines")
	var wg sync.WaitGroup
	created := make(chan bool, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, c, err := store.Add("foto.jpg", "", data)
			if err != nil {
				t.Error(err)
				return
			}
			created <- c
		}()
	}
	wg.Wait()
	close(created)
	n := 0
	for c := range created {
		if c {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("created=%d veces, quiero exactamente 1", n)
	}
	destDir := filepath.Join(root, "destino")
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := store.Sync(DirDestination{Dir: destDir}); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if files := dirFiles(t, destDir); len(files) != 1 {
		t.Fatalf("destino tras syncs concurrentes: %v", files)
	}
	if st, _ := store.Stats(); st.Sent != 1 || st.Objects != 1 {
		t.Fatalf("stats: %+v", st)
	}
}

func TestMismoContenidoDistintoNombreUnObjeto(t *testing.T) {
	root := t.TempDir()
	store, err := Open(filepath.Join(root, "almacen"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	data := []byte("mismo blob, dos nombres")
	for _, name := range []string{"a.gpx", "b.gpx"} {
		if _, created, err := store.Add(name, "", data); err != nil || !created {
			t.Fatalf("Add %s created=%v err=%v", name, created, err)
		}
	}
	st, err := store.Stats()
	if err != nil || st.Objects != 1 || st.Pending != 2 {
		t.Fatalf("stats: %+v err=%v", st, err)
	}
	objs, err := os.ReadDir(filepath.Join(root, "almacen", "objects"))
	if err != nil || len(objs) != 1 {
		t.Fatalf("objetos en disco: %v err=%v", objs, err)
	}
}

func TestObjetoCorruptoSeDeclaraNoSeEntregaNiSePisa(t *testing.T) {
	root := t.TempDir()
	store, err := Open(filepath.Join(root, "almacen"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	e, _, err := store.Add("ruta.gpx", "", []byte("<gpx>bueno</gpx>"))
	if err != nil {
		t.Fatal(err)
	}
	objPath := filepath.Join(root, "almacen", "objects", e.Hash)
	if err := os.WriteFile(objPath, []byte("<gpx>corrupto</gpx>"), 0o600); err != nil {
		t.Fatal(err)
	}
	if problems, err := store.Verify(); err != nil || len(problems) != 1 {
		t.Fatalf("Verify debió declarar el corrupto: %v err=%v", problems, err)
	}
	destDir := filepath.Join(root, "destino")
	rep, err := store.Sync(DirDestination{Dir: destDir})
	if err != nil || rep.Failed != 1 || rep.Sent != 0 {
		t.Fatalf("sync con corrupto: %+v err=%v", rep, err)
	}
	if _, err := os.Stat(destDir); !os.IsNotExist(err) {
		if files := dirFiles(t, destDir); len(files) != 0 {
			t.Fatalf("se entregó el corrupto: %v", files)
		}
	}
	// Re-agregar el contenido bueno no pisa el objeto corrupto:
	// se declara el error en vez de sobrescribir en silencio.
	if _, _, err := store.Add("ruta.gpx", "", []byte("<gpx>bueno</gpx>")); err == nil {
		t.Fatal("Add debió declarar el objeto corrupto")
	}
	got, _ := os.ReadFile(objPath)
	if string(got) != "<gpx>corrupto</gpx>" {
		t.Fatalf("objeto sobrescrito: %q", got)
	}
}

func TestNombresInvalidosRechazados(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "almacen"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"", "..", "../foto.jpg", "sub/foto.jpg", `sub\foto.jpg`} {
		if _, _, err := store.Add(name, "", []byte("x")); err == nil {
			t.Fatalf("Add %q debió rechazarse", name)
		}
	}
	if _, err := (DirDestination{Dir: t.TempDir()}).Put("../foto.jpg", HashOf([]byte("x")), []byte("x")); err == nil {
		t.Fatal("Put con ruta debió rechazarse")
	}
}

package archivos

import (
	"archive/tar"
	"archive/zip"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestListarPaginadoYCancelado(t *testing.T) {
	dir := t.TempDir()
	for i := 0; i < 2500; i++ {
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("f-%04d.txt", i)), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := Listar(context.Background(), dir, 0, 100)
	if err != nil || len(p.Entradas) != 100 || p.Total != 2500 || p.Completo {
		t.Fatalf("pagina=%+v err=%v", p, err)
	}
	p2, err := Listar(context.Background(), dir, p.Siguiente, 5000)
	if err != nil || !p2.Completo || len(p2.Entradas) != 2400 {
		t.Fatalf("pagina2=%d completo=%v err=%v", len(p2.Entradas), p2.Completo, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Listar(ctx, dir, 0, 10); err == nil {
		t.Fatal("cancelado debe fallar")
	}
}

func TestVistaPreviaLimitesYEnlace(t *testing.T) {
	dir := t.TempDir()
	ruta := filepath.Join(dir, "áé-ñ.txt")
	os.WriteFile(ruta, []byte(strings.Repeat("hola ", 100)), 0o644)
	p, err := VistaPrevia(ruta, 10)
	if err != nil || p.Bytes != 10 || !p.Truncado || p.SHA256 == "" {
		t.Fatalf("previa=%+v err=%v", p, err)
	}
	enlace := filepath.Join(dir, "enlace.txt")
	if err := os.Symlink(ruta, enlace); err == nil {
		if _, err := VistaPrevia(enlace, 10); err == nil {
			t.Fatal("enlace no debe seguirse")
		}
	}
}

func TestArchivoSeguroYPeligroso(t *testing.T) {
	dir := t.TempDir()
	bueno := filepath.Join(dir, "bueno.zip")
	f, _ := os.Create(bueno)
	zw := zip.NewWriter(f)
	w, _ := zw.Create("carpeta/nota.txt")
	w.Write([]byte("hola"))
	zw.Close()
	f.Close()
	entradas, err := ListarArchivo(bueno)
	if err != nil || len(entradas) != 1 {
		t.Fatalf("entradas=%v err=%v", entradas, err)
	}
	malo := filepath.Join(dir, "malo.zip")
	f, _ = os.Create(malo)
	zw = zip.NewWriter(f)
	w, _ = zw.Create("../escape.txt")
	w.Write([]byte("x"))
	zw.Close()
	f.Close()
	if _, err := ListarArchivo(malo); err == nil {
		t.Fatal("zip ../ debe rechazarse")
	}
	tarRuta := filepath.Join(dir, "malo.tar")
	f, _ = os.Create(tarRuta)
	tw := tar.NewWriter(f)
	tw.WriteHeader(&tar.Header{Name: "enlace", Typeflag: tar.TypeSymlink, Linkname: "/etc/passwd"})
	tw.Close()
	f.Close()
	if _, err := ListarArchivo(tarRuta); err == nil {
		t.Fatal("tar con enlace debe rechazarse")
	}
}

func TestCopiaConflictoCuarentenaRestaurar(t *testing.T) {
	dir := t.TempDir()
	origen := filepath.Join(dir, "origen.txt")
	destino := filepath.Join(dir, "sub", "destino.txt")
	os.WriteFile(origen, []byte("contenido"), 0o644)
	plan, err := PlanearCopia(origen, destino, false)
	if err != nil || plan.Conflicto || plan.SHA256 == "" {
		t.Fatalf("plan=%+v err=%v", plan, err)
	}
	rec, err := AplicarCopia(context.Background(), plan, false)
	if err != nil || !rec.Aplicado || len(rec.Efectos) != 1 {
		t.Fatalf("rec=%+v err=%v", rec, err)
	}
	plan2, _ := PlanearCopia(origen, destino, false)
	if !plan2.Conflicto {
		t.Fatal("segunda copia debe marcar conflicto")
	}
	if _, err := AplicarCopia(context.Background(), plan2, false); err == nil {
		t.Fatal("conflicto sin sobrescribir debe fallar")
	}
	cuar := filepath.Join(dir, "cuarentena")
	rec, err = Cuarentena(destino, cuar)
	if err != nil || len(rec.Efectos) == 0 {
		t.Fatalf("cuarentena=%+v err=%v", rec, err)
	}
	if _, err := os.Stat(destino); !os.IsNotExist(err) {
		t.Fatal("destino debio salir a cuarentena")
	}
	rutaCuar := rec.Efectos[0].Destino
	if _, err := Restaurar(rutaCuar); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(destino)
	if string(b) != "contenido" {
		t.Fatalf("restaurado=%q", b)
	}
}

func TestRenombradoMasivoDeshacerYBusqueda(t *testing.T) {
	dir := t.TempDir()
	var rutas []string
	for _, n := range []string{"foto-1.jpg", "foto-2.jpg", "nota.txt"} {
		r := filepath.Join(dir, n)
		os.WriteFile(r, []byte("x"), 0o644)
		rutas = append(rutas, r)
	}
	plan := PlanRenombradoMasivo(rutas[:2], "foto", "campo", "2026-", "-ok")
	rec, err := AplicarRenombrado(plan)
	if err != nil || len(rec.Efectos) != 2 {
		t.Fatalf("rec=%+v err=%v", rec, err)
	}
	res, err := BuscarPorNombre(context.Background(), dir, "campo", 10)
	if err != nil || len(res.Coincidencias) != 2 || res.Mirados == 0 || res.Cobertura == "" {
		t.Fatalf("busqueda=%+v err=%v", res, err)
	}
	if _, err := DeshacerRenombrado(rec); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(rutas[0]); err != nil {
		t.Fatal("deshacer debio restaurar nombre")
	}
}

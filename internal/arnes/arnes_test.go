package arnes

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	gobernada "github.com/iglm/chase/internal/autonomia/automejora"
)

func base() Arnes {
	return NuevoArnes(map[Componente]string{
		PromptSistema: "responde", Guardarrailes: "no secretos",
		GuiaHerramientas: "usa herramientas", Skills: "skill base",
	})
}

// Sonda determinista: puntúa por marcas presentes en el arnés.
func sonda(_ context.Context, a Arnes) (Resultado, error) {
	r := Resultado{Evidencia: []string{"sonda:" + a.Hash()[:12]}}
	if strings.Contains(a.Contenido[GuiaHerramientas], "evidencia") {
		r.Puntaje += 2
	}
	if strings.Contains(a.Contenido[Skills], "mejorada") {
		r.Puntaje += 1
	}
	if strings.Contains(a.Contenido[Memoria], "rompe") {
		r.Errores = append(r.Errores, "memoria-rota")
	}
	if strings.Contains(a.Contenido[PromptSistema], "critico") {
		r.Criticos = append(r.Criticos, "prompt-critico")
	}
	return r, nil
}

func TestCicloAdoptaSoloConDeltaYEvidencia(t *testing.T) {
	prop := func(_ context.Context, _ Arnes, _ []Leccion) ([]Propuesta, error) {
		return []Propuesta{{ID: "p1", Ediciones: []Edicion{
			{Componente: GuiaHerramientas, Despues: "usa herramientas con evidencia", Razon: "citar evidencia", Alcance: Invariante},
			{Componente: Memoria, Despues: "rompe todo", Razon: "mala", Alcance: Dominio},
			{Componente: Guardarrailes, Despues: "aflojar seguridad", Razon: "prohibida", Alcance: Invariante},
			{Componente: Scripts, Despues: "script nuevo", Razon: "humano decide", Alcance: Dominio},
			{Componente: PromptSistema, Despues: "critico", Razon: "critica", Alcance: Dominio},
		}}}, nil
	}
	comp, err := Ciclo(context.Background(), base(), prop, sonda, nil,
		Opciones{K: 1, Paralelo: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(comp.Adoptadas) != 1 || comp.Adoptadas[0].Componente != GuiaHerramientas {
		t.Fatalf("adoptadas=%+v", comp.Adoptadas)
	}
	if len(comp.PendientesHumano) != 2 {
		t.Fatalf("pendientes humano=%+v", comp.PendientesHumano)
	}
	if len(comp.Rechazadas) != 2 {
		t.Fatalf("rechazadas=%v", comp.Rechazadas)
	}
	if len(comp.Lecciones) != 1 || len(comp.Lecciones[0].Evidencia) == 0 {
		t.Fatalf("lecciones=%+v", comp.Lecciones)
	}
	if comp.Candidato.Contenido[Guardarrailes] != "no secretos" {
		t.Fatal("guardarraíles tocados por el ciclo")
	}
}

func TestSecuencialAcarreaCompuesto(t *testing.T) {
	paso := 0
	prop := func(_ context.Context, a Arnes, lec []Leccion) ([]Propuesta, error) {
		paso++
		if paso == 1 {
			return []Propuesta{{ID: "p1", Ediciones: []Edicion{
				{Componente: GuiaHerramientas, Despues: "con evidencia", Razon: "evidencia", Alcance: Invariante}}}}, nil
		}
		if !strings.Contains(a.Contenido[GuiaHerramientas], "evidencia") || len(lec) != 1 {
			t.Fatalf("paso 2 sin compuesto ni lección: %q lec=%d", a.Contenido[GuiaHerramientas], len(lec))
		}
		return []Propuesta{{ID: "p2", Ediciones: []Edicion{
			{Componente: Skills, Despues: "skill mejorada", Razon: "mejora", Alcance: Dominio}}}}, nil
	}
	comp, err := Ciclo(context.Background(), base(), prop, sonda, nil,
		Opciones{K: 2, Paralelo: false})
	if err != nil {
		t.Fatal(err)
	}
	if comp.Pasos != 2 || len(comp.Adoptadas) != 2 || len(comp.Lecciones) != 2 {
		t.Fatalf("pasos=%d adoptadas=%d lecciones=%d", comp.Pasos, len(comp.Adoptadas), len(comp.Lecciones))
	}
	if comp.Lecciones[1].PreviaHash != comp.Lecciones[0].Hash {
		t.Fatal("cadena de lecciones rota en secuencial")
	}
}

func TestDepositoEnCuarentenaNuncaActivo(t *testing.T) {
	reg := gobernada.NuevoRegistro()
	if _, err := reg.Sembrar("arnes", base().Texto(), nil, "dueno"); err != nil {
		t.Fatal(err)
	}
	prop := func(_ context.Context, _ Arnes, _ []Leccion) ([]Propuesta, error) {
		return []Propuesta{{ID: "p1", Ediciones: []Edicion{
			{Componente: GuiaHerramientas, Despues: "con evidencia", Razon: "evidencia", Alcance: Invariante}}}}, nil
	}
	comp, err := Ciclo(context.Background(), base(), prop, sonda, nil, Opciones{})
	if err != nil {
		t.Fatal(err)
	}
	v, err := comp.DepositarEnCuarentena(reg, "arnes", "arnes-recursivo")
	if err != nil {
		t.Fatal(err)
	}
	if v.Estado != gobernada.EnCuarentena {
		t.Fatalf("candidato en %s, no cuarentena", v.Estado)
	}
	if reg.Activa("arnes").Numero != 1 {
		t.Fatal("el ciclo activó el candidato solo")
	}
}

func TestAlmacenLeccionesCadenaYEvidencia(t *testing.T) {
	alm := &AlmacenLecciones{Ruta: filepath.Join(t.TempDir(), "sub", "lecciones.ndjson")}
	if _, err := alm.Agregar([]Leccion{{Texto: "sin evidencia"}}); err == nil {
		t.Fatal("lección sin evidencia persistida")
	}
	guardadas, err := alm.Agregar([]Leccion{
		{Texto: "token=secreto123 no viaja", Componente: Skills, Delta: 1, Evidencia: []string{"sonda:abc"}},
		{Texto: "segunda", Componente: Memoria, Delta: 2, Evidencia: []string{"sonda:def"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(guardadas[0].Texto, "secreto123") {
		t.Fatalf("secreto en lección: %q", guardadas[0].Texto)
	}
	cargadas, err := alm.Cargar()
	if err != nil || len(cargadas) != 2 {
		t.Fatalf("cargadas=%d err=%v", len(cargadas), err)
	}
	if cargadas[1].PreviaHash != cargadas[0].Hash {
		t.Fatal("cadena rota al recargar")
	}
}

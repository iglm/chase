package permisos

import "testing"

func TestLeerSinEnviarYcadena(t *testing.T) {
	a := NuevoAuditor(PoliticaPorDefecto())
	a.RegistrarHerramienta("correo.leer", Lectura)
	a.RegistrarHerramienta("correo.enviar", Externa)
	a.RegistrarHerramienta("publicar", Externa)
	if d := a.Autorizar("ana", "editor", "correo.leer"); !d.Permitida {
		t.Fatal("editor debe leer", d)
	}
	if d := a.Autorizar("ana", "editor", "correo.enviar"); d.Permitida {
		t.Fatal("editor no debe enviar (preparar sin publicar)")
	}
	if d := a.Autorizar("ana", "dueno", "publicar"); !d.Permitida {
		t.Fatal("dueño publica")
	}
	if d := a.Autorizar("ana", "dueno", "herramienta.rara"); d.Permitida {
		t.Fatal("no registrada = fail-closed")
	}
	reg := a.Registro()
	if !VerificarCadena(reg) {
		t.Fatal("cadena íntegra")
	}
	reg[1].Permitida = true // reescribir historia
	if VerificarCadena(reg) {
		t.Fatal("cadena adulterada no detectada")
	}
}

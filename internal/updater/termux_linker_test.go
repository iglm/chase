package updater

import (
	"path/filepath"
	"strings"
	"testing"
)

// Caso real de Lucas (2026-12-21, Reno7 Termux): /update resolvió
// el ejecutable como /apex/com.android.runtime/bin/linker64 e
// intentó crear el respaldo .chase-prev en /apex (solo lectura).
// El destino debe ser la ruta escribible de Termux, jamás /apex.
func TestResolverDestinoLinkerAndroid(t *testing.T) {
	t.Setenv("PREFIX", "/data/data/com.termux/files/usr")
	got := resolverDestino("/apex/com.android.runtime/bin/linker64", "chase")
	want := "/data/data/com.termux/files/usr/bin/chase"
	if got != want {
		t.Fatalf("resolverDestino linker = %q, esperaba %q", got, want)
	}
	if esRutaSistemaAndroid(got) {
		t.Fatalf("destino en ruta del sistema: %q", got)
	}
}

func TestResolverDestinoArgv0Escribible(t *testing.T) {
	t.Setenv("PREFIX", "/data/data/com.termux/files/usr")
	got := resolverDestino("/apex/com.android.runtime/bin/linker64",
		"/data/data/com.termux/files/home/go/bin/chase")
	if got != "/data/data/com.termux/files/home/go/bin/chase" {
		t.Fatalf("resolverDestino argv0 = %q", got)
	}
}

func TestResolverDestinoNormalIntacto(t *testing.T) {
	got := resolverDestino("/home/lucas/.local/bin/chase", "chase")
	if got != "/home/lucas/.local/bin/chase" {
		t.Fatalf("resolverDestino normal = %q", got)
	}
	for _, p := range []string{
		"/system/bin/linker64", "/vendor/bin/chase",
		"/apex/com.android.runtime/bin/linker32",
	} {
		if !esRutaSistemaAndroid(p) {
			t.Errorf("esRutaSistemaAndroid(%q)=false", p)
		}
	}
	if esRutaSistemaAndroid(filepath.Join("/data/data/com.termux/files/usr/bin/chase")) {
		t.Error("ruta Termux marcada como sistema")
	}
	if strings.Contains(destinoEscribibleTermux(), "/apex") {
		t.Error("destino Termux en /apex")
	}
}

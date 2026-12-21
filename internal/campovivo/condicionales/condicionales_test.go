package condicionales

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"
)

type runnerFalso struct{ llamado bool }

func (r *runnerFalso) Ejecutar(ctx context.Context, binario string, args []string) ([]byte, error) {
	r.llamado = true
	return []byte("salida del motor declarado"), nil
}

func TestPuertaSinActivoMotorFuera(t *testing.T) {
	p := Puerta{} // sin manifiesto: todo fuera, solo contrato
	for _, c := range Declaradas() {
		if dentro, razon := p.Estado(c.Capacidad); dentro || razon == "" {
			t.Fatalf("%s debería estar fuera con razón, dentro=%v razon=%q", c.Capacidad, dentro, razon)
		}
	}
	// Entrada válida pero motor fuera: ErrMotorFuera, sin salida fingida.
	_, err := p.Ejecutar(context.Background(), WhisperASR,
		map[string]string{"audio": "nota.wav", "idioma": "es"}, "whisper", nil)
	if !errors.Is(err, ErrMotorFuera) {
		t.Fatalf("esperado ErrMotorFuera, dado %v", err)
	}
	// Entrada inválida se rechaza antes, con razón del contrato.
	if _, err := p.Ejecutar(context.Background(), WhisperASR,
		map[string]string{"audio": "nota.mp3"}, "whisper", nil); err == nil || errors.Is(err, ErrMotorFuera) {
		t.Fatalf("audio no wav debe fallar por contrato, dado %v", err)
	}
	if _, err := p.Ejecutar(context.Background(), WhatsApp,
		map[string]string{"mensaje": "hola"}, "raquel", nil); err == nil {
		t.Fatal("WhatsApp sin identidad IA declarada debe fallar")
	}
	if _, err := p.Ejecutar(context.Background(), Modbus,
		map[string]string{"esclavo": "300", "funcion": "3", "registro": "40001"}, "modbus", nil); err == nil {
		t.Fatal("esclavo Modbus 300 debe fallar")
	}
	if len(Declaradas()) != 9 {
		t.Fatalf("condicionales declaradas = %d, esperadas 9", len(Declaradas()))
	}
}

func TestManifiestoFirmado(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	activo := []byte("binario sintético del motor")
	h := sha256.Sum256(activo)
	m := Manifiesto{
		Nombre: "whisper-sintetico", Version: "0.0.1",
		Capacidades: []Capacidad{WhisperASR},
		SHA256:      hex.EncodeToString(h[:]), Licencia: "MIT",
	}
	// Sin firma: fuera.
	if err := m.Verificar(pub, activo); err == nil {
		t.Fatal("manifiesto sin firma debe fallar")
	}
	if err := m.Firmar(priv); err != nil {
		t.Fatal(err)
	}
	if err := m.Verificar(pub, activo); err != nil {
		t.Fatalf("manifiesto firmado debe verificar: %v", err)
	}
	// Activo alterado: hash no coincide.
	if err := m.Verificar(pub, []byte("otro binario")); err == nil {
		t.Fatal("activo alterado debe fallar")
	}
	// Capacidad no declarada en el manifiesto no pasa la puerta.
	rf := &runnerFalso{}
	p := Puerta{Manifiesto: &m, Verificado: true, Runner: rf}
	if dentro, _ := p.Estado(PiperTTS); dentro {
		t.Fatal("piper no está en este manifiesto")
	}
	out, err := p.Ejecutar(context.Background(), WhisperASR,
		map[string]string{"audio": "nota.wav", "idioma": "es"}, "whisper-declarado", []string{"nota.wav"})
	if err != nil || !rf.llamado || string(out) == "" {
		t.Fatalf("ejecución con puerta dentro: out=%q err=%v", out, err)
	}
	// Manifiesto presente pero sin verificar: fuera aunque haya runner.
	p2 := Puerta{Manifiesto: &m, Verificado: false, Runner: rf}
	if _, err := p2.Ejecutar(context.Background(), WhisperASR,
		map[string]string{"audio": "nota.wav"}, "whisper", nil); !errors.Is(err, ErrMotorFuera) {
		t.Fatalf("sin verificar debe ser ErrMotorFuera, dado %v", err)
	}
}

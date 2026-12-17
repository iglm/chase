package tramo150audio

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
	"strings"
	"testing"
	"time"
)

func TestVoiceNoteIntent(t *testing.T) {
	n, err := ClassifyVoiceNote("telegram", "ogg", []byte("x"), "calcula 17 por 24 más 5", time.Now())
	if err != nil || n.Intent != "calculo" || n.ReplyMode != "voz" || n.AudioSHA == "" {
		t.Fatalf("%+v %v", n, err)
	}
	if _, err := ClassifyVoiceNote("telegram", "exe", nil, "hola", time.Now()); err == nil {
		t.Fatal("formato malo aceptado")
	}
}

func TestWhisperPickAndHash(t *testing.T) {
	m, err := PickWhisper(2048)
	if err != nil || m.Name != "base" {
		t.Fatalf("%+v %v", m, err)
	}
	if _, err := PickWhisper(256); err == nil {
		t.Fatal("RAM insuficiente aceptada")
	}
	sum := sha256.Sum256([]byte("modelo"))
	if err := VerifySHA256(strings.NewReader("modelo"), hex.EncodeToString(sum[:])); err != nil {
		t.Fatal(err)
	}
	if err := VerifySHA256(strings.NewReader("otro"), hex.EncodeToString(sum[:])); err == nil {
		t.Fatal("hash malo aceptado")
	}
}

func TestChunkAndMinutes(t *testing.T) {
	ch := ChunkForTTS("Primera frase corta. Segunda frase también corta. Tercera.", 40)
	if len(ch) < 2 {
		t.Fatalf("%v", ch)
	}
	for _, c := range ch {
		if len([]rune(c)) > 40 {
			t.Fatalf("chunk largo: %q", c)
		}
	}
	segs := []Segment{{time.Minute, "A", "Acordamos fertilizar el lote 3"},
		{2 * time.Minute, "B", "Tarea: comprar 50 kg de urea"},
		{3 * time.Minute, "A", "charla sin datos"}}
	md := MinutesMarkdown(segs)
	if !strings.Contains(md, "00:01:00") || !strings.Contains(md, "acuerdo") || strings.Contains(md, "charla") {
		t.Fatal(md)
	}
}

func TestSoundAndCleanup(t *testing.T) {
	sine := make([]float64, 8000)
	for i := range sine {
		sine[i] = 0.5 * math.Sin(2*math.Pi*100*float64(i)/8000)
	}
	f := AnalyzePCM(sine, 8000)
	if label, _ := LabelSound(f); label != "motor_o_bomba" {
		t.Fatalf("%s %+v", label, f)
	}
	n := Normalize([]float64{0.1, -0.2}, 0.95)
	if math.Abs(n[1]+0.95) > 1e-9 {
		t.Fatalf("%v", n)
	}
	tr := TrimSilence([]float64{0, 0.001, 0.5, 0.6, 0}, 0.01)
	if len(tr) != 2 {
		t.Fatalf("%v", tr)
	}
}

func TestSubtitlesAndRedaction(t *testing.T) {
	cues := []Cue{{0, 1500 * time.Millisecond, "Hola"}}
	if !strings.Contains(SRT(cues), "00:00:00,000 --> 00:00:01,500") {
		t.Fatal(SRT(cues))
	}
	if !strings.HasPrefix(VTT(cues), "WEBVTT") {
		t.Fatal(VTT(cues))
	}
	out, n := RedactDictated("llámame al 300 123 4567, cédula 1234567890")
	if n != 2 || strings.Contains(out, "300") || strings.Contains(out, "1234567890") {
		t.Fatalf("%q %d", out, n)
	}
	if ConsequentialAllowed(true, false) {
		t.Fatal("voz sola autorizó acción consecuente")
	}
}

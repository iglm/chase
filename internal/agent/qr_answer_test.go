package agent

import ("os"; "strings"; "testing")
func TestQRAnswerGeneratesRealPNG(t *testing.T) {
 a := &Agent{Cerebro: t.TempDir()}
 rep, ok := a.qrAnswer("puedes generar códigos QR?")
 if !ok || len(rep.Files) != 1 { t.Fatalf("sin QR: %+v ok=%v", rep, ok) }
 b, err := os.ReadFile(rep.Files[0]); if err != nil { t.Fatal(err) }
 if len(b) < 500 || string(b[:4]) != "\x89PNG" { t.Fatalf("no es PNG real: %d bytes", len(b)) }
 if strings.Contains(strings.ToLower(rep.Text), "python") && !strings.Contains(rep.Text, "sin Python") { t.Fatal(rep.Text) }
 rep, ok = a.qrAnswer("genera un QR para https://lucasmateo.cloud")
 if !ok || !strings.Contains(rep.Text, "lucasmateo.cloud") { t.Fatal(rep.Text) }
}

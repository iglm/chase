package agent

import (
 "fmt"
 "os"
 "path/filepath"
 "regexp"
 "strings"
 "time"

 qrcode "github.com/skip2/go-qrcode"
)

// QR local en Go compilado (Lucas 2026-12-17): Chase genera el
// código él mismo, a 0 tokens, sin Python, sin web y sin devolver
// el trabajo. Go primero siempre; Python solo si Go no puede y
// justificándolo, nunca como primera respuesta.
var qrIntentRe = regexp.MustCompile(`(?i)\b(qr|código qr|codigo qr)\b`)
var qrURLRe = regexp.MustCompile(`https?://[^\s"'<>]+|www\.[^\s"'<>]+`)

func (a *Agent) qrAnswer(msg string) (Reply, bool) {
 low := strings.ToLower(msg)
 if !qrIntentRe.MatchString(low) {
  return Reply{}, false
 }
 if !(strings.Contains(low, "gener") || strings.Contains(low, "crea") || strings.Contains(low, "haz") || strings.Contains(low, "hace") || strings.Contains(low, "puedes") || strings.Contains(low, "quiero") || strings.Contains(low, "necesito") || strings.Contains(low, "dame")) {
  return Reply{}, false
 }
 content := ""
 if m := qrURLRe.FindString(msg); m != "" {
  content = strings.TrimRight(m, ".,;)")
  if strings.HasPrefix(content, "www.") { content = "https://" + content }
 } else if i := strings.Index(msg, ":"); i >= 0 && len(strings.TrimSpace(msg[i+1:])) > 2 {
  content = strings.TrimSpace(msg[i+1:])
  content = strings.Trim(content, "\"'«»")
 } else if m := regexp.MustCompile(`(?i)(?:para|con el texto|que diga)\s+(.+)$`).FindStringSubmatch(strings.TrimSpace(msg)); m != nil {
  content = strings.Trim(strings.TrimSpace(m[1]), "\"'«»?.")
 }
 demo := false
 if content == "" {
  content = "https://chase.lucasmateo.cloud"
  demo = true
 }
 if len([]rune(content)) > 1200 {
  return Reply{Text: "Ese contenido es demasiado largo para un QR legible. Acórtalo o dime el enlace/texto corto y lo genero aquí mismo en Go.", Route: "tool"}, true
 }
 png, err := qrcode.Encode(content, qrcode.Medium, 1024)
 if err != nil {
  return Reply{Text: "No pude generar ese QR en Go: " + err.Error() + ". Prueba con un texto o enlace más corto.", Route: "tool"}, true
 }
 dir := a.Cerebro
 if dir == "" { dir = "." }
 dir = filepath.Join(dir, "qr")
 if err := os.MkdirAll(dir, 0o755); err != nil {
  return Reply{Text: "Generé el QR pero no pude guardarlo: " + err.Error(), Route: "tool"}, true
 }
 name := "qr-" + time.Now().Format("20060102-150405") + ".png"
 path := filepath.Join(dir, name)
 for i := 2; ; i++ {
  f, ferr := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
  if ferr == nil {
   _, werr := f.Write(png); cerr := f.Close()
   if werr != nil { return Reply{Text: "No pude guardar el QR: " + werr.Error(), Route: "tool"}, true }
   if cerr != nil { return Reply{Text: "No pude cerrar el QR: " + cerr.Error(), Route: "tool"}, true }
   break
  }
  if !os.IsExist(ferr) { return Reply{Text: "No pude guardar el QR: " + ferr.Error(), Route: "tool"}, true }
  path = filepath.Join(dir, fmt.Sprintf("qr-%s-%d.png", time.Now().Format("20060102-150405"), i))
 }
 txt := fmt.Sprintf("Listo 🐶. QR generado aquí mismo en Go compilado, a 0 tokens, sin Python ni web.\nContenido: %s\nImagen PNG: %s", content, path)
 if demo {
  txt += "\nEse es de muestra hacia Chase. Dime «genera un QR para <enlace o texto>» y te entrego el tuyo de una."
 }
 return Reply{Text: txt, Route: "tool", Files: []string{path}}, true
}

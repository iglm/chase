package telegram

// Entrega de documentos generados por Chase (Excel real de
// crear_excel, Lucas 2026-12-19): sendDocument multipart con el
// archivo adjunto de verdad, nunca la ruta pegada en el texto.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"os"
	"path/filepath"
	"strconv"

	"github.com/iglm/chase/internal/agent"
	"github.com/iglm/chase/internal/efectos"
)

// sendReply entrega el texto y luego cada archivo adjunto como
// documento. Si un archivo falla, lo declara en el chat en vez de
// fingir que llegó.
func (b *Bot) sendReply(chatID int64, rep agent.Reply) {
	if rep.Text != "" {
		b.send(chatID, rep.Text)
	}
	for _, f := range rep.Files {
		if err := b.sendDocument(chatID, f); err != nil {
			b.log.Printf("sendDocument %s: %v", f.Name, err)
			b.send(chatID, "📎 Generé «"+f.Name+"» pero Telegram no me dejó adjuntarlo ahora ("+err.Error()+"). Quedó guardado en "+f.Path)
		}
	}
}

func (b *Bot) sendDocument(chatID int64, f agent.ReplyFile) error {
	data, err := os.ReadFile(f.Path)
	if err != nil {
		return fmt.Errorf("archivo no legible")
	}
	if len(data) == 0 || len(data) > 49<<20 {
		return fmt.Errorf("archivo fuera del tamaño que Telegram acepta")
	}
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	_ = mw.WriteField("chat_id", strconv.FormatInt(chatID, 10))
	if f.Caption != "" {
		caption := f.Caption
		if r := []rune(caption); len(r) > 1000 {
			caption = string(r[:1000])
		}
		_ = mw.WriteField("caption", caption)
	}
	hdr := make(textproto.MIMEHeader)
	name := filepath.Base(f.Name)
	hdr.Set("Content-Disposition", fmt.Sprintf(`form-data; name="document"; filename="%s"`, name))
	hdr.Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	part, err := mw.CreatePart(hdr)
	if err != nil {
		return err
	}
	if _, err := part.Write(data); err != nil {
		return err
	}
	if err := mw.Close(); err != nil {
		return err
	}
	url := b.cfg.APIBase + "/bot" + b.cfg.Token + "/sendDocument"
	enviar := func() error {
		// Contexto real del canal (Frente C) dentro del cierre que
		// el WAL de efectos (Frente B) despacha una sola vez.
		req, err := http.NewRequestWithContext(b.ctx(), http.MethodPost, url, bytes.NewReader(body.Bytes()))
		if err != nil {
			return &errorTelegram{msg: "red de Telegram, desenlace desconocido"}
		}
		req.Header.Set("Content-Type", mw.FormDataContentType())
		resp, err := b.cfg.HTTP.Do(req)
		if err != nil {
			return &errorTelegram{msg: "red de Telegram, desenlace desconocido"}
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		var env struct {
			OK          bool   `json:"ok"`
			Description string `json:"description"`
		}
		if err := json.Unmarshal(raw, &env); err != nil || !env.OK {
			return &errorTelegram{
				msg:        fmt.Sprintf("telegram rechazó el documento: %s", env.Description),
				definitivo: resp.StatusCode < 500,
			}
		}
		return nil
	}
	if b.efectos == nil {
		return enviar()
	}
	// Por el WAL de efectos (Frente B): si la red cae tras subir
	// el documento, queda incierto en cuarentena y nadie lo
	// re-sube a ciegas; el archivo sigue guardado en disco.
	ficha := efectos.Ficha{
		ID:          efectos.NuevoID("telegram-doc"),
		Herramienta: "telegram.sendDocument",
		Destino:     strconv.FormatInt(chatID, 10),
		Resumen:     "documento adjunto " + name,
		ArgsHash:    efectos.HashArgs(strconv.FormatInt(chatID, 10), name, strconv.Itoa(len(data))),
	}
	_, err = b.efectos.Execute(context.Background(), ficha,
		func(_ context.Context, _ string) (string, error) {
			if err := enviar(); err != nil {
				if esDefinitivo(err) {
					return "", efectos.Definitivo(err)
				}
				return "", err
			}
			return "documento aceptado", nil
		}, nil)
	return err
}

package whatsapp

// Entrega de documentos generados por Chase (Excel de precios,
// 2026-12-20): antes el canal solo enviaba texto y el adjunto se
// descartaba en silencio («te adjunto el Excel» sin Excel).
// Cloud API: subir media y mandar mensaje type=document.
// Evolution: /message/sendMedia con base64. Si el transporte no
// sabe documentos, se declara con la ruta, nunca se finge.

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"os"
	"path/filepath"

	"github.com/iglm/chase/internal/agent"
)

// DocumentSender es el transporte que sabe mandar archivos.
type DocumentSender interface {
	SendDocument(number string, f agent.ReplyFile) error
}

func (ch *Channel) sendReplyCompleta(number string, rep agent.Reply) error {
	if err := ch.sendReply(number, rep.Text); err != nil {
		return err
	}
	for _, f := range rep.Files {
		ds, ok := ch.sender().(DocumentSender)
		if !ok {
			if err := ch.sendReply(number, "📎 Generé «"+f.Name+"» pero este transporte de WhatsApp no sabe adjuntar documentos. Quedó guardado en "+f.Path); err != nil {
				return err
			}
			continue
		}
		if err := ds.SendDocument(number, f); err != nil {
			ch.log.Printf("sendDocument %s: %v", f.Name, err)
			if err := ch.sendReply(number, "📎 Generé «"+f.Name+"» pero WhatsApp no me dejó adjuntarlo ahora ("+err.Error()+"). Quedó guardado en "+f.Path); err != nil {
				return err
			}
		}
	}
	return nil
}

func leerDocumento(f agent.ReplyFile) ([]byte, error) {
	data, err := os.ReadFile(f.Path)
	if err != nil {
		return nil, fmt.Errorf("archivo no legible")
	}
	if len(data) == 0 || len(data) > 49<<20 {
		return nil, fmt.Errorf("archivo fuera del tamaño que WhatsApp acepta")
	}
	return data, nil
}

func (s cloudSender) SendDocument(number string, f agent.ReplyFile) error {
	data, err := leerDocumento(f)
	if err != nil {
		return err
	}
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	_ = mw.WriteField("messaging_product", "whatsapp")
	_ = mw.WriteField("type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	hdr := make(textproto.MIMEHeader)
	hdr.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, filepath.Base(f.Name)))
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
	req, err := http.NewRequestWithContext(s.context(), "POST", s.cfg.GraphBase+"/"+s.cfg.PhoneNumberID+"/media", &body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+s.cfg.AccessToken)
	resp, err := s.cfg.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("red de WhatsApp")
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var media struct {
		ID string `json:"id"`
	}
	if resp.StatusCode/100 != 2 || json.Unmarshal(raw, &media) != nil || media.ID == "" {
		return fmt.Errorf("cloud api media %d", resp.StatusCode)
	}
	msg, _ := json.Marshal(map[string]any{
		"messaging_product": "whatsapp", "to": Digits(number), "type": "document",
		"document": map[string]any{"id": media.ID, "filename": filepath.Base(f.Name), "caption": f.Caption},
	})
	req2, err := http.NewRequestWithContext(s.context(), "POST", s.cfg.GraphBase+"/"+s.cfg.PhoneNumberID+"/messages", bytes.NewReader(msg))
	if err != nil {
		return err
	}
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("Authorization", "Bearer "+s.cfg.AccessToken)
	resp2, err := s.cfg.HTTP.Do(req2)
	if err != nil {
		return fmt.Errorf("red de WhatsApp")
	}
	defer resp2.Body.Close()
	if resp2.StatusCode/100 != 2 {
		return fmt.Errorf("cloud api documento %d", resp2.StatusCode)
	}
	return nil
}

func (s evolutionSender) SendDocument(number string, f agent.ReplyFile) error {
	data, err := leerDocumento(f)
	if err != nil {
		return err
	}
	body, _ := json.Marshal(map[string]any{
		"number": Digits(number), "mediatype": "document",
		"mimetype": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		"media":    base64.StdEncoding.EncodeToString(data),
		"fileName": filepath.Base(f.Name), "caption": f.Caption,
	})
	req, err := http.NewRequestWithContext(s.context(), "POST", s.cfg.EvolutionURL+"/message/sendMedia/"+s.cfg.EvolutionInst, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if s.cfg.EvolutionKey != "" {
		req.Header.Set("apikey", s.cfg.EvolutionKey)
	}
	resp, err := s.cfg.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("red de Evolution")
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("evolution media %d", resp.StatusCode)
	}
	return nil
}

package telegram

// Daily messaging (round 2): voice notes, photos, documents,
// forwards/quotes as untrusted data, and groups behind four locks
// (off by default). Private chat stays the full-power path.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/voice"
)

type tgFile struct {
	FileID   string `json:"file_id"`
	FileSize int64  `json:"file_size"`
	Duration int    `json:"duration"`
	FileName string `json:"file_name"`
	MimeType string `json:"mime_type"`
}

// download fetches a Telegram file with a hard size cap, validating
// declared size before any byte moves.
func (b *Bot) download(ctx context.Context, fileID string, declaredSize, max int64) ([]byte, error) {
	if declaredSize > max {
		return nil, fmt.Errorf("archivo demasiado grande (%d bytes, máximo %d)", declaredSize, max)
	}
	raw, err := b.api("getFile", map[string]any{"file_id": fileID})
	if err != nil {
		return nil, err
	}
	var f struct {
		FilePath string `json:"file_path"`
		FileSize int64  `json:"file_size"`
	}
	if err := json.Unmarshal(raw, &f); err != nil || f.FilePath == "" {
		return nil, fmt.Errorf("telegram: archivo no disponible")
	}
	if f.FileSize > max {
		return nil, fmt.Errorf("archivo demasiado grande")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, b.cfg.APIBase+"/file/bot"+b.cfg.Token+"/"+f.FilePath, nil)
	if err != nil {
		return nil, fmt.Errorf("descarga falló")
	}
	resp, err := b.cfg.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("descarga falló")
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return nil, fmt.Errorf("descarga falló (%d)", resp.StatusCode)
	}
	// Enforce the cap on the actual stream, not only the declared
	// size (and not the voice-note cap: documents may be larger).
	data, err := io.ReadAll(io.LimitReader(resp.Body, max+1))
	if err != nil {
		return nil, fmt.Errorf("descarga falló")
	}
	if int64(len(data)) > max {
		return nil, fmt.Errorf("archivo demasiado grande (%d bytes, máximo %d)", len(data), max)
	}
	return data, nil
}

// handleVoice: validate duration/size first, transcribe cheap, echo
// what was understood, then the transcript runs the natural flow.
func (b *Bot) handleVoice(ctx context.Context, chatID int64, v tgFile) {
	note := voice.Note{Filename: "nota.ogg", ContentType: "audio/ogg",
		DeclaredDuration: time.Duration(v.Duration) * time.Second}
	if err := voice.Validate(voice.Note{Audio: []byte{1}, DeclaredDuration: note.DeclaredDuration}); err != nil && v.Duration > 0 {
		b.send(chatID, "🎙️ "+err.Error())
		return
	}
	data, err := b.download(ctx, v.FileID, v.FileSize, voice.MaxBytes)
	if err != nil {
		b.send(chatID, "🎙️ No pude bajar la nota de voz: "+err.Error())
		return
	}
	note.Audio = data
	// Clon por misión, igual que el texto de la filita (M-450):
	// el agente base es compartido entre canales y misiones en
	// paralelo; usarlo directo cruzaba contexto de turno,
	// confirmaciones y adjuntos entre notas simultáneas.
	rep, err := b.agent.CloneForParallelChat().AnswerVoice(ctx, fmt.Sprintf("telegram:%d", chatID), note)
	if err != nil {
		b.send(chatID, "🎙️ No pude responder eso. Escríbemelo y lo hago igual.")
		return
	}
	b.sendReply(chatID, rep)
}

// handleDocument: office/PDF files get ficha-first reading at 0 tokens.
func (b *Bot) handleDocument(ctx context.Context, chatID int64, d tgFile, caption string) {
	name := filepath.Base(d.FileName)
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".pdf", ".xlsx", ".ods", ".docx", ".odt", ".csv", ".tsv", ".json", ".md", ".txt", ".html":
	default:
		b.send(chatID, "📄 Ese tipo de archivo aún no lo leo. Puedo con PDF, Excel, Word, CSV y texto.")
		return
	}
	// 20 MiB is Telegram Bot API's own getFile ceiling, not ours:
	// anything the platform hands over, Chase reads (streaming
	// office parser, aggregates over every row).
	data, err := b.download(ctx, d.FileID, d.FileSize, 20<<20)
	if err != nil {
		b.send(chatID, "📄 No pude bajar el archivo: "+err.Error())
		return
	}
	// Bytes go straight to the agent (M-318): a temp path in the
	// chat text was read as a slash command and the content was
	// lost before the follow-up question.
	// Clon por misión, igual que el texto de la filita (M-450):
	// ver handleVoice; el documento no corre sobre el base.
	rep, err := b.agent.CloneForParallelChat().AnswerDocumentInSessionContext(ctx, fmt.Sprintf("telegram:%d", chatID), name, data, caption)
	if err != nil {
		b.send(chatID, "📄 No pude leerlo: "+err.Error())
		return
	}
	b.sendReply(chatID, rep)
}

// groupAllowed applies the four group locks. Groups are OFF unless
// CHASE_TELEGRAM_GROUPS=on and the group+sender are allowlisted and
// the bot is mentioned or replied to. Memory scope stays separate.
func (b *Bot) groupAllowed(u update) bool {
	if os.Getenv("CHASE_TELEGRAM_GROUPS") != "on" {
		return false
	}
	policy := voice.GroupPolicy{
		AllowedGroups: voice.ParseAllowlist(os.Getenv("CHASE_GROUP_ALLOWED_GROUPS")),
		AllowedUsers:  voice.ParseAllowlist(os.Getenv("CHASE_GROUP_ALLOWED_USERS")),
	}
	mentioned := false
	for _, e := range u.Message.Entities {
		if e.Type == "mention" {
			mentioned = true
		}
	}
	reply := u.Message.ReplyTo != nil && u.Message.ReplyTo.From != nil && u.Message.ReplyTo.From.IsBot
	dec := policy.Decide(voice.ChatGroup, voice.GroupMessage{
		ChatID:       strconv.FormatInt(u.Message.Chat.ID, 10),
		SenderID:     strconv.FormatInt(u.Message.From.ID, 10),
		MentionedBot: mentioned, ReplyToBot: reply,
	})
	return dec.Respond
}

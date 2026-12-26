package agent

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/iglm/chase/internal/model"
)

const (
	maxImageBytes = 25 << 20 // 25 MiB
	maxVideoBytes = 80 << 20 // 80 MiB
)

// mediaGenAnswer handles standard (non-explicit) image and video generation
// requests using the configured auxiliary slots (CHASE_MODEL_IMAGE and
// CHASE_MODEL_VIDEO_GENERATION). Returns honest setup instructions when no
// provider/slot is configured.
func (a *Agent) mediaGenAnswer(msg string) (Reply, bool) {
	raw := strings.TrimSpace(msg)
	natKind, natPrompt, natOK := naturalMediaPrompt(raw)

	prompt, ok := cutAnyPrefix(raw, "generar imagen:", "crear imagen:", "/imagen ")
	if !ok && natOK && natKind == "image" {
		prompt, ok = natPrompt, true
	}
	if ok {
		if prompt == "" {
			return Reply{Text: "Uso: `generar imagen: <descripción>`", Route: "media-image"}, true
		}
		if a.Client == nil || !a.Client.MediaSlotConfigured(model.AuxImage) {
			return Reply{
				Text:  "No tengo configurado un modelo de imágenes todavía. Configura `CHASE_MODEL_IMAGE` (por ejemplo con `/model auxiliares activar` en OpenRouter) y vuelve a pedirlo.",
				Route: "media-image",
			}, true
		}
		out, err := a.Client.GenerateImageContext(a.ctxTurno(), prompt)
		if err != nil {
			return Reply{Text: "Error generando imagen: " + shortErr(err), Route: "media-image"}, true
		}
		dst := filepath.Join(a.mediaDir(), fmt.Sprintf("imagen-%d.png", time.Now().UnixNano()))
		var n int64
		var sha string
		if strings.HasPrefix(out, "http://") || strings.HasPrefix(out, "https://") {
			n, sha, err = model.DownloadMediaContext(a.ctxTurno(), out, maxImageBytes, dst)
		} else {
			n, sha, err = model.SaveBase64Media(out, maxImageBytes, dst)
		}
		if err != nil {
			return Reply{Text: "La imagen se generó, pero no pude guardarla localmente: " + shortErr(err), Route: "media-image"}, true
		}
		return Reply{
			Text:  fmt.Sprintf("Imagen guardada: `%s` (%d bytes, sha256 `%s`).", dst, n, sha),
			Route: "media-image",
		}, true
	}

	vprompt, vok := cutAnyPrefix(raw, "generar video:", "crear video:", "/video ")
	if !vok && natOK && natKind == "video" {
		vprompt, vok = natPrompt, true
	}
	if vok {
		prompt := vprompt
		if prompt == "" {
			return Reply{Text: "Uso: `generar video: <descripción>`", Route: "media-video"}, true
		}
		if a.Client == nil || !a.Client.MediaSlotConfigured(model.AuxVideoGeneration) {
			return Reply{
				Text:  "No tengo configurado un modelo de generación de video todavía. Configura `CHASE_MODEL_VIDEO_GENERATION` (por ejemplo con `/model auxiliares activar`) y vuelve a pedirlo.",
				Route: "media-video",
			}, true
		}
		job, err := a.Client.CreateVideoJobContext(a.ctxTurno(), prompt)
		if err != nil {
			return Reply{Text: "Error iniciando video: " + shortErr(err), Route: "media-video"}, true
		}
		if job.URL == "" && job.ID != "" {
			polled, perr := a.Client.PollVideoJobContext(a.ctxTurno(), job.ID, 3*time.Second, 30*time.Second)
			if perr != nil || polled.URL == "" {
				return Reply{
					Text:  fmt.Sprintf("Trabajo de video en curso: `%s` (%s). Consulta luego con `estado video: %s`.", job.ID, defaultMediaStatus(polled.Status), job.ID),
					Route: "media-video",
				}, true
			}
			job = polled
		}
		dst := filepath.Join(a.mediaDir(), fmt.Sprintf("video-%d.mp4", time.Now().UnixNano()))
		n, sha, err := model.DownloadMediaContext(a.ctxTurno(), job.URL, maxVideoBytes, dst)
		if err != nil {
			return Reply{Text: fmt.Sprintf("Video listo en %s, pero no pude descargarlo localmente: %s", job.URL, shortErr(err)), Route: "media-video"}, true
		}
		return Reply{
			Text:  fmt.Sprintf("Video guardado: `%s` (%d bytes, sha256 `%s`).", dst, n, sha),
			Route: "media-video",
		}, true
	}

	if jobID, ok := cutAnyPrefix(raw, "estado video:", "/estado-video "); ok {
		if jobID == "" {
			return Reply{Text: "Uso: `estado video: <jobID>`", Route: "media-video"}, true
		}
		if a.Client == nil || !a.Client.MediaSlotConfigured(model.AuxVideoGeneration) {
			return Reply{Text: "No tengo configurado `CHASE_MODEL_VIDEO_GENERATION`.", Route: "media-video"}, true
		}
		job, err := a.Client.PollVideoJobContext(a.ctxTurno(), jobID, 2*time.Second, 15*time.Second)
		if err != nil {
			return Reply{Text: shortErr(err), Route: "media-video"}, true
		}
		if job.URL == "" {
			return Reply{Text: fmt.Sprintf("Trabajo `%s` estado: %s.", job.ID, defaultMediaStatus(job.Status)), Route: "media-video"}, true
		}
		dst := filepath.Join(a.mediaDir(), fmt.Sprintf("video-%d.mp4", time.Now().UnixNano()))
		n, sha, derr := model.DownloadMediaContext(a.ctxTurno(), job.URL, maxVideoBytes, dst)
		if derr != nil {
			return Reply{Text: fmt.Sprintf("Video listo (%s), error al descargar: %s", job.URL, shortErr(derr)), Route: "media-video"}, true
		}
		return Reply{Text: fmt.Sprintf("Video guardado: `%s` (%d bytes, sha256 `%s`).", dst, n, sha), Route: "media-video"}, true
	}

	return Reply{}, false
}

func (a *Agent) mediaDir() string {
	if a.Cerebro != "" {
		return filepath.Join(a.Cerebro, "media")
	}
	return "media"
}

func defaultMediaStatus(s string) string {
	if strings.TrimSpace(s) == "" {
		return "en proceso"
	}
	return s
}

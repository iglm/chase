package agent

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/model"
)

func TestMediaGenHonestWhenUnconfigured(t *testing.T) {
	a := &Agent{Cerebro: t.TempDir()}
	rep, ok := a.mediaGenAnswer("generar imagen: un bosque verde")
	if !ok || !strings.Contains(rep.Text, "CHASE_MODEL_IMAGE") {
		t.Fatalf("expected honest unconfigured image reply, got ok=%v rep=%+v", ok, rep)
	}
	rep, ok = a.mediaGenAnswer("generar video: un río tranquilo")
	if !ok || !strings.Contains(rep.Text, "CHASE_MODEL_VIDEO_GENERATION") {
		t.Fatalf("expected honest unconfigured video reply, got ok=%v rep=%+v", ok, rep)
	}
	if _, ok := a.mediaGenAnswer("hola como estás"); ok {
		t.Fatal("open conversation must not be hijacked")
	}
}

func TestMediaGenImageAndVideoFlow(t *testing.T) {
	imgBytes := base64.StdEncoding.EncodeToString([]byte("fake-png-bytes"))
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/images/generations":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{{"b64_json": imgBytes}},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/videos":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": "vid-1", "status": "completed", "url": srv.URL + "/vid-1.mp4",
			})
		case r.Method == http.MethodGet && r.URL.Path == "/vid-1.mp4":
			_, _ = w.Write([]byte("fake-mp4-bytes"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	t.Setenv("CHASE_MODEL_IMAGE", "demo/image")
	t.Setenv("CHASE_MODEL_IMAGE_BASE", srv.URL)
	t.Setenv("CHASE_MODEL_IMAGE_KEY", "k")
	t.Setenv("CHASE_MODEL_VIDEO_GENERATION", "demo/video")
	t.Setenv("CHASE_MODEL_VIDEO_GENERATION_BASE", srv.URL)
	t.Setenv("CHASE_MODEL_VIDEO_GENERATION_KEY", "k")

	a := &Agent{Cerebro: t.TempDir(), Client: &model.Client{}}
	rep, ok := a.mediaGenAnswer("generar imagen: un lago")
	if !ok || !strings.Contains(rep.Text, "Imagen guardada:") || !strings.Contains(rep.Text, "sha256") {
		t.Fatalf("unexpected image reply: ok=%v rep=%+v", ok, rep)
	}
	rep, ok = a.mediaGenAnswer("generar video: nubes")
	if !ok || !strings.Contains(rep.Text, "Video guardado:") || !strings.Contains(rep.Text, "sha256") {
		t.Fatalf("unexpected video reply: ok=%v rep=%+v", ok, rep)
	}
}

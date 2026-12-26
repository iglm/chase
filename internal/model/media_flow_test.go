package model

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestCreateAndPollVideoJob(t *testing.T) {
	var polls int32
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/videos":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "job-42", "status": "queued"})
		case r.Method == http.MethodGet && r.URL.Path == "/videos/job-42":
			n := atomic.AddInt32(&polls, 1)
			if n < 2 {
				_ = json.NewEncoder(w).Encode(map[string]any{"id": "job-42", "status": "processing"})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "job-42", "status": "completed", "url": srv.URL + "/file.mp4"})
		case r.Method == http.MethodGet && r.URL.Path == "/file.mp4":
			_, _ = w.Write([]byte("fake-video-bytes"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	t.Setenv("CHASE_MODEL_VIDEO_GENERATION", "demo/video")
	t.Setenv("CHASE_MODEL_VIDEO_GENERATION_BASE", srv.URL)
	t.Setenv("CHASE_MODEL_VIDEO_GENERATION_KEY", "test-key")

	c := &Client{}
	job, err := c.CreateVideoJobContext(context.Background(), "un paisaje de montañas al amanecer")
	if err != nil || job.ID != "job-42" {
		t.Fatalf("CreateVideoJobContext=(%+v, %v)", job, err)
	}
	done, err := c.PollVideoJobContext(context.Background(), job.ID, 10*time.Millisecond, 2*time.Second)
	if err != nil || done.URL == "" {
		t.Fatalf("PollVideoJobContext=(%+v, %v)", done, err)
	}

	dst := filepath.Join(t.TempDir(), "out.mp4")
	n, sha, err := DownloadMediaContext(context.Background(), done.URL, 1024, dst)
	if err != nil || n != int64(len("fake-video-bytes")) || len(sha) != 64 {
		t.Fatalf("DownloadMediaContext=(%d, %q, %v)", n, sha, err)
	}
}

func TestDownloadAndBase64Bounds(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "img.png")
	payload := base64.StdEncoding.EncodeToString([]byte("png-data"))
	n, sha, err := SaveBase64Media("data:image/png;base64,"+payload, 100, dst)
	if err != nil || n != int64(len("png-data")) || len(sha) != 64 {
		t.Fatalf("SaveBase64Media=(%d, %q, %v)", n, sha, err)
	}
	if _, _, err := SaveBase64Media(payload, 3, dst); err == nil {
		t.Fatal("expected size cap error")
	}
	if _, _, err := DownloadMediaContext(context.Background(), "https://user:pass@example.com/a.png", 100, dst); err == nil {
		t.Fatal("expected credentialed URL rejection")
	}
	if _, _, err := DownloadMediaContext(context.Background(), "file:///etc/passwd", 100, dst); err == nil || !strings.Contains(err.Error(), "http/https") {
		t.Fatalf("expected scheme rejection, got %v", err)
	}
}

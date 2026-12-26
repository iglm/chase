package model

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// VideoJob represents a synchronous or asynchronous video generation response.
type VideoJob struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	URL    string `json:"url"`
	Error  string `json:"error,omitempty"`
}

// MediaSlotConfigured reports whether the given auxiliary media class has a
// configured model and endpoint.
func (c *Client) MediaSlotConfigured(class AuxClass) bool {
	if c == nil {
		return false
	}
	_, slot := c.auxEndpoint(class)
	return slot.Configured
}

// CreateVideoJobContext submits a standard video generation request (POST /videos)
// and returns the structured job or finished URL.
func (c *Client) CreateVideoJobContext(ctx context.Context, prompt string) (VideoJob, error) {
	ep, slot := c.auxEndpoint(AuxVideoGeneration)
	if !slot.Configured {
		return VideoJob{}, fmt.Errorf("slot de generación de video no configurado (%s)", slot.Env)
	}
	data, _, err := c.auxPostContext(ctx, AuxVideoGeneration, "/videos", map[string]any{
		"model":  ep.Model,
		"prompt": prompt,
	})
	if err != nil {
		return VideoJob{}, err
	}
	return parseVideoJob(data)
}

// PollVideoJobContext polls GET /videos/{jobID} until the job completes with a URL,
// fails, or the context/maxWait deadline expires.
func (c *Client) PollVideoJobContext(ctx context.Context, jobID string, interval, maxWait time.Duration) (VideoJob, error) {
	jobID = strings.TrimSpace(jobID)
	if jobID == "" || strings.ContainsAny(jobID, "/\\?# \t\r\n") {
		return VideoJob{}, errors.New("jobID de video inválido")
	}
	ep, slot := c.auxEndpoint(AuxVideoGeneration)
	if !slot.Configured {
		return VideoJob{}, fmt.Errorf("slot de generación de video no configurado (%s)", slot.Env)
	}
	if interval <= 0 {
		interval = 3 * time.Second
	}
	if maxWait <= 0 {
		maxWait = 60 * time.Second
	}
	pollCtx, cancel := context.WithTimeout(ctx, maxWait)
	defer cancel()

	endpoint := strings.TrimRight(ep.BaseURL, "/") + "/videos/" + url.PathEscape(jobID)
	httpClient := &http.Client{Timeout: 20 * time.Second}

	for {
		job, err := fetchVideoJobOnce(pollCtx, httpClient, endpoint, ep.APIKey)
		if err != nil {
			return VideoJob{}, err
		}
		if job.ID == "" {
			job.ID = jobID
		}
		st := strings.ToLower(strings.TrimSpace(job.Status))
		if job.URL != "" || st == "completed" || st == "succeeded" || st == "done" || st == "ready" {
			return job, nil
		}
		if st == "failed" || st == "error" || st == "cancelled" || st == "canceled" {
			msg := job.Error
			if msg == "" {
				msg = "estado " + st
			}
			return job, fmt.Errorf("trabajo de video %s falló: %s", job.ID, msg)
		}
		timer := time.NewTimer(interval)
		select {
		case <-pollCtx.Done():
			timer.Stop()
			return job, fmt.Errorf("trabajo de video %s sigue %s al vencer el plazo: %w", job.ID, defaultStr(job.Status, "en proceso"), pollCtx.Err())
		case <-timer.C:
		}
	}
}

func fetchVideoJobOnce(ctx context.Context, client *http.Client, endpoint, apiKey string) (VideoJob, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return VideoJob{}, err
	}
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return VideoJob{}, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return VideoJob{}, err
	}
	if resp.StatusCode >= 300 {
		return VideoJob{}, fmt.Errorf("HTTP %d consultando trabajo de video", resp.StatusCode)
	}
	return parseVideoJob(body)
}

func parseVideoJob(data []byte) (VideoJob, error) {
	var r struct {
		ID     string `json:"id"`
		Status string `json:"status"`
		URL    string `json:"url"`
		Error  any    `json:"error"`
		Data   []struct {
			URL string `json:"url"`
		} `json:"data"`
	}
	if json.Unmarshal(data, &r) != nil {
		return VideoJob{}, errors.New("respuesta de video ilegible")
	}
	job := VideoJob{
		ID:     strings.TrimSpace(r.ID),
		Status: strings.TrimSpace(r.Status),
		URL:    strings.TrimSpace(r.URL),
	}
	if job.URL == "" && len(r.Data) > 0 {
		job.URL = strings.TrimSpace(r.Data[0].URL)
	}
	if r.Error != nil {
		switch e := r.Error.(type) {
		case string:
			job.Error = strings.TrimSpace(e)
		default:
			if b, err := json.Marshal(e); err == nil {
				job.Error = string(b)
			}
		}
	}
	if job.URL == "" && job.ID == "" {
		return job, errors.New("respuesta de video sin enlace ni trabajo")
	}
	return job, nil
}

// DownloadMediaContext downloads an HTTP/HTTPS media URL into dstPath atomically,
// enforcing maxBytes and returning the written byte count and SHA-256 hex digest.
func DownloadMediaContext(ctx context.Context, rawURL string, maxBytes int64, dstPath string) (int64, string, error) {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return 0, "", errors.New("URL de media inválida (solo http/https)")
	}
	if u.User != nil {
		return 0, "", errors.New("URL con credenciales incrustadas rechazada")
	}
	if maxBytes <= 0 {
		maxBytes = 50 << 20 // 50 MiB default cap
	}
	client := &http.Client{Timeout: 60 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return 0, "", err
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return 0, "", fmt.Errorf("descarga de media HTTP %d", resp.StatusCode)
	}
	return writeBoundedAtomic(io.LimitReader(resp.Body, maxBytes+1), maxBytes, dstPath)
}

// SaveBase64Media decodes a base64 (or data URI) media payload and writes it
// atomically to dstPath under maxBytes, returning bytes written and SHA-256 hex.
func SaveBase64Media(b64 string, maxBytes int64, dstPath string) (int64, string, error) {
	s := strings.TrimSpace(b64)
	if i := strings.Index(s, ","); strings.HasPrefix(s, "data:") && i > 0 {
		s = s[i+1:]
	}
	if maxBytes <= 0 {
		maxBytes = 25 << 20
	}
	dec := base64.NewDecoder(base64.StdEncoding, strings.NewReader(s))
	return writeBoundedAtomic(io.LimitReader(dec, maxBytes+1), maxBytes, dstPath)
}

func writeBoundedAtomic(r io.Reader, maxBytes int64, dstPath string) (int64, string, error) {
	if err := os.MkdirAll(filepath.Dir(dstPath), 0o700); err != nil {
		return 0, "", err
	}
	tmp := dstPath + ".chase-media-tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return 0, "", err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), r)
	closeErr := f.Close()
	if err != nil {
		_ = os.Remove(tmp)
		return 0, "", err
	}
	if closeErr != nil {
		_ = os.Remove(tmp)
		return 0, "", closeErr
	}
	if n > maxBytes {
		_ = os.Remove(tmp)
		return 0, "", fmt.Errorf("archivo excede el tope permitido (%d bytes)", maxBytes)
	}
	if err := os.Rename(tmp, dstPath); err != nil {
		_ = os.Remove(tmp)
		return 0, "", err
	}
	return n, hex.EncodeToString(h.Sum(nil)), nil
}

func defaultStr(s, fallback string) string {
	if strings.TrimSpace(s) == "" {
		return fallback
	}
	return s
}

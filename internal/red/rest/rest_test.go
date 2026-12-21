package rest

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"

	"github.com/iglm/chase/internal/red/httpreintentos"
)

func TestCRUDYToken(t *testing.T) {
	var vistos []string
	mux := http.NewServeMux()
	mux.HandleFunc("/api/libros", func(w http.ResponseWriter, r *http.Request) {
		vistos = append(vistos, r.Method+" "+r.URL.RawQuery+" "+r.Header.Get("Authorization"))
		switch r.Method {
		case http.MethodGet:
			json.NewEncoder(w).Encode(map[string]any{"total": 2})
		case http.MethodPost:
			var cuerpo map[string]any
			json.NewDecoder(r.Body).Decode(&cuerpo)
			w.WriteHeader(201)
			json.NewEncoder(w).Encode(map[string]any{"titulo": cuerpo["titulo"]})
		}
	})
	mux.HandleFunc("/api/falla", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(422)
		w.Write([]byte(`{"error":"sin título"}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	c := &Cliente{Base: srv.URL + "/api", Token: "secreto"}
	var salida struct {
		Total int `json:"total"`
	}
	if _, err := c.Get(context.Background(), "libros", url.Values{"q": {"café"}}, &salida); err != nil || salida.Total != 2 {
		t.Fatalf("%+v %v", salida, err)
	}
	var creado struct {
		Titulo string `json:"titulo"`
	}
	resp, err := c.Post(context.Background(), "libros", map[string]any{"titulo": "Café"}, &creado)
	if err != nil || resp.Estado != 201 || creado.Titulo != "Café" {
		t.Fatalf("%+v %+v %v", resp, creado, err)
	}
	_, err = c.Get(context.Background(), "falla", nil, nil)
	var ehttp *ErrorHTTP
	if !errors.As(err, &ehttp) || ehttp.Estado != 422 {
		t.Fatalf("error %v", err)
	}
	if len(vistos) != 2 || vistos[0] != "GET q=caf%C3%A9 Bearer secreto" {
		t.Fatalf("vistos %v", vistos)
	}
}

func TestConReintentos(t *testing.T) {
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if n.Add(1) == 1 {
			w.WriteHeader(503)
			return
		}
		w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()
	re := httpreintentos.Nuevo()
	re.Dormir = func(ctx context.Context, d time.Duration) error { return nil }
	c := &Cliente{Base: srv.URL, Reintentos: re}
	var salida struct {
		Ok bool `json:"ok"`
	}
	if _, err := c.Get(context.Background(), "x", nil, &salida); err != nil || !salida.Ok || n.Load() != 2 {
		t.Fatalf("%+v %v intentos %d", salida, err, n.Load())
	}
}

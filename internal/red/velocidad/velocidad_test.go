package velocidad

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDescargaSubidaLatenciaLocal(t *testing.T) {
	mux := http.NewServeMux()
	mux.Handle("/bajada", HandlerDescarga(1<<20))
	mux.Handle("/subida", HandlerSubida())
	srv := httptest.NewServer(mux)
	defer srv.Close()
	ctx := context.Background()
	d, err := Descarga(ctx, nil, srv.URL+"/bajada", 0)
	if err != nil || d.Bytes != 1<<20 || d.Mbps <= 0 {
		t.Fatalf("descarga %+v %v", d, err)
	}
	s, err := Subida(ctx, nil, srv.URL+"/subida", 512<<10)
	if err != nil || s.Bytes != 512<<10 || s.Mbps <= 0 {
		t.Fatalf("subida %+v %v", s, err)
	}
	minimo, promedio, err := Latencia(ctx, nil, srv.URL+"/bajada", 3)
	if err != nil || minimo <= 0 || promedio < minimo {
		t.Fatalf("latencia %v %v %v", minimo, promedio, err)
	}
}

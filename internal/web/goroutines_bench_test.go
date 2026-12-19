package web

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// BenchmarkSearchSlowFirstEngine: DDG tarda 900 ms y viene vacío;
// Bing responde rápido. En fila se paga todo el DDG; con
// lanzamiento escalonado Bing entra a los ~400 ms.
func BenchmarkSearchSlowFirstEngine(b *testing.B) {
	ddg := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(900 * time.Millisecond):
		case <-r.Context().Done():
			return
		}
		io.WriteString(w, `<html><body>nada</body></html>`)
	}))
	defer ddg.Close()
	bing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `<ol><li class="b_algo"><h2><a href="https://example.com/cafe">Café</a></h2><div class="b_caption"><p>Precio</p></div></li></ol>`)
	}))
	defer bing.Close()
	c := &Client{Timeout: 5 * time.Second, MaxResults: 5, DDGURL: ddg.URL + "/lite/", BingURL: bing.URL + "/search"}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, p, err := c.Search(context.Background(), "precio cafe"); err != nil || p != "bing" {
			b.Fatalf("provider=%s err=%v", p, err)
		}
	}
}

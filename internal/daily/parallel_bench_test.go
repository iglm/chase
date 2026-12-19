package daily

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// BenchmarkBriefLento: cada fuente tarda 300 ms. En fila el
// resumen paga clima(geo+pronóstico)+dólar+titulares seguidos;
// en paralelo paga solo la sección más lenta.
func BenchmarkBriefLento(b *testing.B) {
	mux := http.NewServeMux()
	slow := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(300 * time.Millisecond)
			fmt.Fprint(w, body)
		}
	}
	mux.HandleFunc("/v1/search", slow(`{"results":[{"name":"Sevilla","latitude":4.27,"longitude":-75.93,"country":"Colombia","admin1":"Valle del Cauca","timezone":"America/Bogota"}]}`))
	mux.HandleFunc("/v1/forecast", slow(`{"timezone":"America/Bogota","current":{"time":"2026-12-15T10:15","temperature_2m":24.6,"relative_humidity_2m":71,"apparent_temperature":25.9,"precipitation":0,"weather_code":2,"wind_speed_10m":9,"wind_direction_10m":45},"daily":{"temperature_2m_max":[29.1],"temperature_2m_min":[18.3],"precipitation_probability_max":[40]}}`))
	mux.HandleFunc("/trm.json", slow(`[{"valor":"4123.45","unidad":"COP","vigenciadesde":"2026-12-15T00:00:00.000","vigenciahasta":"2026-12-15T00:00:00.000"}]`))
	mux.HandleFunc("/feed.xml", slow(`<?xml version="1.0"?><rss version="2.0"><channel><title>X</title><item><title>Noticia</title><link>https://example.com/1</link><pubDate>Tue, 15 Dec 2026 10:00:00 GMT</pubDate></item></channel></rss>`))
	srv := httptest.NewServer(mux)
	defer srv.Close()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c := testClient(srv)
		c.Feeds = []string{srv.URL + "/feed.xml"}
		if out := c.Brief(context.Background(), "Sevilla", 5); out == "" {
			b.Fatal("brief vacío")
		}
	}
}

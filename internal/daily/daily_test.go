package daily

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var fixedNow = time.Date(2026, 12, 15, 15, 30, 0, 0, time.UTC) // 10:30 Bogota

func testClient(srv *httptest.Server) *Client {
	return &Client{
		HTTPClient:       srv.Client(),
		GeocodingBaseURL: srv.URL,
		ForecastBaseURL:  srv.URL,
		TRMBaseURL:       srv.URL + "/trm.json",
		Now:              func() time.Time { return fixedNow },
	}
}

func weatherServer(t *testing.T, geoHits, fcHits *atomic.Int32) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/search", func(w http.ResponseWriter, r *http.Request) {
		geoHits.Add(1)
		if r.URL.Query().Get("name") == "Nowhere" {
			fmt.Fprint(w, `{"results":[]}`)
			return
		}
		fmt.Fprint(w, `{"results":[{"name":"Sevilla","latitude":4.27,"longitude":-75.93,`+
			`"country":"Colombia","admin1":"Valle del Cauca","timezone":"America/Bogota"}]}`)
	})
	mux.HandleFunc("/v1/forecast", func(w http.ResponseWriter, r *http.Request) {
		fcHits.Add(1)
		fmt.Fprint(w, `{"timezone":"America/Bogota",`+
			`"current":{"time":"2026-12-15T10:15","temperature_2m":24.6,`+
			`"relative_humidity_2m":71,"apparent_temperature":25.9,"precipitation":0,`+
			`"weather_code":2,"wind_speed_10m":9,"wind_direction_10m":45},`+
			`"daily":{"temperature_2m_max":[29.1],"temperature_2m_min":[18.3],`+
			`"precipitation_probability_max":[40]}}`)
	})
	mux.HandleFunc("/trm.json", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `[{"valor":"4123.45","unidad":"COP",`+
			`"vigenciadesde":"2026-12-15T00:00:00.000","vigenciahasta":"2026-12-15T00:00:00.000"}]`)
	})
	return httptest.NewServer(mux)
}

func TestWeatherAndCache(t *testing.T) {
	var geo, fc atomic.Int32
	srv := weatherServer(t, &geo, &fc)
	defer srv.Close()
	c := testClient(srv)
	c.CacheDir = t.TempDir()

	w, err := c.Weather(context.Background(), "Sevilla")
	if err != nil {
		t.Fatal(err)
	}
	if w.City != "Sevilla" || w.Region != "Valle del Cauca" || w.TemperatureC != 24.6 || w.Condition != "parcialmente nublado" {
		t.Fatalf("weather inesperado: %+v", w)
	}
	if w.TodayMaxC == nil || *w.TodayMaxC != 29.1 || w.ObservedAt.Hour() != 10 {
		t.Fatalf("rango/hora inesperados: %+v", w)
	}
	text := FormatWeather(w)
	for _, want := range []string{"Sevilla, Valle del Cauca, Colombia", "24,6 °C", "Fuente: Open-Meteo", "datos de las 10:15", "America/Bogota"} {
		if !strings.Contains(text, want) {
			t.Errorf("plantilla sin %q:\n%s", want, text)
		}
	}

	// Second call inside 45 min: memory cache, no new HTTP.
	if _, err := c.Weather(context.Background(), " sevilla "); err != nil {
		t.Fatal(err)
	}
	// Fresh client, same CacheDir: file cache, still no new HTTP.
	c2 := testClient(srv)
	c2.CacheDir = c.CacheDir
	if _, err := c2.Weather(context.Background(), "Sevilla"); err != nil {
		t.Fatal(err)
	}
	if geo.Load() != 1 || fc.Load() != 1 {
		t.Fatalf("caché no evitó red: geo=%d forecast=%d", geo.Load(), fc.Load())
	}

	// Past the TTL the network is consulted again.
	c.Now = func() time.Time { return fixedNow.Add(46 * time.Minute) }
	if _, err := c.Weather(context.Background(), "Sevilla"); err != nil {
		t.Fatal(err)
	}
	if geo.Load() != 2 {
		t.Fatalf("tras vencer el TTL debió reconsultar: geo=%d", geo.Load())
	}
}

func TestWeatherCityNotFound(t *testing.T) {
	var geo, fc atomic.Int32
	srv := weatherServer(t, &geo, &fc)
	defer srv.Close()
	_, err := testClient(srv).Weather(context.Background(), "Nowhere")
	if !errors.Is(err, ErrCityNotFound) {
		t.Fatalf("esperaba ErrCityNotFound, llegó %v", err)
	}
}

func TestUSDToCOP(t *testing.T) {
	var geo, fc atomic.Int32
	srv := weatherServer(t, &geo, &fc)
	defer srv.Close()
	r, err := testClient(srv).USDToCOP(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if r.Value != 4123.45 || r.Pair != "USD/COP" {
		t.Fatalf("TRM inesperada: %+v", r)
	}
	text := FormatRate(r)
	for _, want := range []string{"4.123,45 COP", "TRM oficial", "no un precio en vivo", "datos.gov.co", "2026-12-15"} {
		if !strings.Contains(text, want) {
			t.Errorf("plantilla TRM sin %q:\n%s", want, text)
		}
	}
}

const rssFixture = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0"><channel><title>Diario Ejemplo</title>
<item><title>Café sube en la bolsa</title><link>https://ejemplo.co/cafe?utm_source=rss</link>
<pubDate>Tue, 15 Dec 2026 14:00:00 GMT</pubDate></item>
<item><title>Nota vieja</title><link>https://ejemplo.co/vieja</link>
<pubDate>Mon, 14 Dec 2026 14:00:00 GMT</pubDate></item>
</channel></rss>`

const atomFixture = `<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom"><title>Agencia Ejemplo</title>
<entry><title>Café sube en la bolsa (copia)</title>
<link rel="self" href="https://ejemplo.co/feed"/>
<link rel="alternate" href="https://ejemplo.co/cafe"/>
<published>2026-12-15T14:05:00Z</published></entry>
<entry><title>Lluvias en el Valle</title><link href="https://ejemplo.co/lluvias"/>
<updated>2026-12-15T13:00:00Z</updated></entry>
</feed>`

func TestHeadlinesDedupeSortAndPartialFailure(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rss", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, rssFixture) })
	mux.HandleFunc("/atom", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, atomFixture) })
	mux.HandleFunc("/roto", func(w http.ResponseWriter, r *http.Request) { http.Error(w, "boom", 500) })
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c := testClient(srv)
	c.Feeds = []string{srv.URL + "/rss", srv.URL + "/atom", srv.URL + "/roto"}
	res, err := c.FetchHeadlines(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Errors) != 1 {
		t.Fatalf("esperaba 1 feed fallido, llegaron %d", len(res.Errors))
	}
	// 4 items in, the utm-tagged duplicate collapses: 3 out, newest first.
	if len(res.Headlines) != 3 {
		t.Fatalf("esperaba 3 titulares tras dedupe: %+v", res.Headlines)
	}
	if res.Headlines[0].Title != "Café sube en la bolsa" || res.Headlines[2].Title != "Nota vieja" {
		t.Fatalf("orden inesperado: %+v", res.Headlines)
	}
	text := FormatHeadlines(res.Headlines)
	for _, want := range []string{"Diario Ejemplo", "Agencia Ejemplo", "https://ejemplo.co/lluvias", "America/Bogota"} {
		if !strings.Contains(text, want) {
			t.Errorf("titulares sin %q:\n%s", want, text)
		}
	}
}

func TestHeadlinesAllFeedsFail(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", 503)
	}))
	defer srv.Close()
	c := testClient(srv)
	c.Feeds = []string{srv.URL + "/a", srv.URL + "/b"}
	if _, err := c.Headlines(context.Background(), 5); err == nil {
		t.Fatal("esperaba error cuando ningún feed responde")
	}
}

func TestFeedsFromEnv(t *testing.T) {
	t.Setenv("CHASE_RSS_FEEDS", "https://a.co/rss, https://b.co/rss;https://c.co/rss\n")
	got := FeedsFromEnv()
	if len(got) != 3 || got[1] != "https://b.co/rss" {
		t.Fatalf("env mal parseado: %v", got)
	}
	// Client.Feeds beats env; env beats defaults.
	c := &Client{}
	if feeds := c.feeds(); len(feeds) != 3 {
		t.Fatalf("env debió mandar sobre defaults: %v", feeds)
	}
	c.Feeds = []string{"https://x.co/rss"}
	if feeds := c.feeds(); len(feeds) != 1 {
		t.Fatalf("Client.Feeds debió mandar: %v", feeds)
	}
}

func TestBriefComposesSections(t *testing.T) {
	var geo, fc atomic.Int32
	srv := weatherServer(t, &geo, &fc)
	defer srv.Close()
	// Point headlines at the same server: /v1/search is JSON, not a
	// feed, so the headlines section must degrade, not sink the brief.
	c := testClient(srv)
	c.Feeds = []string{srv.URL + "/no-existe"}
	brief := c.Brief(context.Background(), "Sevilla", 5)
	for _, want := range []string{"Resumen del día", "Clima en Sevilla", "Dólar:", "Titulares: no pude"} {
		if !strings.Contains(brief, want) {
			t.Errorf("brief sin %q:\n%s", want, brief)
		}
	}
}

func TestFormatES(t *testing.T) {
	cases := map[float64]string{4123.45: "4.123,45", 1000000: "1.000.000", -1234.5: "-1.234,5", 0: "0"}
	for v, want := range cases {
		if got := formatES(v, -1); got != want {
			t.Errorf("formatES(%v) = %q, esperaba %q", v, got, want)
		}
	}
}

func TestWeatherQualifiedCityPicksRegion(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/search", func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("name"); got != "Sevilla" {
			t.Errorf("consulta geocoding = %q, esperaba Sevilla", got)
		}
		fmt.Fprint(w, `{"results":[`+
			`{"name":"Sevilla","latitude":37.38,"longitude":-5.99,"country":"España","admin1":"Andalucía","timezone":"Europe/Madrid"},`+
			`{"name":"Sevilla","latitude":4.27,"longitude":-75.93,"country":"Colombia","admin1":"Valle del Cauca","timezone":"America/Bogota"}]}`)
	})
	mux.HandleFunc("/v1/forecast", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"timezone":"America/Bogota","current":{"time":"2026-12-15T10:15","temperature_2m":24.6,"weather_code":2},"daily":{}}`)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	for _, city := range []string{"Sevilla, Valle del Cauca", "Sevilla Valle del Cauca"} {
		w, err := testClient(srv).Weather(context.Background(), city)
		if err != nil {
			t.Fatal(err)
		}
		if w.Region != "Valle del Cauca" || w.Country != "Colombia" {
			t.Fatalf("%q resolvió a %s, %s, %s", city, w.City, w.Region, w.Country)
		}
	}
}

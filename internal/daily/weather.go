package daily

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// Weather is one Open-Meteo observation plus today's range. Pointer
// fields are nil when Open-Meteo did not report that variable.
type Weather struct {
	City        string  `json:"city"`
	Region      string  `json:"region,omitempty"` // admin1, e.g. Valle del Cauca
	Country     string  `json:"country,omitempty"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	Timezone    string  `json:"timezone,omitempty"`
	Condition   string  `json:"condition"` // Spanish text for WeatherCode
	WeatherCode int     `json:"weather_code"`

	TemperatureC     float64  `json:"temperature_c"`
	ApparentC        *float64 `json:"apparent_c,omitempty"`
	HumidityPct      *float64 `json:"humidity_pct,omitempty"`
	PrecipitationMM  *float64 `json:"precipitation_mm,omitempty"`
	WindKmh          *float64 `json:"wind_kmh,omitempty"`
	WindDirectionDeg *float64 `json:"wind_direction_deg,omitempty"`

	TodayMinC            *float64 `json:"today_min_c,omitempty"`
	TodayMaxC            *float64 `json:"today_max_c,omitempty"`
	PrecipitationProbPct *float64 `json:"precipitation_prob_pct,omitempty"`

	ObservedAt time.Time `json:"observed_at"` // hour of the data, city timezone
	FetchedAt  time.Time `json:"fetched_at"`  // when Chase consulted it
	Source     string    `json:"source"`      // always "Open-Meteo"
}

type geocodingResponse struct {
	Results []struct {
		Name      string  `json:"name"`
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
		Country   string  `json:"country"`
		Admin1    string  `json:"admin1"`
		Admin2    string  `json:"admin2"`
		Admin3    string  `json:"admin3"`
		Timezone  string  `json:"timezone"`
	} `json:"results"`
}

type forecastResponse struct {
	Timezone string `json:"timezone"`
	Current  struct {
		Time                string   `json:"time"`
		Temperature2m       *float64 `json:"temperature_2m"`
		RelativeHumidity2m  *float64 `json:"relative_humidity_2m"`
		ApparentTemperature *float64 `json:"apparent_temperature"`
		Precipitation       *float64 `json:"precipitation"`
		WeatherCode         *int     `json:"weather_code"`
		WindSpeed10m        *float64 `json:"wind_speed_10m"`
		WindDirection10m    *float64 `json:"wind_direction_10m"`
	} `json:"current"`
	Daily struct {
		Temperature2mMax            []float64 `json:"temperature_2m_max"`
		Temperature2mMin            []float64 `json:"temperature_2m_min"`
		PrecipitationProbabilityMax []float64 `json:"precipitation_probability_max"`
	} `json:"daily"`
}

// Weather resolves city with Open-Meteo geocoding and returns the
// current conditions plus today's range. Results are cached for
// CacheTTL (default 45 min) in memory and, when CacheDir is set, on
// disk, so repeat questions inside that window cost no network.
func (c *Client) Weather(ctx context.Context, city string) (Weather, error) {
	city = strings.TrimSpace(city)
	if city == "" {
		return Weather{}, fmt.Errorf("daily: ciudad vacía")
	}
	key := strings.ToLower(strings.Join(strings.Fields(city), " "))

	c.mu.Lock()
	if c.weatherCache == nil {
		c.weatherCache = map[string]cacheEntry[Weather]{}
	}
	if entry, ok := c.weatherCache[key]; ok && c.fresh(entry.FetchedAt) {
		c.mu.Unlock()
		return entry.Value, nil
	}
	c.mu.Unlock()

	if entry, ok := readCacheFile[Weather](c.cacheFile("weather", key)); ok && c.fresh(entry.FetchedAt) {
		c.mu.Lock()
		c.weatherCache[key] = entry
		c.mu.Unlock()
		return entry.Value, nil
	}

	place, err := c.geocode(ctx, city)
	if err != nil {
		return Weather{}, err
	}
	w, err := c.forecast(ctx, place)
	if err != nil {
		return Weather{}, err
	}
	w.FetchedAt = c.now()
	w.Source = "Open-Meteo"

	entry := cacheEntry[Weather]{FetchedAt: w.FetchedAt, Value: w}
	c.mu.Lock()
	c.weatherCache[key] = entry
	c.mu.Unlock()
	writeCacheFile(c.cacheFile("weather", key), entry)
	return w, nil
}

type place struct {
	name, region, country, timezone string
	lat, lon                        float64
}

func (c *Client) geocode(ctx context.Context, city string) (place, error) {
	// "Sevilla, Valle del Cauca" must not resolve to Sevilla, Spain:
	// query the bare city, fetch candidates and score the qualifiers
	// against region/country instead of trusting the first hit.
	parts := strings.Split(city, ",")
	query := strings.TrimSpace(parts[0])
	var qualifiers []string
	for _, part := range parts[1:] {
		if part = strings.TrimSpace(part); part != "" {
			qualifiers = append(qualifiers, part)
		}
	}
	// Natural phrasing without a comma: "Sevilla Valle del Cauca".
	if len(qualifiers) == 0 {
		for _, suffix := range []string{" Valle del Cauca", " Colombia"} {
			if strings.HasSuffix(strings.ToLower(query), strings.ToLower(suffix)) && len(query) > len(suffix) {
				qualifiers = append(qualifiers, strings.TrimSpace(suffix))
				query = strings.TrimSpace(query[:len(query)-len(suffix)])
				break
			}
		}
	}
	u := c.base(c.GeocodingBaseURL, defaultGeocodingBaseURL) + "/v1/search?" + url.Values{
		"name":     {query},
		"count":    {"10"},
		"language": {"es"},
		"format":   {"json"},
	}.Encode()
	body, err := c.get(ctx, u, "application/json")
	if err != nil {
		return place{}, err
	}
	var resp geocodingResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return place{}, fmt.Errorf("daily: geocoding de Open-Meteo ilegible: %w", err)
	}
	if len(resp.Results) == 0 {
		return place{}, fmt.Errorf("%w: %q", ErrCityNotFound, city)
	}
	best, bestScore := resp.Results[0], -1
	for _, r := range resp.Results {
		score := 0
		if normalizePlace(r.Name) == normalizePlace(query) {
			score += 10
		}
		haystack := normalizePlace(strings.Join([]string{r.Admin1, r.Admin2, r.Admin3, r.Country}, " "))
		for _, q := range qualifiers {
			if strings.Contains(haystack, normalizePlace(q)) {
				score += 100
			}
		}
		if score > bestScore {
			best, bestScore = r, score
		}
	}
	if len(qualifiers) > 0 && bestScore < 100 {
		return place{}, fmt.Errorf("%w: %q", ErrCityNotFound, city)
	}
	return place{name: best.Name, region: best.Admin1, country: best.Country, timezone: best.Timezone, lat: best.Latitude, lon: best.Longitude}, nil
}

func normalizePlace(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	replacer := strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n")
	return strings.Join(strings.Fields(replacer.Replace(s)), " ")
}

func (c *Client) forecast(ctx context.Context, p place) (Weather, error) {
	u := c.base(c.ForecastBaseURL, defaultForecastBaseURL) + "/v1/forecast?" + url.Values{
		"latitude":      {fmt.Sprintf("%f", p.lat)},
		"longitude":     {fmt.Sprintf("%f", p.lon)},
		"current":       {"temperature_2m,relative_humidity_2m,apparent_temperature,precipitation,weather_code,wind_speed_10m,wind_direction_10m"},
		"daily":         {"temperature_2m_max,temperature_2m_min,precipitation_probability_max"},
		"timezone":      {"auto"},
		"forecast_days": {"1"},
	}.Encode()
	body, err := c.get(ctx, u, "application/json")
	if err != nil {
		return Weather{}, err
	}
	var resp forecastResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return Weather{}, fmt.Errorf("daily: forecast de Open-Meteo ilegible: %w", err)
	}
	if resp.Current.Temperature2m == nil {
		return Weather{}, fmt.Errorf("daily: Open-Meteo no devolvió temperatura actual para %s", p.name)
	}
	tz := resp.Timezone
	if tz == "" {
		tz = p.timezone
	}
	w := Weather{
		City: p.name, Region: p.region, Country: p.country,
		Latitude: p.lat, Longitude: p.lon, Timezone: tz,
		TemperatureC:     *resp.Current.Temperature2m,
		ApparentC:        resp.Current.ApparentTemperature,
		HumidityPct:      resp.Current.RelativeHumidity2m,
		PrecipitationMM:  resp.Current.Precipitation,
		WindKmh:          resp.Current.WindSpeed10m,
		WindDirectionDeg: resp.Current.WindDirection10m,
		ObservedAt:       parseOpenMeteoTime(resp.Current.Time, tz),
	}
	if resp.Current.WeatherCode != nil {
		w.WeatherCode = *resp.Current.WeatherCode
	}
	w.Condition = conditionES(w.WeatherCode)
	if len(resp.Daily.Temperature2mMax) > 0 {
		v := resp.Daily.Temperature2mMax[0]
		w.TodayMaxC = &v
	}
	if len(resp.Daily.Temperature2mMin) > 0 {
		v := resp.Daily.Temperature2mMin[0]
		w.TodayMinC = &v
	}
	if len(resp.Daily.PrecipitationProbabilityMax) > 0 {
		v := resp.Daily.PrecipitationProbabilityMax[0]
		w.PrecipitationProbPct = &v
	}
	return w, nil
}

// parseOpenMeteoTime parses the naive local timestamp Open-Meteo
// returns ("2026-12-15T15:00") in the city's timezone.
func parseOpenMeteoTime(s, tz string) time.Time {
	loc := time.UTC
	if tz != "" {
		if l, err := time.LoadLocation(tz); err == nil {
			loc = l
		} else if tz == "America/Bogota" {
			loc = bogota()
		}
	}
	for _, layout := range []string{"2006-01-02T15:04:05", "2006-01-02T15:04"} {
		if t, err := time.ParseInLocation(layout, s, loc); err == nil {
			return t
		}
	}
	return time.Time{}
}

// conditionES translates WMO weather codes (Open-Meteo) to Spanish.
func conditionES(code int) string {
	switch code {
	case 0:
		return "despejado"
	case 1:
		return "mayormente despejado"
	case 2:
		return "parcialmente nublado"
	case 3:
		return "nublado"
	case 45, 48:
		return "niebla"
	case 51, 53, 55:
		return "llovizna"
	case 56, 57:
		return "llovizna helada"
	case 61:
		return "lluvia ligera"
	case 63:
		return "lluvia moderada"
	case 65:
		return "lluvia fuerte"
	case 66, 67:
		return "lluvia helada"
	case 71, 73, 75, 77:
		return "nieve"
	case 80:
		return "chubascos ligeros"
	case 81:
		return "chubascos moderados"
	case 82:
		return "chubascos violentos"
	case 85, 86:
		return "chubascos de nieve"
	case 95:
		return "tormenta eléctrica"
	case 96, 99:
		return "tormenta eléctrica con granizo"
	default:
		return "condición no clasificada"
	}
}

// FormatWeather renders Weather as a deterministic Spanish template
// naming the source and the hour of the data. Zero model tokens.
func FormatWeather(w Weather) string {
	place := w.City
	if w.Region != "" {
		place += ", " + w.Region
	}
	if w.Country != "" {
		place += ", " + w.Country
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Clima en %s: %s °C, %s", place, formatES(w.TemperatureC, 1), w.Condition)
	if w.ApparentC != nil {
		fmt.Fprintf(&b, " (sensación térmica %s °C)", formatES(*w.ApparentC, 1))
	}
	b.WriteString(".")
	var details []string
	if w.HumidityPct != nil {
		details = append(details, "humedad "+formatES(*w.HumidityPct, 0)+" %")
	}
	if w.WindKmh != nil {
		d := "viento " + formatES(*w.WindKmh, 0) + " km/h"
		if w.WindDirectionDeg != nil {
			d += " desde " + compassES(*w.WindDirectionDeg)
		}
		details = append(details, d)
	}
	if w.PrecipitationMM != nil && *w.PrecipitationMM > 0 {
		details = append(details, "precipitación "+formatES(*w.PrecipitationMM, 1)+" mm")
	}
	if len(details) > 0 {
		b.WriteString(" " + capitalize(strings.Join(details, ", ")) + ".")
	}
	if w.TodayMinC != nil && w.TodayMaxC != nil {
		fmt.Fprintf(&b, " Hoy entre %s °C y %s °C", formatES(*w.TodayMinC, 1), formatES(*w.TodayMaxC, 1))
		if w.PrecipitationProbPct != nil {
			fmt.Fprintf(&b, ", probabilidad de lluvia hasta %s %%", formatES(*w.PrecipitationProbPct, 0))
		}
		b.WriteString(".")
	}
	source := w.Source
	if source == "" {
		source = "Open-Meteo"
	}
	fmt.Fprintf(&b, " Fuente: %s (sin clave)", source)
	if !w.ObservedAt.IsZero() {
		fmt.Fprintf(&b, ", datos de las %s", w.ObservedAt.Format("15:04"))
		if w.Timezone != "" {
			fmt.Fprintf(&b, " (%s)", w.Timezone)
		}
	}
	if !w.FetchedAt.IsZero() {
		fmt.Fprintf(&b, ", consultado a las %s America/Bogota", w.FetchedAt.In(bogota()).Format("15:04"))
	}
	b.WriteString(".")
	return b.String()
}

func compassES(deg float64) string {
	dirs := []string{"el norte", "el noreste", "el este", "el sureste", "el sur", "el suroeste", "el oeste", "el noroeste"}
	i := int((deg+22.5)/45) % 8
	if i < 0 {
		i += 8
	}
	return dirs[i]
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	if r[0] >= 'a' && r[0] <= 'z' {
		r[0] -= 'a' - 'A'
	}
	return string(r)
}

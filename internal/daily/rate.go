package daily

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Rate is Colombia's official TRM (Tasa Representativa del Mercado)
// for the dollar: the daily reference rate published through the open
// datos.gov.co dataset. It is NOT a live market price and NOT the
// price a casa de cambio pays; FormatRate says so explicitly.
type Rate struct {
	Pair      string    `json:"pair"`  // "USD/COP"
	Value     float64   `json:"value"` // COP per 1 USD
	Unit      string    `json:"unit,omitempty"`
	ValidFrom time.Time `json:"valid_from,omitempty"`
	ValidTo   time.Time `json:"valid_to,omitempty"`
	FetchedAt time.Time `json:"fetched_at"`
	Source    string    `json:"source"` // "datos.gov.co (TRM oficial)"
}

type trmRow struct {
	Valor         string `json:"valor"`
	Unidad        string `json:"unidad"`
	VigenciaDesde string `json:"vigenciadesde"`
	VigenciaHasta string `json:"vigenciahasta"`
}

// USDToCOP returns the latest official TRM from datos.gov.co. The
// feed is open and keyless (Socrata rate-limits anonymous callers,
// which the 45-minute cache keeps us well under). Cached in memory
// and, when CacheDir is set, on disk.
func (c *Client) USDToCOP(ctx context.Context) (Rate, error) {
	c.mu.Lock()
	if c.rateCache != nil && c.fresh(c.rateCache.FetchedAt) {
		r := c.rateCache.Value
		c.mu.Unlock()
		return r, nil
	}
	c.mu.Unlock()

	if entry, ok := readCacheFile[Rate](c.cacheFile("trm", "usd-cop")); ok && c.fresh(entry.FetchedAt) {
		c.mu.Lock()
		e := entry
		c.rateCache = &e
		c.mu.Unlock()
		return entry.Value, nil
	}

	u := c.base(c.TRMBaseURL, defaultTRMBaseURL) + "?" + url.Values{
		"$limit": {"1"},
		"$order": {"vigenciadesde DESC"},
	}.Encode()
	body, err := c.get(ctx, u, "application/json")
	if err != nil {
		return Rate{}, err
	}
	var rows []trmRow
	if err := json.Unmarshal(body, &rows); err != nil {
		return Rate{}, fmt.Errorf("daily: TRM de datos.gov.co ilegible: %w", err)
	}
	if len(rows) == 0 {
		return Rate{}, fmt.Errorf("daily: datos.gov.co no devolvió filas de TRM")
	}
	value, err := parseTRMValue(rows[0].Valor)
	if err != nil {
		return Rate{}, err
	}
	r := Rate{
		Pair:      "USD/COP",
		Value:     value,
		Unit:      rows[0].Unidad,
		ValidFrom: parseTRMDate(rows[0].VigenciaDesde),
		ValidTo:   parseTRMDate(rows[0].VigenciaHasta),
		FetchedAt: c.now(),
		Source:    "datos.gov.co (TRM oficial)",
	}
	entry := cacheEntry[Rate]{FetchedAt: r.FetchedAt, Value: r}
	c.mu.Lock()
	c.rateCache = &entry
	c.mu.Unlock()
	writeCacheFile(c.cacheFile("trm", "usd-cop"), entry)
	return r, nil
}

func parseTRMValue(s string) (float64, error) {
	s = strings.TrimSpace(strings.ReplaceAll(s, ",", "."))
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || v <= 0 {
		return 0, fmt.Errorf("daily: valor de TRM no numérico: %q", s)
	}
	return v, nil
}

func parseTRMDate(s string) time.Time {
	for _, layout := range []string{"2006-01-02T15:04:05.000", "2006-01-02T15:04:05", "2006-01-02"} {
		if t, err := time.ParseInLocation(layout, strings.TrimSpace(s), bogota()); err == nil {
			return t
		}
	}
	return time.Time{}
}

// FormatRate renders the TRM as a deterministic Spanish template
// that is honest about what the number is: the official daily
// reference, not a live or street price.
func FormatRate(r Rate) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Dólar: 1 USD = %s COP según la TRM oficial", formatES(r.Value, 2))
	if !r.ValidFrom.IsZero() {
		fmt.Fprintf(&b, " vigente desde el %s", r.ValidFrom.Format("2006-01-02"))
		if !r.ValidTo.IsZero() && !r.ValidTo.Equal(r.ValidFrom) {
			fmt.Fprintf(&b, " hasta el %s", r.ValidTo.Format("2006-01-02"))
		}
	}
	source := r.Source
	if source == "" {
		source = "datos.gov.co (TRM oficial)"
	}
	fmt.Fprintf(&b, ". Es la tasa diaria de referencia, no un precio en vivo ni de casa de cambio. Fuente: %s", source)
	if !r.FetchedAt.IsZero() {
		fmt.Fprintf(&b, ", consultado a las %s America/Bogota", r.FetchedAt.In(bogota()).Format("15:04"))
	}
	b.WriteString(".")
	return b.String()
}

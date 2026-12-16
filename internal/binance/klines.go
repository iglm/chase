package binance

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Kline is one candlestick from /api/v3/klines. Binance sends each
// candle as a positional array, not an object:
//
//	[openTime, open, high, low, close, volume, closeTime,
//	 quoteAssetVolume, numberOfTrades, ...]
//
// Times are milliseconds since epoch; prices/volumes are decimal
// strings. They are parsed to float64 here because candles feed
// indicators, never order placement (orders keep string precision).
type Kline struct {
	OpenTime    time.Time
	Open        float64
	High        float64
	Low         float64
	Close       float64
	Volume      float64
	CloseTime   time.Time
	QuoteVolume float64
	Trades      int64
}

// validIntervals is the candle interval set Chase accepts. "1W" is
// accepted and normalized to Binance's "1w".
var validIntervals = map[string]bool{
	"1m": true, "3m": true, "5m": true, "15m": true, "30m": true,
	"1h": true, "2h": true, "4h": true, "6h": true, "8h": true, "12h": true,
	"1d": true, "3d": true, "1w": true,
}

// NormalizeInterval returns the canonical interval ("1W" -> "1w")
// or "" when the interval is not supported.
func NormalizeInterval(interval string) string {
	iv := strings.TrimSpace(interval)
	if iv == "1W" {
		iv = "1w"
	}
	if validIntervals[iv] {
		return iv
	}
	return ""
}

func parseKlineFloat(raw json.RawMessage) (float64, error) {
	s := strings.Trim(string(raw), `"`)
	return strconv.ParseFloat(s, 64)
}

func parseKlineMillis(raw json.RawMessage) (time.Time, error) {
	ms, err := strconv.ParseInt(strings.Trim(string(raw), `"`), 10, 64)
	if err != nil {
		return time.Time{}, err
	}
	return time.UnixMilli(ms).UTC(), nil
}

// Klines returns up to limit candles for symbol/interval from the
// public /api/v3/klines endpoint (no signature, works read-only).
// limit <= 0 defaults to 100; values above Binance's 1000 cap are
// clamped.
func (c *Client) Klines(ctx context.Context, symbol, interval string, limit int) ([]Kline, error) {
	syms, err := normalizeSymbols([]string{symbol})
	if err != nil {
		return nil, err
	}
	iv := NormalizeInterval(interval)
	if iv == "" {
		return nil, fmt.Errorf("intervalo inválido %q (usa 1m,3m,5m,15m,30m,1h,2h,4h,6h,8h,12h,1d,3d,1w)", interval)
	}
	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}
	params := url.Values{
		"symbol":   {syms[0]},
		"interval": {iv},
		"limit":    {strconv.Itoa(limit)},
	}
	var rows [][]json.RawMessage
	if err := c.do(ctx, http.MethodGet, "/api/v3/klines", params, false, &rows); err != nil {
		return nil, err
	}
	out := make([]Kline, 0, len(rows))
	for i, row := range rows {
		if len(row) < 6 {
			return nil, fmt.Errorf("vela %d de Binance incompleta (%d campos)", i, len(row))
		}
		var k Kline
		var err error
		if k.OpenTime, err = parseKlineMillis(row[0]); err != nil {
			return nil, fmt.Errorf("vela %d: openTime ilegible", i)
		}
		fields := []struct {
			idx int
			dst *float64
		}{{1, &k.Open}, {2, &k.High}, {3, &k.Low}, {4, &k.Close}, {5, &k.Volume}}
		for _, f := range fields {
			if *f.dst, err = parseKlineFloat(row[f.idx]); err != nil {
				return nil, fmt.Errorf("vela %d: campo %d no numérico", i, f.idx)
			}
		}
		if len(row) > 6 {
			k.CloseTime, _ = parseKlineMillis(row[6])
		}
		if len(row) > 7 {
			k.QuoteVolume, _ = parseKlineFloat(row[7])
		}
		if len(row) > 8 {
			k.Trades, _ = strconv.ParseInt(strings.Trim(string(row[8]), `"`), 10, 64)
		}
		out = append(out, k)
	}
	return out, nil
}

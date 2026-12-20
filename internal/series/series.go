// Package series provides time-series operations using only the Go
// standard library: dated series, resampling, moving averages, linear
// trend, simple seasonal decomposition, linear forecasting with a
// prediction interval, gap detection with declared filling, and
// period-over-period percentage change.
//
// Conventions (declared, never implicit):
//   - A Series is sorted by time, has no duplicate timestamps and no
//     NaN/Inf values; New enforces this.
//   - Resample only emits buckets that contain data; it never invents
//     empty buckets. Use Gaps/FillGaps to see and fill missing periods.
//   - Weekly buckets start on Monday; monthly buckets on day 1; daily
//     buckets at midnight, all in each point's own location.
//   - FillGaps reports exactly which timestamps were imputed.
//   - Percentage change is expressed in percent (5 means +5%).
package series

import (
	"fmt"
	"math"
	"sort"
	"time"
)

// Point is a single dated observation.
type Point struct {
	Time  time.Time
	Value float64
}

// Series is an ordered set of dated observations.
type Series struct {
	Points []Point
}

// New validates and sorts a copy of points. It rejects zero times,
// duplicate timestamps and non-finite values.
func New(points []Point) (Series, error) {
	out := make([]Point, len(points))
	copy(out, points)
	for _, p := range out {
		if p.Time.IsZero() {
			return Series{}, fmt.Errorf("series: punto con fecha cero")
		}
		if math.IsNaN(p.Value) || math.IsInf(p.Value, 0) {
			return Series{}, fmt.Errorf("series: valor no finito en %s", p.Time.Format(time.RFC3339))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Time.Before(out[j].Time) })
	for i := 1; i < len(out); i++ {
		if out[i].Time.Equal(out[i-1].Time) {
			return Series{}, fmt.Errorf("series: fecha duplicada %s", out[i].Time.Format(time.RFC3339))
		}
	}
	return Series{Points: out}, nil
}

// Len returns the number of points.
func (s Series) Len() int { return len(s.Points) }

// Values returns the values in chronological order.
func (s Series) Values() []float64 {
	v := make([]float64, len(s.Points))
	for i, p := range s.Points {
		v[i] = p.Value
	}
	return v
}

// Times returns the timestamps in chronological order.
func (s Series) Times() []time.Time {
	t := make([]time.Time, len(s.Points))
	for i, p := range s.Points {
		t[i] = p.Time
	}
	return t
}

func (s Series) require(n int, op string) error {
	if len(s.Points) < n {
		return fmt.Errorf("series: %s requiere al menos %d puntos, hay %d", op, n, len(s.Points))
	}
	return nil
}

// Frequency is a calendar bucket size.
type Frequency int

const (
	Daily  Frequency = iota
	Weekly           // weeks start on Monday
	Monthly
)

func (f Frequency) valid() bool { return f == Daily || f == Weekly || f == Monthly }

// BucketStart returns the start of the calendar bucket containing t.
func BucketStart(t time.Time, f Frequency) time.Time {
	y, m, d := t.Date()
	day := time.Date(y, m, d, 0, 0, 0, 0, t.Location())
	switch f {
	case Weekly:
		// Weekday: Sunday=0..Saturday=6; offset back to Monday.
		offset := (int(day.Weekday()) + 6) % 7
		return day.AddDate(0, 0, -offset)
	case Monthly:
		return time.Date(y, m, 1, 0, 0, 0, 0, t.Location())
	default: // Daily
		return day
	}
}

// nextBucket advances a bucket start by one period.
func nextBucket(t time.Time, f Frequency) time.Time {
	switch f {
	case Weekly:
		return t.AddDate(0, 0, 7)
	case Monthly:
		return t.AddDate(0, 1, 0)
	default:
		return t.AddDate(0, 0, 1)
	}
}

// Aggregation selects how values inside a bucket are combined.
type Aggregation int

const (
	AggMean Aggregation = iota
	AggSum
	AggMin
	AggMax
	AggFirst
	AggLast
	AggCount
)

func aggregate(vals []float64, agg Aggregation) float64 {
	switch agg {
	case AggSum, AggMean:
		sum := 0.0
		for _, v := range vals {
			sum += v
		}
		if agg == AggMean {
			return sum / float64(len(vals))
		}
		return sum
	case AggMin:
		m := vals[0]
		for _, v := range vals[1:] {
			m = math.Min(m, v)
		}
		return m
	case AggMax:
		m := vals[0]
		for _, v := range vals[1:] {
			m = math.Max(m, v)
		}
		return m
	case AggFirst:
		return vals[0]
	case AggLast:
		return vals[len(vals)-1]
	case AggCount:
		return float64(len(vals))
	}
	return math.NaN()
}

// Resample groups points into daily, weekly (Monday-start) or monthly
// buckets and aggregates each bucket. Only buckets containing data are
// emitted, stamped at the bucket start; missing buckets are not invented.
func (s Series) Resample(f Frequency, agg Aggregation) (Series, error) {
	if !f.valid() {
		return Series{}, fmt.Errorf("series: frecuencia inválida %d", int(f))
	}
	if agg < AggMean || agg > AggCount {
		return Series{}, fmt.Errorf("series: agregación inválida %d", int(agg))
	}
	if len(s.Points) == 0 {
		return Series{}, nil
	}
	var out []Point
	var bucket time.Time
	var vals []float64
	flush := func() {
		if len(vals) > 0 {
			out = append(out, Point{Time: bucket, Value: aggregate(vals, agg)})
		}
	}
	for _, p := range s.Points {
		b := BucketStart(p.Time, f)
		if len(vals) == 0 || !b.Equal(bucket) {
			flush()
			bucket, vals = b, nil
		}
		vals = append(vals, p.Value)
	}
	flush()
	return Series{Points: out}, nil
}

// MovingAverage is the trailing simple moving average over window points.
// The first window-1 points produce no output; each output is stamped at
// the last point of its window.
func (s Series) MovingAverage(window int) (Series, error) {
	if window < 1 {
		return Series{}, fmt.Errorf("series: ventana debe ser >= 1, es %d", window)
	}
	if err := s.require(window, "media móvil simple"); err != nil {
		return Series{}, err
	}
	out := make([]Point, 0, len(s.Points)-window+1)
	sum := 0.0
	for i, p := range s.Points {
		sum += p.Value
		if i >= window {
			sum -= s.Points[i-window].Value
		}
		if i >= window-1 {
			out = append(out, Point{Time: p.Time, Value: sum / float64(window)})
		}
	}
	return Series{Points: out}, nil
}

// ExponentialMovingAverage applies EMA_t = alpha*x_t + (1-alpha)*EMA_{t-1},
// seeded with the first value, so the output has the same length and dates.
func (s Series) ExponentialMovingAverage(alpha float64) (Series, error) {
	if alpha <= 0 || alpha > 1 || math.IsNaN(alpha) {
		return Series{}, fmt.Errorf("series: alpha debe estar en (0,1], es %v", alpha)
	}
	if err := s.require(1, "media móvil exponencial"); err != nil {
		return Series{}, err
	}
	out := make([]Point, len(s.Points))
	ema := s.Points[0].Value
	out[0] = Point{Time: s.Points[0].Time, Value: ema}
	for i := 1; i < len(s.Points); i++ {
		ema = alpha*s.Points[i].Value + (1-alpha)*ema
		out[i] = Point{Time: s.Points[i].Time, Value: ema}
	}
	return Series{Points: out}, nil
}

// ExponentialMovingAverageSpan is EMA with alpha = 2/(span+1).
func (s Series) ExponentialMovingAverageSpan(span int) (Series, error) {
	if span < 1 {
		return Series{}, fmt.Errorf("series: span debe ser >= 1, es %d", span)
	}
	return s.ExponentialMovingAverage(2.0 / float64(span+1))
}

// Trend is an ordinary-least-squares line value = Intercept +
// SlopePerDay * (days since Origin).
type Trend struct {
	Origin         time.Time
	Intercept      float64
	SlopePerDay    float64
	RSquared       float64
	ResidualStdDev float64 // sqrt(SSres/(n-2)); 0 when n == 2
	N              int

	xMean float64 // days since Origin, for prediction intervals
	sxx   float64
}

// Predict evaluates the trend line at t.
func (tr Trend) Predict(t time.Time) float64 {
	return tr.Intercept + tr.SlopePerDay*t.Sub(tr.Origin).Hours()/24
}

// LinearTrend fits OLS with x = elapsed days since the first point, so
// irregular spacing is handled honestly instead of assuming equal steps.
func (s Series) LinearTrend() (Trend, error) {
	if err := s.require(2, "tendencia lineal"); err != nil {
		return Trend{}, err
	}
	origin := s.Points[0].Time
	n := float64(len(s.Points))
	var sx, sy float64
	xs := make([]float64, len(s.Points))
	for i, p := range s.Points {
		xs[i] = p.Time.Sub(origin).Hours() / 24
		sx += xs[i]
		sy += p.Value
	}
	xMean, yMean := sx/n, sy/n
	var sxx, sxy, sst float64
	for i, p := range s.Points {
		dx := xs[i] - xMean
		sxx += dx * dx
		sxy += dx * (p.Value - yMean)
		dy := p.Value - yMean
		sst += dy * dy
	}
	if sxx == 0 {
		return Trend{}, fmt.Errorf("series: tendencia indefinida, todas las fechas coinciden")
	}
	slope := sxy / sxx
	intercept := yMean - slope*xMean
	var ssRes float64
	for i, p := range s.Points {
		r := p.Value - (intercept + slope*xs[i])
		ssRes += r * r
	}
	tr := Trend{Origin: origin, Intercept: intercept, SlopePerDay: slope,
		N: len(s.Points), xMean: xMean, sxx: sxx}
	if sst > 0 {
		tr.RSquared = 1 - ssRes/sst
	} else {
		tr.RSquared = 1
	}
	if len(s.Points) > 2 {
		tr.ResidualStdDev = math.Sqrt(ssRes / float64(len(s.Points)-2))
	}
	return tr, nil
}

// SeasonalKind selects the calendar grouping for seasonal indices.
type SeasonalKind int

const (
	ByMonth   SeasonalKind = iota // keys 1..12
	ByWeekday                     // keys 0=Sunday .. 6=Saturday
)

func seasonalKey(t time.Time, kind SeasonalKind) int {
	if kind == ByWeekday {
		return int(t.Weekday())
	}
	return int(t.Month())
}

// SeasonalIndices returns, per calendar group present in the series,
// mean(group)/mean(overall). An index of 1.2 means that group runs 20%
// above the overall mean. Groups with no data are absent from the map.
func (s Series) SeasonalIndices(kind SeasonalKind) (map[int]float64, error) {
	if kind != ByMonth && kind != ByWeekday {
		return nil, fmt.Errorf("series: tipo estacional inválido %d", int(kind))
	}
	if err := s.require(1, "índices estacionales"); err != nil {
		return nil, err
	}
	sums := map[int]float64{}
	counts := map[int]int{}
	total := 0.0
	for _, p := range s.Points {
		k := seasonalKey(p.Time, kind)
		sums[k] += p.Value
		counts[k]++
		total += p.Value
	}
	overall := total / float64(len(s.Points))
	if overall == 0 {
		return nil, fmt.Errorf("series: índices estacionales indefinidos, media global cero")
	}
	out := make(map[int]float64, len(sums))
	for k, sum := range sums {
		out[k] = (sum / float64(counts[k])) / overall
	}
	return out, nil
}

// Decomposition is a simple multiplicative decomposition:
// value ≈ Trend * SeasonalIndex, with Residual = value - Trend*index.
type Decomposition struct {
	Trend    Series    // linear trend fitted on the deseasonalized series
	Seasonal []float64 // seasonal index aligned with the input points
	Residual Series    // value - trend*seasonal, same dates as input
	Indices  map[int]float64
}

// Decompose computes seasonal indices, deseasonalizes (value/index), fits
// a linear trend to the deseasonalized series and reports residuals.
func (s Series) Decompose(kind SeasonalKind) (Decomposition, error) {
	indices, err := s.SeasonalIndices(kind)
	if err != nil {
		return Decomposition{}, err
	}
	deseason := make([]Point, len(s.Points))
	seasonal := make([]float64, len(s.Points))
	for i, p := range s.Points {
		idx := indices[seasonalKey(p.Time, kind)]
		if idx == 0 {
			return Decomposition{}, fmt.Errorf("series: índice estacional cero en %s", p.Time.Format("2006-01-02"))
		}
		seasonal[i] = idx
		deseason[i] = Point{Time: p.Time, Value: p.Value / idx}
	}
	ds, err := New(deseason)
	if err != nil {
		return Decomposition{}, err
	}
	tr, err := ds.LinearTrend()
	if err != nil {
		return Decomposition{}, err
	}
	trendPts := make([]Point, len(s.Points))
	residPts := make([]Point, len(s.Points))
	for i, p := range s.Points {
		tv := tr.Predict(p.Time)
		trendPts[i] = Point{Time: p.Time, Value: tv}
		residPts[i] = Point{Time: p.Time, Value: p.Value - tv*seasonal[i]}
	}
	return Decomposition{
		Trend: Series{Points: trendPts}, Seasonal: seasonal,
		Residual: Series{Points: residPts}, Indices: indices,
	}, nil
}

// ForecastPoint is one forecast step with its prediction interval.
type ForecastPoint struct {
	Time  time.Time
	Value float64
	Lower float64
	Upper float64
}

// ForecastLinear extrapolates the OLS trend steps periods ahead at the
// given frequency, starting one period after the last point's bucket.
// The interval is the standard OLS prediction interval
// yhat ± z * s * sqrt(1 + 1/n + (x-xMean)^2/Sxx), with s the residual
// standard deviation. Pass z = 1.96 for an approximate 95% interval;
// z == 0 selects 1.96.
func (s Series) ForecastLinear(steps int, f Frequency, z float64) ([]ForecastPoint, error) {
	if steps < 1 {
		return nil, fmt.Errorf("series: pasos de pronóstico debe ser >= 1, es %d", steps)
	}
	if !f.valid() {
		return nil, fmt.Errorf("series: frecuencia inválida %d", int(f))
	}
	if z == 0 {
		z = 1.96
	}
	if z < 0 || math.IsNaN(z) {
		return nil, fmt.Errorf("series: z debe ser positivo, es %v", z)
	}
	tr, err := s.LinearTrend()
	if err != nil {
		return nil, err
	}
	out := make([]ForecastPoint, 0, steps)
	t := BucketStart(s.Points[len(s.Points)-1].Time, f)
	n := float64(tr.N)
	for i := 0; i < steps; i++ {
		t = nextBucket(t, f)
		x := t.Sub(tr.Origin).Hours() / 24
		yhat := tr.Intercept + tr.SlopePerDay*x
		half := z * tr.ResidualStdDev * math.Sqrt(1+1/n+(x-tr.xMean)*(x-tr.xMean)/tr.sxx)
		out = append(out, ForecastPoint{Time: t, Value: yhat, Lower: yhat - half, Upper: yhat + half})
	}
	return out, nil
}

// Gaps returns the bucket starts, at frequency f, between the first and
// last observed buckets (inclusive) that contain no observation.
func (s Series) Gaps(f Frequency) ([]time.Time, error) {
	if !f.valid() {
		return nil, fmt.Errorf("series: frecuencia inválida %d", int(f))
	}
	if len(s.Points) == 0 {
		return nil, nil
	}
	present := map[time.Time]bool{}
	for _, p := range s.Points {
		present[BucketStart(p.Time, f)] = true
	}
	first := BucketStart(s.Points[0].Time, f)
	last := BucketStart(s.Points[len(s.Points)-1].Time, f)
	var gaps []time.Time
	for t := first; !t.After(last); t = nextBucket(t, f) {
		if !present[t] {
			gaps = append(gaps, t)
		}
	}
	return gaps, nil
}

// FillMethod declares how missing periods are imputed.
type FillMethod int

const (
	FillZero     FillMethod = iota
	FillForward             // last observed value carried forward
	FillBackward            // next observed value carried backward
	FillMean                // mean of observed values
	FillLinear              // linear interpolation in time between neighbours
)

// FillResult is the filled series plus the declared list of imputed dates.
type FillResult struct {
	Series Series
	Filled []time.Time // timestamps that were imputed, never silent
}

// FillGaps returns a series with one point per bucket at frequency f
// between the first and last observed buckets, imputing missing buckets
// with the declared method and reporting every imputed timestamp in
// Filled. It refuses series with more than one point per bucket: resample
// first so the aggregation is explicit.
func (s Series) FillGaps(f Frequency, method FillMethod) (FillResult, error) {
	if !f.valid() {
		return FillResult{}, fmt.Errorf("series: frecuencia inválida %d", int(f))
	}
	if method < FillZero || method > FillLinear {
		return FillResult{}, fmt.Errorf("series: método de relleno inválido %d", int(method))
	}
	if err := s.require(1, "relleno de huecos"); err != nil {
		return FillResult{}, err
	}
	observed := map[time.Time]float64{}
	for _, p := range s.Points {
		b := BucketStart(p.Time, f)
		if _, dup := observed[b]; dup {
			return FillResult{}, fmt.Errorf("series: más de un punto en el periodo %s; remuestree antes de rellenar", b.Format("2006-01-02"))
		}
		observed[b] = p.Value
	}
	first := BucketStart(s.Points[0].Time, f)
	last := BucketStart(s.Points[len(s.Points)-1].Time, f)

	mean := 0.0
	for _, v := range observed {
		mean += v
	}
	mean /= float64(len(observed))

	var buckets []time.Time
	for t := first; !t.After(last); t = nextBucket(t, f) {
		buckets = append(buckets, t)
	}
	// Neighbour lookup for forward/backward/linear fills.
	prevVal := make([]float64, len(buckets))
	nextVal := make([]float64, len(buckets))
	prevIdx := make([]int, len(buckets))
	nextIdx := make([]int, len(buckets))
	lastSeen, lastSeenIdx := math.NaN(), -1
	for i, b := range buckets {
		if v, ok := observed[b]; ok {
			lastSeen, lastSeenIdx = v, i
		}
		prevVal[i], prevIdx[i] = lastSeen, lastSeenIdx
	}
	nextSeen, nextSeenIdx := math.NaN(), -1
	for i := len(buckets) - 1; i >= 0; i-- {
		if v, ok := observed[buckets[i]]; ok {
			nextSeen, nextSeenIdx = v, i
		}
		nextVal[i], nextIdx[i] = nextSeen, nextSeenIdx
	}

	out := make([]Point, 0, len(buckets))
	var filled []time.Time
	for i, b := range buckets {
		if v, ok := observed[b]; ok {
			out = append(out, Point{Time: b, Value: v})
			continue
		}
		var v float64
		switch method {
		case FillZero:
			v = 0
		case FillMean:
			v = mean
		case FillForward:
			v = prevVal[i]
		case FillBackward:
			v = nextVal[i]
		case FillLinear:
			// Both neighbours exist: gaps are interior by construction.
			span := buckets[nextIdx[i]].Sub(buckets[prevIdx[i]]).Hours()
			frac := b.Sub(buckets[prevIdx[i]]).Hours() / span
			v = prevVal[i] + frac*(nextVal[i]-prevVal[i])
		}
		out = append(out, Point{Time: b, Value: v})
		filled = append(filled, b)
	}
	return FillResult{Series: Series{Points: out}, Filled: filled}, nil
}

// PctChange returns period-over-period percentage change over the given
// lag in points: (v_t / v_{t-lag} - 1) * 100, stamped at t. Points whose
// base value is zero are skipped (the change is undefined, not invented).
func (s Series) PctChange(lag int) (Series, error) {
	if lag < 1 {
		return Series{}, fmt.Errorf("series: rezago debe ser >= 1, es %d", lag)
	}
	if err := s.require(lag+1, "variación porcentual"); err != nil {
		return Series{}, err
	}
	var out []Point
	for i := lag; i < len(s.Points); i++ {
		base := s.Points[i-lag].Value
		if base == 0 {
			continue
		}
		out = append(out, Point{
			Time:  s.Points[i].Time,
			Value: (s.Points[i].Value/base - 1) * 100,
		})
	}
	return Series{Points: out}, nil
}

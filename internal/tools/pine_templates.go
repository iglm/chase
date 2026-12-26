package tools

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"text/template"
)

type pineTemplateData struct {
	Name string
}

var pineTemplates = map[string]*template.Template{
	"bollinger": template.Must(template.New("pine5_bollinger").Parse(`//@version=5
strategy("{{.Name}}", overlay=true, default_qty_type=strategy.percent_of_equity, default_qty_value=10.00)

length = input.int(20, "BB Length", minval=2)
mult   = input.float(2.0, "BB Mult", minval=0.1, step=0.1)

[basis, upper, lower] = ta.bb(close, length, mult)

longCond  = ta.crossover(close, lower)
shortCond = ta.crossunder(close, upper)

if (longCond)
    strategy.entry("LONG", strategy.long)
    alert('{"action":"BUY","strategy":"bollinger","symbol":"' + syminfo.ticker + '","price":' + str.tostring(close) + ',"band":' + str.tostring(lower) + '}', alert.freq_once_per_bar_close)

if (shortCond)
    strategy.entry("SHORT", strategy.short)
    alert('{"action":"SELL","strategy":"bollinger","symbol":"' + syminfo.ticker + '","price":' + str.tostring(close) + ',"band":' + str.tostring(upper) + '}', alert.freq_once_per_bar_close)

plot(basis, color=color.gray, title="BB Basis")
plot(upper, color=color.red, title="BB Upper")
plot(lower, color=color.green, title="BB Lower")
`)),
	"macd": template.Must(template.New("pine5_macd").Parse(`//@version=5
strategy("{{.Name}}", overlay=false, default_qty_type=strategy.percent_of_equity, default_qty_value=10.00)

fastLen   = input.int(12, "Fast Length", minval=2)
slowLen   = input.int(26, "Slow Length", minval=3)
signalLen = input.int(9, "Signal Length", minval=2)

[macdLine, signalLine, histLine] = ta.macd(close, fastLen, slowLen, signalLen)

longCond  = ta.crossover(macdLine, signalLine)
shortCond = ta.crossunder(macdLine, signalLine)

if (longCond)
    strategy.entry("LONG", strategy.long)
    alert('{"action":"BUY","strategy":"macd","symbol":"' + syminfo.ticker + '","price":' + str.tostring(close) + ',"macd":' + str.tostring(macdLine) + ',"signal":' + str.tostring(signalLine) + '}', alert.freq_once_per_bar_close)

if (shortCond)
    strategy.entry("SHORT", strategy.short)
    alert('{"action":"SELL","strategy":"macd","symbol":"' + syminfo.ticker + '","price":' + str.tostring(close) + ',"macd":' + str.tostring(macdLine) + ',"signal":' + str.tostring(signalLine) + '}', alert.freq_once_per_bar_close)

plot(macdLine, color=color.blue, title="MACD")
plot(signalLine, color=color.orange, title="Signal")
plot(histLine, style=plot.style_histogram, color=histLine >= 0 ? color.teal : color.red, title="Histogram")
`)),
	"donchian": template.Must(template.New("pine5_donchian").Parse(`//@version=5
strategy("{{.Name}}", overlay=true, default_qty_type=strategy.percent_of_equity, default_qty_value=10.00)

length = input.int(20, "Donchian Length", minval=2)

upper = ta.highest(high, length)[1]
lower = ta.lowest(low, length)[1]
mid   = math.avg(upper, lower)

longCond  = ta.crossover(close, upper)
shortCond = ta.crossunder(close, lower)

if (longCond)
    strategy.entry("LONG", strategy.long)
    alert('{"action":"BUY","strategy":"donchian","symbol":"' + syminfo.ticker + '","price":' + str.tostring(close) + ',"breakout":' + str.tostring(upper) + '}', alert.freq_once_per_bar_close)

if (shortCond)
    strategy.entry("SHORT", strategy.short)
    alert('{"action":"SELL","strategy":"donchian","symbol":"' + syminfo.ticker + '","price":' + str.tostring(close) + ',"breakout":' + str.tostring(lower) + '}', alert.freq_once_per_bar_close)

plot(upper, color=color.green, title="Donchian Upper")
plot(mid, color=color.gray, title="Donchian Mid")
plot(lower, color=color.red, title="Donchian Lower")
`)),
	"supertrend": template.Must(template.New("pine5_supertrend").Parse(`//@version=5
strategy("{{.Name}}", overlay=true, default_qty_type=strategy.percent_of_equity, default_qty_value=10.00)

atrPeriod = input.int(10, "ATR Period", minval=1)
factor    = input.float(3.0, "Factor", minval=0.1, step=0.1)

[stValue, direction] = ta.supertrend(factor, atrPeriod)

longCond  = ta.crossunder(direction, 0)
shortCond = ta.crossover(direction, 0)

if (longCond)
    strategy.entry("LONG", strategy.long)
    alert('{"action":"BUY","strategy":"supertrend","symbol":"' + syminfo.ticker + '","price":' + str.tostring(close) + ',"supertrend":' + str.tostring(stValue) + '}', alert.freq_once_per_bar_close)

if (shortCond)
    strategy.entry("SHORT", strategy.short)
    alert('{"action":"SELL","strategy":"supertrend","symbol":"' + syminfo.ticker + '","price":' + str.tostring(close) + ',"supertrend":' + str.tostring(stValue) + '}', alert.freq_once_per_bar_close)

plot(stValue, color=direction < 0 ? color.green : color.red, title="Supertrend")
`)),
}

var pineV4OnlyCalls = []struct {
	name        string
	replacement string
	re          *regexp.Regexp
}{
	{"study(", "indicator(", regexp.MustCompile(`(^|[^a-zA-Z0-9_.])study\s*\(`)},
	{"security(", "request.security(", regexp.MustCompile(`(^|[^a-zA-Z0-9_.])security\s*\(`)},
	{"sma(", "ta.sma(", regexp.MustCompile(`(^|[^a-zA-Z0-9_.])sma\s*\(`)},
	{"ema(", "ta.ema(", regexp.MustCompile(`(^|[^a-zA-Z0-9_.])ema\s*\(`)},
	{"rsi(", "ta.rsi(", regexp.MustCompile(`(^|[^a-zA-Z0-9_.])rsi\s*\(`)},
	{"macd(", "ta.macd(", regexp.MustCompile(`(^|[^a-zA-Z0-9_.])macd\s*\(`)},
	{"bb(", "ta.bb(", regexp.MustCompile(`(^|[^a-zA-Z0-9_.])bb\s*\(`)},
	{"supertrend(", "ta.supertrend(", regexp.MustCompile(`(^|[^a-zA-Z0-9_.])supertrend\s*\(`)},
	{"highest(", "ta.highest(", regexp.MustCompile(`(^|[^a-zA-Z0-9_.])highest\s*\(`)},
	{"lowest(", "ta.lowest(", regexp.MustCompile(`(^|[^a-zA-Z0-9_.])lowest\s*\(`)},
	{"crossover(", "ta.crossover(", regexp.MustCompile(`(^|[^a-zA-Z0-9_.])crossover\s*\(`)},
	{"crossunder(", "ta.crossunder(", regexp.MustCompile(`(^|[^a-zA-Z0-9_.])crossunder\s*\(`)},
	{"atr(", "ta.atr(", regexp.MustCompile(`(^|[^a-zA-Z0-9_.])atr\s*\(`)},
	{"tostring(", "str.tostring(", regexp.MustCompile(`(^|[^a-zA-Z0-9_.])tostring\s*\(`)},
	{"iff(", "ternary ? :", regexp.MustCompile(`(^|[^a-zA-Z0-9_.])iff\s*\(`)},
}

// GeneratePineTemplate renders a deterministic Pine Script v5 strategy template
// with JSON alert() payloads for TradingView webhooks.
// Supported kinds: "bollinger", "macd", "donchian", "supertrend".
func GeneratePineTemplate(kind, name string) (string, error) {
	key := strings.ToLower(strings.TrimSpace(kind))
	tmpl, ok := pineTemplates[key]
	if !ok {
		return "", fmt.Errorf("unsupported pine template kind %q (supported: bollinger, macd, donchian, supertrend)", kind)
	}

	cleanName := strings.TrimSpace(name)
	cleanName = strings.ReplaceAll(cleanName, `"`, `'`)
	cleanName = strings.ReplaceAll(cleanName, "\r", " ")
	cleanName = strings.ReplaceAll(cleanName, "\n", " ")
	if cleanName == "" {
		cleanName = "Chase " + strings.ToUpper(key[:1]) + key[1:] + " Strategy"
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, pineTemplateData{Name: cleanName}); err != nil {
		return "", fmt.Errorf("render pine template %q: %w", key, err)
	}
	return buf.String(), nil
}

// ValidatePineV5 checks a Pine Script source string for basic v5 compliance:
//   - presence of the //@version=5 directive
//   - balanced parentheses outside strings and comments
//   - absence of common Pine v4-only function calls
func ValidatePineV5(src string) []string {
	var issues []string

	hasV5 := false
	for _, line := range strings.Split(src, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "//@version=5" {
			hasV5 = true
			break
		}
		if trimmed == "" || strings.HasPrefix(trimmed, "//") {
			continue
		}
		break
	}
	if !hasV5 {
		issues = append(issues, "missing //@version=5 directive")
	}

	stripped := stripPineCommentsAndStrings(src)

	depth := 0
	for _, r := range stripped {
		switch r {
		case '(':
			depth++
		case ')':
			depth--
			if depth < 0 {
				issues = append(issues, "unbalanced parentheses: unexpected ')'")
				depth = 0
			}
		}
	}
	if depth > 0 {
		issues = append(issues, fmt.Sprintf("unbalanced parentheses: %d unclosed '('", depth))
	}

	for _, check := range pineV4OnlyCalls {
		if check.re.MatchString(stripped) {
			issues = append(issues, fmt.Sprintf("v4-only call %s found (use %s)", check.name, check.replacement))
		}
	}

	return issues
}

func stripPineCommentsAndStrings(src string) string {
	var b strings.Builder
	b.Grow(len(src))

	var quote byte
	inComment := false
	for i := 0; i < len(src); i++ {
		c := src[i]
		if inComment {
			if c == '\n' {
				inComment = false
				b.WriteByte(c)
			}
			continue
		}
		if quote != 0 {
			if c == '\\' && i+1 < len(src) {
				i++
				continue
			}
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == '/' && i+1 < len(src) && src[i+1] == '/' {
			inComment = true
			i++
			continue
		}
		if c == '"' || c == '\'' {
			quote = c
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}

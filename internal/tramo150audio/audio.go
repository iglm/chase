// Package tramo150audio implements the deterministic, 0-token cores of
// ideas 1-10 (audio/voice) that do not need a model or hardware:
// voice-note provenance/intent (1), whisper model choice + SHA-256
// verification (2), TTS chunking (4), extractive meeting minutes with
// timestamps (5), heuristic farm-sound features (6), WAV cleanup:
// normalize + silence trim (8), SRT/VTT subtitles + reading resume (9),
// and dictated-data redaction (10). Transcription/TTS engines and the
// wake-word acoustic model (7) stay outside: this package never calls
// a network or a model.
package tramo150audio

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
	"sort"
	"strings"
	"time"
)

// ---- Idea 1: voice note as first-class input ----

type VoiceNote struct {
	Channel    string // telegram, whatsapp, archivo, desktop
	Format     string // ogg, mp3, wav, m4a
	AudioSHA   string
	Transcript string
	Intent     string // calculo, plan, nota, pregunta, otro
	ReplyMode  string // texto or voz, following the channel
	At         time.Time
}

var calcRe = regexp.MustCompile(`(?i)\b(calcula|cu[aá]nto es|suma|resta|multiplica|divide)\b|\d+\s*(por|más|mas|menos|entre|x|\+|-)\s*\d+`)
var planRe = regexp.MustCompile(`(?i)\b(plan|fertilizaci[oó]n|programa|agenda|recuerda|tarea)\b`)

func ClassifyVoiceNote(channel, format string, audio []byte, transcript string, at time.Time) (VoiceNote, error) {
	f := strings.ToLower(strings.TrimPrefix(format, "."))
	switch f {
	case "ogg", "mp3", "wav", "m4a", "opus":
	default:
		return VoiceNote{}, fmt.Errorf("formato de audio no aceptado: %q", format)
	}
	if strings.TrimSpace(transcript) == "" {
		return VoiceNote{}, errors.New("transcripción vacía: no se inventa intención")
	}
	sum := sha256.Sum256(audio)
	intent := "nota"
	switch {
	case calcRe.MatchString(transcript):
		intent = "calculo"
	case planRe.MatchString(transcript):
		intent = "plan"
	case strings.Contains(transcript, "?") || strings.Contains(transcript, "¿"):
		intent = "pregunta"
	}
	reply := "texto"
	if channel == "whatsapp" || channel == "telegram" {
		reply = "voz" // answer in kind on voice-first channels
	}
	return VoiceNote{Channel: channel, Format: f, AudioSHA: hex.EncodeToString(sum[:]),
		Transcript: transcript, Intent: intent, ReplyMode: reply, At: at}, nil
}

// ---- Idea 2: whisper.cpp model choice by RAM + hash verification ----

type WhisperModel struct {
	Name    string
	RAMMB   int
	Spanish bool
}

var whisperCatalog = []WhisperModel{
	{"tiny", 512, true}, {"base", 1024, true}, {"small", 2048, true}, {"medium", 5120, true},
}

// PickWhisper returns the largest model that fits in half the RAM,
// leaving room for the OS on humble machines. Spanish by default.
func PickWhisper(ramMB int) (WhisperModel, error) {
	if ramMB <= 0 {
		return WhisperModel{}, errors.New("RAM desconocida")
	}
	best := WhisperModel{}
	for _, m := range whisperCatalog {
		if m.RAMMB*2 <= ramMB && m.RAMMB > best.RAMMB {
			best = m
		}
	}
	if best.Name == "" {
		return WhisperModel{}, fmt.Errorf("RAM insuficiente (%d MB) para whisper local", ramMB)
	}
	return best, nil
}

// VerifySHA256 checks a downloaded engine/model against its pinned hash.
// A mismatch is a hard stop: the binary is never executed.
func VerifySHA256(r io.Reader, wantHex string) error {
	h := sha256.New()
	if _, err := io.Copy(h, r); err != nil {
		return err
	}
	got := hex.EncodeToString(h.Sum(nil))
	if !strings.EqualFold(got, strings.TrimSpace(wantHex)) {
		return fmt.Errorf("SHA-256 no coincide: esperado %s, obtenido %s", wantHex, got)
	}
	return nil
}

// ---- Idea 4: local TTS chunking (engine outside) ----

// ChunkForTTS splits text into speakable chunks at sentence borders so a
// local TTS can start in <3s and be interrupted cleanly.
func ChunkForTTS(text string, maxRunes int) []string {
	if maxRunes <= 0 {
		maxRunes = 180
	}
	var chunks []string
	cur := ""
	flush := func() {
		if s := strings.TrimSpace(cur); s != "" {
			chunks = append(chunks, s)
		}
		cur = ""
	}
	for _, sent := range splitSentences(text) {
		for len([]rune(sent)) > maxRunes { // hard-split overlong sentence
			r := []rune(sent)
			cut := maxRunes
			for cut > 0 && r[cut-1] != ' ' {
				cut--
			}
			if cut == 0 {
				cut = maxRunes
			}
			flush()
			chunks = append(chunks, strings.TrimSpace(string(r[:cut])))
			sent = strings.TrimSpace(string(r[cut:]))
		}
		if len([]rune(cur))+len([]rune(sent))+1 > maxRunes {
			flush()
		}
		if cur != "" {
			cur += " "
		}
		cur += sent
	}
	flush()
	return chunks
}

func splitSentences(text string) []string {
	var out []string
	start := 0
	r := []rune(text)
	for i, c := range r {
		if c == '.' || c == '!' || c == '?' || c == '\n' {
			if s := strings.TrimSpace(string(r[start : i+1])); s != "" {
				out = append(out, s)
			}
			start = i + 1
		}
	}
	if s := strings.TrimSpace(string(r[start:])); s != "" {
		out = append(out, s)
	}
	return out
}

// ---- Idea 5: extractive minutes from timestamped segments ----

type Segment struct {
	Start   time.Duration
	Speaker string
	Text    string
}

type MinuteItem struct {
	At   time.Duration
	Kind string // acuerdo, tarea, cifra
	Text string
}

var (
	agreeRe = regexp.MustCompile(`(?i)\b(acordamos|se acordó|queda aprobado|decidimos)\b`)
	taskRe  = regexp.MustCompile(`(?i)\b(tarea|pendiente|hay que|debe|encargad[oa])\b`)
	numRe   = regexp.MustCompile(`\d+(?:[.,]\d+)?\s*(kg|g|ha|m2|m²|litros?|pesos|\$|%|bultos?|plantas?)?`)
)

// Minutes extracts agreements, tasks and figures verbatim from the
// transcript: nothing is paraphrased, so no task can be invented.
func Minutes(segs []Segment) []MinuteItem {
	var out []MinuteItem
	for _, s := range segs {
		switch {
		case agreeRe.MatchString(s.Text):
			out = append(out, MinuteItem{s.Start, "acuerdo", s.Text})
		case taskRe.MatchString(s.Text):
			out = append(out, MinuteItem{s.Start, "tarea", s.Text})
		case numRe.MatchString(s.Text):
			out = append(out, MinuteItem{s.Start, "cifra", s.Text})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].At < out[j].At })
	return out
}

func MinutesMarkdown(segs []Segment) string {
	var b strings.Builder
	b.WriteString("# Acta (extractiva, enlazada al minuto)\n\n")
	for _, it := range Minutes(segs) {
		fmt.Fprintf(&b, "- [%s] **%s**: %s\n", FormatClock(it.At), it.Kind, it.Text)
	}
	return b.String()
}

func FormatClock(d time.Duration) string {
	s := int(d.Seconds())
	return fmt.Sprintf("%02d:%02d:%02d", s/3600, (s%3600)/60, s%60)
}

// ---- Idea 6: farm-sound features + heuristic label ----

type SoundFeatures struct {
	RMS       float64
	ZeroCross float64 // crossings per sample
	Centroid  float64 // spectral centroid, Hz (naive DFT, short clips)
}

// AnalyzePCM computes features over mono float samples in [-1,1].
func AnalyzePCM(samples []float64, sampleRate int) SoundFeatures {
	if len(samples) == 0 || sampleRate <= 0 {
		return SoundFeatures{}
	}
	var sumSq float64
	cross := 0
	for i, s := range samples {
		sumSq += s * s
		if i > 0 && (samples[i-1] < 0) != (s < 0) {
			cross++
		}
	}
	// Naive DFT centroid on at most 2048 samples: fine for a label hint.
	n := len(samples)
	if n > 2048 {
		n = 2048
	}
	var num, den float64
	for k := 1; k < n/2; k++ {
		var re, im float64
		for i := 0; i < n; i++ {
			a := 2 * math.Pi * float64(k) * float64(i) / float64(n)
			re += samples[i] * math.Cos(a)
			im -= samples[i] * math.Sin(a)
		}
		mag := math.Hypot(re, im)
		freq := float64(k) * float64(sampleRate) / float64(n)
		num += freq * mag
		den += mag
	}
	cent := 0.0
	if den > 0 {
		cent = num / den
	}
	return SoundFeatures{RMS: math.Sqrt(sumSq / float64(len(samples))),
		ZeroCross: float64(cross) / float64(len(samples)), Centroid: cent}
}

// LabelSound is a declared heuristic, not a trained classifier: low
// centroid + steady energy suggests motor/pump; high centroid + high
// zero-crossing suggests rain/broadband noise. Confidence is capped.
func LabelSound(f SoundFeatures) (label string, confidence float64) {
	switch {
	case f.RMS < 0.01:
		return "silencio", 0.9
	case f.Centroid < 500 && f.ZeroCross < 0.05:
		return "motor_o_bomba", 0.6
	case f.Centroid > 3000 && f.ZeroCross > 0.15:
		return "lluvia_o_ruido_ancho", 0.6
	default:
		return "desconocido", 0.3
	}
}

// ---- Idea 8: cleanup before transcription (original preserved by caller) ----

// Normalize scales samples so the peak hits target (<=1), never clipping.
func Normalize(samples []float64, target float64) []float64 {
	if target <= 0 || target > 1 {
		target = 0.95
	}
	peak := 0.0
	for _, s := range samples {
		if a := math.Abs(s); a > peak {
			peak = a
		}
	}
	out := make([]float64, len(samples))
	if peak == 0 {
		copy(out, samples)
		return out
	}
	gain := target / peak
	for i, s := range samples {
		out[i] = s * gain
	}
	return out
}

// TrimSilence removes leading/trailing samples below threshold.
func TrimSilence(samples []float64, threshold float64) []float64 {
	lo, hi := 0, len(samples)
	for lo < hi && math.Abs(samples[lo]) < threshold {
		lo++
	}
	for hi > lo && math.Abs(samples[hi-1]) < threshold {
		hi--
	}
	out := make([]float64, hi-lo)
	copy(out, samples[lo:hi])
	return out
}

// ---- Idea 9: SRT/VTT subtitles + reading resume ----

type Cue struct {
	Start, End time.Duration
	Text       string
}

func srtTime(d time.Duration, comma bool) string {
	ms := d.Milliseconds()
	sep := "."
	if comma {
		sep = ","
	}
	return fmt.Sprintf("%02d:%02d:%02d%s%03d", ms/3600000, (ms%3600000)/60000, (ms%60000)/1000, sep, ms%1000)
}

func SRT(cues []Cue) string {
	var b strings.Builder
	for i, c := range cues {
		fmt.Fprintf(&b, "%d\n%s --> %s\n%s\n\n", i+1, srtTime(c.Start, true), srtTime(c.End, true), c.Text)
	}
	return b.String()
}

func VTT(cues []Cue) string {
	var b strings.Builder
	b.WriteString("WEBVTT\n\n")
	for _, c := range cues {
		fmt.Fprintf(&b, "%s --> %s\n%s\n\n", srtTime(c.Start, false), srtTime(c.End, false), c.Text)
	}
	return b.String()
}

// ReadingBookmark resumes a book at the exact paragraph.
type ReadingBookmark struct {
	Book      string `json:"book"`
	Chapter   int    `json:"chapter"`
	Paragraph int    `json:"paragraph"`
	Offset    int    `json:"offset_runes"`
}

// ---- Idea 10: redact dictated sensitive data ----

var (
	phoneRe = regexp.MustCompile(`\b(?:\+?57[\s-]?)?3\d{2}[\s-]?\d{3}[\s-]?\d{4}\b`)
	docRe   = regexp.MustCompile(`(?i)\b(c[eé]dula|documento|cc)\s*(?:n[°o.]?\s*)?\d{6,12}\b`)
	cardRe  = regexp.MustCompile(`\b(?:\d[ -]?){13,19}\b`)
)

// RedactDictated masks phones, ID numbers and card-like sequences in a
// transcript before it is stored or sent anywhere. Returns count.
func RedactDictated(text string) (string, int) {
	n := 0
	rep := func(re *regexp.Regexp, s, mask string) string {
		return re.ReplaceAllStringFunc(s, func(string) string { n++; return mask })
	}
	text = rep(docRe, text, "[documento redactado]")
	text = rep(phoneRe, text, "[teléfono redactado]")
	text = rep(cardRe, text, "[número redactado]")
	return text, n
}

// ConsequentialAllowed encodes idea 10's rule: voice identity is never
// the sole factor; a consequential action always needs the normal
// explicit confirmation, whoever spoke.
func ConsequentialAllowed(voiceMatch, explicitConfirm bool) bool {
	return explicitConfirm
}

package localtools

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// PrivacyFinding is one redacted privacy hit. Redacted never
// contains the full secret: at most a short prefix plus "***" and
// the original length, enough to locate the problem without
// copying the sensitive value into logs or reports.
type PrivacyFinding struct {
	Kind     string // "api_key", "long_token", "home_path", "email", "forbidden_term"
	Line     int    // 1-based
	Redacted string
}

var (
	// sk- style API keys (OpenAI/OpenRouter/Anthropic-like shapes).
	privacyAPIKeyRe = regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{8,}`)
	// Long opaque tokens: 32+ chars mixing letters and digits.
	privacyLongTokenRe = regexp.MustCompile(`\b[A-Za-z0-9][A-Za-z0-9_-]{31,}\b`)
	privacyHomePathRe  = regexp.MustCompile(`/home/[^/\s"'<>]+(?:/[^\s"'<>]*)?`)
	privacyEmailRe     = regexp.MustCompile(`\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}\b`)
)

// PrivacyScanText scans text for things that should not leak into
// shared documents, repos or reports:
//
//   - api_key: "sk-..." style keys.
//   - long_token: opaque tokens of 32+ characters that mix letters
//     and digits (plain long words and pure numbers are ignored).
//   - home_path: absolute /home/<user>/... paths.
//   - email: email addresses.
//   - forbidden_term: any of the caller-supplied forbidden strings,
//     matched case-insensitively.
//
// Findings are sorted by line, then kind. The Redacted field never
// reproduces the full matched value, and a forbidden term is never
// echoed at all. A long token that is already reported as an API
// key is not reported twice.
func PrivacyScanText(text string, forbidden []string) []PrivacyFinding {
	type span struct{ start, end int }
	var findings []PrivacyFinding
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lineNo := i + 1
		var keySpans []span
		for _, loc := range privacyAPIKeyRe.FindAllStringIndex(line, -1) {
			keySpans = append(keySpans, span{loc[0], loc[1]})
			findings = append(findings, PrivacyFinding{
				Kind: "api_key", Line: lineNo,
				Redacted: redactSecret(line[loc[0]:loc[1]]),
			})
		}
		for _, loc := range privacyLongTokenRe.FindAllStringIndex(line, -1) {
			token := line[loc[0]:loc[1]]
			if !mixesLetterAndDigit(token) {
				continue
			}
			overlapsKey := false
			for _, ks := range keySpans {
				if loc[0] < ks.end && ks.start < loc[1] {
					overlapsKey = true
					break
				}
			}
			if overlapsKey {
				continue
			}
			findings = append(findings, PrivacyFinding{
				Kind: "long_token", Line: lineNo,
				Redacted: redactSecret(token),
			})
		}
		for _, m := range privacyHomePathRe.FindAllString(line, -1) {
			findings = append(findings, PrivacyFinding{
				Kind: "home_path", Line: lineNo,
				Redacted: redactHomePath(m),
			})
		}
		for _, m := range privacyEmailRe.FindAllString(line, -1) {
			findings = append(findings, PrivacyFinding{
				Kind: "email", Line: lineNo,
				Redacted: redactEmail(m),
			})
		}
		lowerLine := strings.ToLower(line)
		for _, term := range forbidden {
			term = strings.TrimSpace(term)
			if term == "" {
				continue
			}
			if strings.Contains(lowerLine, strings.ToLower(term)) {
				findings = append(findings, PrivacyFinding{
					Kind: "forbidden_term", Line: lineNo,
					Redacted: "***",
				})
			}
		}
	}
	sort.SliceStable(findings, func(i, j int) bool {
		if findings[i].Line != findings[j].Line {
			return findings[i].Line < findings[j].Line
		}
		return findings[i].Kind < findings[j].Kind
	})
	return findings
}

func mixesLetterAndDigit(s string) bool {
	var letter, digit bool
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z':
			letter = true
		case r >= '0' && r <= '9':
			digit = true
		}
	}
	return letter && digit
}

// redactSecret keeps a 3-character prefix so the owner can tell
// which credential it is, plus the length. Nothing more.
func redactSecret(s string) string {
	prefix := s
	if len(prefix) > 3 {
		prefix = prefix[:3]
	}
	return fmt.Sprintf("%s*** (%d chars)", prefix, len(s))
}

func redactHomePath(s string) string {
	// /home/<user>/rest -> /home/***/rest (depth kept, user hidden).
	parts := strings.SplitN(s, "/", 4) // ["", "home", user, rest?]
	if len(parts) == 4 && parts[3] != "" {
		return "/home/***/" + parts[3]
	}
	return "/home/***"
}

func redactEmail(s string) string {
	at := strings.LastIndex(s, "@")
	if at <= 0 {
		return "***"
	}
	local, domain := s[:at], s[at+1:]
	prefix := local
	if len(prefix) > 1 {
		prefix = prefix[:1]
	}
	tld := domain
	if dot := strings.LastIndex(domain, "."); dot >= 0 {
		tld = domain[dot+1:]
	}
	return fmt.Sprintf("%s***@***.%s", prefix, tld)
}

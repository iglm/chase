package daily

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/url"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

// DefaultFeeds are the headline feeds used when neither Client.Feeds
// nor CHASE_RSS_FEEDS is set. They are plain public RSS endpoints;
// override them freely, nothing here is tied to these outlets.
var DefaultFeeds = []string{
	"https://feeds.bbci.co.uk/mundo/rss.xml",
	"https://rss.dw.com/rdf/rss-es-all",
	"https://www.france24.com/es/rss",
}

// Headline is one deduplicated RSS/Atom item.
type Headline struct {
	Title       string    `json:"title"`
	Source      string    `json:"source"` // feed/channel title, or host
	Link        string    `json:"link"`
	PublishedAt time.Time `json:"published_at,omitempty"` // zero if the feed omits it
}

// FeedError records one feed that failed while others may have worked.
type FeedError struct {
	Feed string
	Err  error
}

func (e FeedError) Error() string { return e.Feed + ": " + e.Err.Error() }
func (e FeedError) Unwrap() error { return e.Err }

// HeadlinesResult carries the headlines plus any per-feed failures,
// so a dead feed never hides the ones that worked.
type HeadlinesResult struct {
	Headlines []Headline
	Errors    []FeedError
}

// FeedsFromEnv parses CHASE_RSS_FEEDS (comma, semicolon or newline
// separated). It returns nil when the variable is unset or empty.
func FeedsFromEnv() []string {
	return splitFeeds(os.Getenv("CHASE_RSS_FEEDS"))
}

func splitFeeds(s string) []string {
	fields := strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == ';' || r == '\n' || r == '\r' || r == '\t'
	})
	var out []string
	for _, f := range fields {
		if f = strings.TrimSpace(f); f != "" {
			out = append(out, f)
		}
	}
	return out
}

func (c *Client) feeds() []string {
	if len(c.Feeds) > 0 {
		return c.Feeds
	}
	if env := FeedsFromEnv(); len(env) > 0 {
		return env
	}
	return DefaultFeeds
}

// FetchHeadlines reads every configured feed concurrently, merges,
// deduplicates (same normalized link, or same normalized title when
// there is no link) and sorts newest first. limit <= 0 means 10; the
// hard cap is 50. A non-nil error means no feed produced headlines;
// partial failures are reported in HeadlinesResult.Errors instead.
// Successful merges are cached in memory for CacheTTL (default
// 45 min), keyed by the feed list.
func (c *Client) FetchHeadlines(ctx context.Context, limit int) (HeadlinesResult, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}
	feeds := c.feeds()
	key := strings.Join(feeds, "\n")

	c.mu.Lock()
	if c.headlineCache == nil {
		c.headlineCache = map[string]cacheEntry[[]Headline]{}
	}
	if entry, ok := c.headlineCache[key]; ok && c.fresh(entry.FetchedAt) {
		c.mu.Unlock()
		return HeadlinesResult{Headlines: firstN(entry.Value, limit)}, nil
	}
	c.mu.Unlock()

	type outcome struct {
		items []Headline
		ferr  *FeedError
	}
	outcomes := make([]outcome, len(feeds))
	var wg sync.WaitGroup
	for i, feed := range feeds {
		wg.Add(1)
		go func(i int, feed string) {
			defer wg.Done()
			items, err := c.fetchFeed(ctx, feed)
			if err != nil {
				outcomes[i].ferr = &FeedError{Feed: feed, Err: err}
				return
			}
			outcomes[i].items = items
		}(i, feed)
	}
	wg.Wait()

	var all []Headline
	var errs []FeedError
	for _, o := range outcomes {
		all = append(all, o.items...)
		if o.ferr != nil {
			errs = append(errs, *o.ferr)
		}
	}
	all = dedupeHeadlines(all)
	sort.SliceStable(all, func(i, j int) bool {
		a, b := all[i].PublishedAt, all[j].PublishedAt
		if a.IsZero() != b.IsZero() {
			return b.IsZero() // dated items before undated ones
		}
		return a.After(b)
	})
	if len(all) == 0 {
		if len(errs) > 0 {
			return HeadlinesResult{Errors: errs}, fmt.Errorf("daily: ningún feed de titulares respondió (%d fallaron)", len(errs))
		}
		return HeadlinesResult{}, fmt.Errorf("daily: los feeds no trajeron titulares")
	}

	c.mu.Lock()
	c.headlineCache[key] = cacheEntry[[]Headline]{FetchedAt: c.now(), Value: all}
	c.mu.Unlock()
	return HeadlinesResult{Headlines: firstN(all, limit), Errors: errs}, nil
}

// Headlines is the convenience form of FetchHeadlines for callers
// that only care about the items; partial feed failures are dropped.
func (c *Client) Headlines(ctx context.Context, limit int) ([]Headline, error) {
	res, err := c.FetchHeadlines(ctx, limit)
	return res.Headlines, err
}

func firstN(h []Headline, n int) []Headline {
	if len(h) <= n {
		return append([]Headline(nil), h...)
	}
	return append([]Headline(nil), h[:n]...)
}

func (c *Client) fetchFeed(ctx context.Context, feed string) ([]Headline, error) {
	body, err := c.get(ctx, feed, "application/rss+xml, application/atom+xml, application/xml, text/xml")
	if err != nil {
		return nil, err
	}
	items, err := parseFeed(body)
	if err != nil {
		return nil, fmt.Errorf("daily: feed ilegible: %w", err)
	}
	for i := range items {
		if items[i].Source == "" {
			items[i].Source = hostOf(feed)
		}
	}
	return items, nil
}

// parseFeed handles RSS 2.0, RSS 1.0/RDF and Atom with one streaming
// pass over local element names, so namespace prefixes (dc:date,
// atom:link, ...) need no special casing.
func parseFeed(body []byte) ([]Headline, error) {
	dec := xml.NewDecoder(bytes.NewReader(body))
	dec.Strict = false
	dec.CharsetReader = charsetReader

	var (
		feedTitle string
		items     []Headline
		stack     []string
		cur       *Headline
		capture   string // local name whose text we are collecting
		text      strings.Builder
		linkHref  string
	)
	flush := func() {
		if capture == "" {
			return
		}
		value := strings.Join(strings.Fields(html.UnescapeString(text.String())), " ")
		text.Reset()
		switch capture {
		case "title":
			if cur != nil {
				cur.Title = value
			} else if feedTitle == "" {
				feedTitle = value
			}
		case "link":
			if cur != nil && cur.Link == "" && value != "" {
				cur.Link = value
			}
		case "pubDate", "published", "updated", "date":
			if cur != nil && cur.PublishedAt.IsZero() {
				cur.PublishedAt = parseFeedTime(value)
			}
		}
		capture = ""
	}
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			name := t.Name.Local
			flush()
			switch name {
			case "item", "entry":
				cur = &Headline{}
				linkHref = ""
			case "title", "pubDate", "published", "updated", "date":
				capture = name
			case "link":
				capture = name
				// Atom carries the URL in href; prefer rel="alternate"
				// or a missing rel over rel="self".
				href, rel := "", ""
				for _, a := range t.Attr {
					switch a.Name.Local {
					case "href":
						href = a.Value
					case "rel":
						rel = a.Value
					}
				}
				if href != "" && (rel == "" || rel == "alternate") && linkHref == "" {
					linkHref = href
				}
			}
			stack = append(stack, name)
		case xml.CharData:
			if capture != "" {
				text.Write([]byte(t))
			}
		case xml.EndElement:
			name := t.Name.Local
			if capture == name {
				flush()
			}
			if (name == "item" || name == "entry") && cur != nil {
				if cur.Link == "" {
					cur.Link = linkHref
				}
				if cur.Title != "" {
					cur.Source = feedTitle
					items = append(items, *cur)
				}
				cur = nil
				linkHref = ""
			}
			if n := len(stack); n > 0 {
				stack = stack[:n-1]
			}
		}
	}
	return items, nil
}

func parseFeedTime(s string) time.Time {
	layouts := []string{
		time.RFC1123Z, time.RFC1123, time.RFC822Z, time.RFC822,
		time.RFC3339, "2006-01-02T15:04:05Z07:00", "2006-01-02 15:04:05 -0700",
		"Mon, 2 Jan 2006 15:04:05 -0700", "Mon, 2 Jan 2006 15:04:05 MST",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}
	return time.Time{}
}

func dedupeHeadlines(in []Headline) []Headline {
	seen := map[string]bool{}
	var out []Headline
	for _, h := range in {
		key := normalizeLink(h.Link)
		if key == "" {
			key = "title:" + strings.ToLower(strings.Join(strings.Fields(h.Title), " "))
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, h)
	}
	return out
}

// normalizeLink strips tracking parameters and fragments so the same
// story syndicated with different utm_* tags deduplicates.
func normalizeLink(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return strings.ToLower(raw)
	}
	u.Scheme = strings.ToLower(u.Scheme)
	u.Host = strings.ToLower(u.Host)
	u.Fragment = ""
	q := u.Query()
	for k := range q {
		lk := strings.ToLower(k)
		if strings.HasPrefix(lk, "utm_") || lk == "fbclid" || lk == "gclid" {
			q.Del(k)
		}
	}
	u.RawQuery = q.Encode()
	u.Path = strings.TrimSuffix(u.Path, "/")
	return u.String()
}

// FormatHeadlines renders headlines as a numbered Spanish list with
// source, hour (America/Bogota) and link. Zero model tokens.
func FormatHeadlines(hs []Headline) string {
	if len(hs) == 0 {
		return "Titulares: sin titulares por ahora."
	}
	var b strings.Builder
	b.WriteString("Titulares:")
	for i, h := range hs {
		fmt.Fprintf(&b, "\n%d. %s", i+1, h.Title)
		var meta []string
		if h.Source != "" {
			meta = append(meta, h.Source)
		}
		if !h.PublishedAt.IsZero() {
			meta = append(meta, h.PublishedAt.In(bogota()).Format("2006-01-02 15:04")+" America/Bogota")
		} else {
			meta = append(meta, "sin hora en el feed")
		}
		fmt.Fprintf(&b, " (%s)", strings.Join(meta, ", "))
		if h.Link != "" {
			b.WriteString("\n   " + h.Link)
		}
	}
	return b.String()
}

// charsetReader lets encoding/xml read the Latin-1 / Windows-1252
// feeds still common in Spanish-language media. UTF-8 passes through.
func charsetReader(charset string, input io.Reader) (io.Reader, error) {
	switch strings.ToLower(charset) {
	case "utf-8", "utf8", "":
		return input, nil
	case "iso-8859-1", "latin1", "windows-1252", "cp1252":
		data, err := io.ReadAll(io.LimitReader(input, maxResponseBytes))
		if err != nil {
			return nil, err
		}
		runes := make([]rune, len(data))
		for i, b := range data {
			runes[i] = windows1252Rune(b)
		}
		return strings.NewReader(string(runes)), nil
	default:
		return nil, fmt.Errorf("daily: charset no soportado: %s", charset)
	}
}

func windows1252Rune(b byte) rune {
	// 0x80-0x9F differ from Latin-1; the rest maps 1:1.
	special := map[byte]rune{
		0x80: '€', 0x82: '‚', 0x83: 'ƒ', 0x84: '„', 0x85: '…',
		0x86: '†', 0x87: '‡', 0x88: 'ˆ', 0x89: '‰', 0x8A: 'Š',
		0x8B: '‹', 0x8C: 'Œ', 0x8E: 'Ž', 0x91: '‘', 0x92: '’',
		0x93: '“', 0x94: '”', 0x95: '•', 0x96: '–', 0x97: '—',
		0x98: '˜', 0x99: '™', 0x9A: 'š', 0x9B: '›', 0x9C: 'œ',
		0x9E: 'ž', 0x9F: 'Ÿ',
	}
	if r, ok := special[b]; ok {
		return r
	}
	return rune(b)
}

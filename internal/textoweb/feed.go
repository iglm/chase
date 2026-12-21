package textoweb

// Capacidad 15: RSS 2.0 / Atom / RDF (feedparser, subconjunto stdlib encoding/xml).

import (
	"encoding/xml"
	"html"
	"strings"
	"time"
)

// FeedItem es una entrada del feed.
type FeedItem struct {
	Title        string
	Link         string
	Summary      string
	Content      string
	GUID         string
	Author       string
	Categories   []string
	Published    time.Time // cero si no se pudo parsear
	PublishedRaw string
}

// Feed es el feed parseado.
type Feed struct {
	Format      string // "rss" | "atom" | "rdf"
	Title       string
	Link        string
	Description string
	Items       []FeedItem
}

type xmlFeed struct {
	XMLName xml.Name
	// RSS
	Channel *struct {
		Title       string `xml:"title"`
		Link        string `xml:"link"`
		Description string `xml:"description"`
		Items       []struct {
			Title       string   `xml:"title"`
			Link        string   `xml:"link"`
			Description string   `xml:"description"`
			Encoded     string   `xml:"encoded"`
			GUID        string   `xml:"guid"`
			Author      string   `xml:"author"`
			Creator     string   `xml:"creator"`
			PubDate     string   `xml:"pubDate"`
			Date        string   `xml:"date"`
			Categories  []string `xml:"category"`
		} `xml:"item"`
	} `xml:"channel"`
	// RDF: items hermanos del canal
	RDFItems []struct {
		Title       string `xml:"title"`
		Link        string `xml:"link"`
		Description string `xml:"description"`
		Date        string `xml:"date"`
		Creator     string `xml:"creator"`
	} `xml:"item"`
	// Atom
	Title    string `xml:"title"`
	Subtitle string `xml:"subtitle"`
	Links    []struct {
		Href string `xml:"href,attr"`
		Rel  string `xml:"rel,attr"`
	} `xml:"link"`
	Entries []struct {
		Title     string `xml:"title"`
		Summary   string `xml:"summary"`
		Content   string `xml:"content"`
		ID        string `xml:"id"`
		Updated   string `xml:"updated"`
		Published string `xml:"published"`
		Author    struct {
			Name string `xml:"name"`
		} `xml:"author"`
		Links []struct {
			Href string `xml:"href,attr"`
			Rel  string `xml:"rel,attr"`
		} `xml:"link"`
		Categories []struct {
			Term string `xml:"term,attr"`
		} `xml:"category"`
	} `xml:"entry"`
}

var feedDateLayouts = []string{
	time.RFC1123Z, time.RFC1123, time.RFC822Z, time.RFC822, time.RFC3339,
	"2006-01-02T15:04:05Z07:00", "2006-01-02 15:04:05Z07:00", "2006-01-02T15:04:05",
	"Mon, 02 Jan 2006 15:04:05 MST", "02 Jan 2006 15:04:05 MST", "2006-01-02",
}

// ParseFeedDate prueba los formatos habituales de feeds.
func ParseFeedDate(s string) time.Time {
	s = strings.TrimSpace(s)
	for _, layout := range feedDateLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}
	return time.Time{}
}

func cleanFeedText(s string) string {
	return CollapseWhitespace(html.UnescapeString(strings.TrimSpace(s)))
}

// ParseFeed parsea RSS, Atom o RDF.
func ParseFeed(data []byte) (Feed, error) {
	var xf xmlFeed
	if err := xml.Unmarshal(data, &xf); err != nil {
		return Feed{}, err
	}
	var f Feed
	switch {
	case xf.Channel != nil && len(xf.RDFItems) == 0:
		f.Format = "rss"
		f.Title = cleanFeedText(xf.Channel.Title)
		f.Link = strings.TrimSpace(xf.Channel.Link)
		f.Description = cleanFeedText(xf.Channel.Description)
		for _, it := range xf.Channel.Items {
			raw := firstNonEmpty(it.PubDate, it.Date)
			f.Items = append(f.Items, FeedItem{
				Title: cleanFeedText(it.Title), Link: strings.TrimSpace(it.Link),
				Summary: cleanFeedText(it.Description), Content: strings.TrimSpace(it.Encoded),
				GUID: strings.TrimSpace(it.GUID), Author: cleanFeedText(firstNonEmpty(it.Author, it.Creator)),
				Categories: it.Categories, Published: ParseFeedDate(raw), PublishedRaw: raw,
			})
		}
	case len(xf.Entries) > 0 || xf.XMLName.Local == "feed":
		f.Format = "atom"
		f.Title = cleanFeedText(xf.Title)
		f.Description = cleanFeedText(xf.Subtitle)
		f.Link = atomLink(xf.Links)
		for _, e := range xf.Entries {
			raw := firstNonEmpty(e.Published, e.Updated)
			var cats []string
			for _, c := range e.Categories {
				cats = append(cats, c.Term)
			}
			f.Items = append(f.Items, FeedItem{
				Title: cleanFeedText(e.Title), Link: atomLink(e.Links),
				Summary: cleanFeedText(e.Summary), Content: strings.TrimSpace(e.Content),
				GUID: strings.TrimSpace(e.ID), Author: cleanFeedText(e.Author.Name),
				Categories: cats, Published: ParseFeedDate(raw), PublishedRaw: raw,
			})
		}
	default:
		f.Format = "rdf"
		if xf.Channel != nil {
			f.Title = cleanFeedText(xf.Channel.Title)
			f.Link = strings.TrimSpace(xf.Channel.Link)
		}
		for _, it := range xf.RDFItems {
			f.Items = append(f.Items, FeedItem{
				Title: cleanFeedText(it.Title), Link: strings.TrimSpace(it.Link),
				Summary: cleanFeedText(it.Description), Author: cleanFeedText(it.Creator),
				Published: ParseFeedDate(it.Date), PublishedRaw: it.Date,
			})
		}
	}
	return f, nil
}

func atomLink(links []struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr"`
}) string {
	for _, l := range links {
		if l.Rel == "" || l.Rel == "alternate" {
			return l.Href
		}
	}
	if len(links) > 0 {
		return links[0].Href
	}
	return ""
}

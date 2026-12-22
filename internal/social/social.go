// Package social is Chase's safe route into X and Facebook: OFFICIAL
// APIs only, with the owner's own credentials, read-only by default.
//
// What this deliberately never does (unlike cookie-channel tools such
// as Agent Reach's logged-in mode):
//   - No session cookies, no scraping behind a login, no burner
//     accounts, no evading rate limits or platform policy.
//   - No write actions: reading/searching only. Publishing stays a
//     human decision outside Chase.
//
// Reality of each platform (checked 2026-12-15):
//   - X: official API v2, pay-per-use credits (no free tier for new
//     developers; ~US$0.005 per post read). Bearer token from the X
//     Developer Console enables recent search of public posts.
//   - Facebook: Meta Graph API reads only Pages/assets the token
//     owner administers (pages_read_engagement etc., App Review for
//     other people's Pages). There is NO public keyword search and
//     no arbitrary public Page/profile reading in the official API;
//     Page Public Content Access is restricted and review-gated.
//     So Chase reads the owner's own Page posts, honestly scoped.
package social

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/iglm/chase/internal/httpx"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Post is one social post reduced to citable text.
type Post struct {
	ID     string
	Author string
	Text   string
	URL    string
	When   string
}

// Client holds official-API credentials from the environment only.
type Client struct {
	XBearer        string // CHASE_X_BEARER_TOKEN (X Developer Console)
	FBPageToken    string // CHASE_FB_PAGE_TOKEN (Page access token)
	FBPageID       string // CHASE_FB_PAGE_ID
	FBGraphVersion string // CHASE_FB_GRAPH_VERSION, e.g. v26.0
	MaxResults     int
	Timeout        time.Duration
	HTTP           *http.Client
	// Base URLs are fields so tests never touch the network.
	XBase  string
	FBBase string
	FxBase string // FxEmbed public metadata for shared X links
}

// FromEnv builds the client; empty credentials = channel off, honestly.
func FromEnv() *Client {
	v := os.Getenv("CHASE_FB_GRAPH_VERSION")
	if v == "" {
		v = "v26.0"
	}
	return &Client{
		XBearer:        os.Getenv("CHASE_X_BEARER_TOKEN"),
		FBPageToken:    os.Getenv("CHASE_FB_PAGE_TOKEN"),
		FBPageID:       os.Getenv("CHASE_FB_PAGE_ID"),
		FBGraphVersion: v,
		MaxResults:     5,
		Timeout:        12 * time.Second,
		XBase:          "https://api.x.com/2",
		FBBase:         "https://graph.facebook.com",
		FxBase:         "https://api.fxtwitter.com",
	}
}

func (c *Client) XEnabled() bool  { return c.XBearer != "" }
func (c *Client) FBEnabled() bool { return c.FBPageToken != "" && c.FBPageID != "" }

// Status is the honest one-liner for /status. No secrets.
func (c *Client) Status(lang string) string {
	x, fb := "off", "off"
	if c.XEnabled() {
		x = "API oficial"
		if lang == "en" {
			x = "official API"
		}
	}
	if c.FBEnabled() {
		fb = "Graph API (tu página)"
		if lang == "en" {
			fb = "Graph API (your Page)"
		}
	}
	links := "enlaces compartidos sin cuenta"
	if !c.LinksEnabled() {
		links = "enlaces sociales apagados"
	}
	if lang == "en" {
		links = "shared links, no account"
		if !c.LinksEnabled() {
			links = "social links off"
		}
		return fmt.Sprintf("X: %s · Facebook: %s · %s (read-only, no cookies)", x, fb, links)
	}
	return fmt.Sprintf("X: %s · Facebook: %s · %s (solo lectura, sin cookies)", x, fb, links)
}

func (c *Client) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return httpx.Client(c.Timeout)
}

func (c *Client) getJSON(ctx context.Context, rawurl, auth string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawurl, nil)
	if err != nil {
		return err
	}
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	req.Header.Set("User-Agent", "Chase/0.5 (+https://github.com/iglm/chase)")
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(out)
}

// SearchX searches recent public posts through the official X API.
// Each returned post is a paid read on the owner's credits, so the
// result count is capped small on purpose.
func (c *Client) SearchX(ctx context.Context, query string) ([]Post, error) {
	return c.SearchXDesde(ctx, query, time.Time{})
}

// SearchXDesde is SearchX with a real time window: a non-zero desde
// travels as the API's start_time (UTC, RFC3339), so the 12-hour
// window of the autonomous learning cycle is enforced by X itself,
// not wished for after the fact. The API minimum is 10 results per
// query, so each query reads (and bills) up to 10 posts even though
// MaxResults trims what Chase keeps.
func (c *Client) SearchXDesde(ctx context.Context, query string, desde time.Time) ([]Post, error) {
	if !c.XEnabled() {
		return nil, fmt.Errorf("X no conectado: crea tu app en console.x.com, compra créditos (pago por uso, sin nivel gratis) y pon CHASE_X_BEARER_TOKEN en el entorno / X not connected")
	}
	ctx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()
	max := c.MaxResults
	if max < 10 {
		max = 10 // X API minimum for search is 10; we trim after.
	}
	u := c.XBase + "/tweets/search/recent?query=" + url.QueryEscape(query) +
		"&max_results=" + strconv.Itoa(max) +
		"&tweet.fields=created_at,author_id&expansions=author_id&user.fields=username"
	if !desde.IsZero() {
		u += "&start_time=" + url.QueryEscape(desde.UTC().Format(time.RFC3339))
	}
	var body struct {
		Data []struct {
			ID        string `json:"id"`
			Text      string `json:"text"`
			AuthorID  string `json:"author_id"`
			CreatedAt string `json:"created_at"`
		} `json:"data"`
		Includes struct {
			Users []struct {
				ID       string `json:"id"`
				Username string `json:"username"`
			} `json:"users"`
		} `json:"includes"`
	}
	if err := c.getJSON(ctx, u, "Bearer "+c.XBearer, &body); err != nil {
		return nil, err
	}
	names := map[string]string{}
	for _, u := range body.Includes.Users {
		names[u.ID] = u.Username
	}
	var out []Post
	for _, p := range body.Data {
		author := names[p.AuthorID]
		link := "https://x.com/i/status/" + p.ID
		if author != "" {
			link = "https://x.com/" + author + "/status/" + p.ID
		}
		out = append(out, Post{ID: p.ID, Author: author, Text: p.Text, URL: link, When: p.CreatedAt})
		if len(out) >= c.MaxResults {
			break
		}
	}
	return out, nil
}

// PagePosts reads recent posts of the owner's OWN Facebook Page via
// the official Graph API. Arbitrary Pages/profiles and public keyword
// search are not available in the official API; Chase says so instead
// of scraping.
func (c *Client) PagePosts(ctx context.Context) ([]Post, error) {
	if !c.FBEnabled() {
		return nil, fmt.Errorf("Facebook no conectado: Meta Graph API solo lee tu propia página con token de página (pages_read_engagement, App Review para terceros); no hay búsqueda pública oficial. Pon CHASE_FB_PAGE_ID y CHASE_FB_PAGE_TOKEN / Facebook not connected")
	}
	ctx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()
	u := c.FBBase + "/" + c.FBGraphVersion + "/" + url.PathEscape(c.FBPageID) +
		"/published_posts?fields=id,message,created_time,permalink_url&limit=" +
		strconv.Itoa(c.MaxResults) + "&access_token=" + url.QueryEscape(c.FBPageToken)
	var body struct {
		Data []struct {
			ID           string `json:"id"`
			Message      string `json:"message"`
			CreatedTime  string `json:"created_time"`
			PermalinkURL string `json:"permalink_url"`
		} `json:"data"`
	}
	if err := c.getJSON(ctx, u, "", &body); err != nil {
		return nil, err
	}
	var out []Post
	for _, p := range body.Data {
		out = append(out, Post{ID: p.ID, Text: p.Message, URL: p.PermalinkURL, When: p.CreatedTime})
	}
	return out, nil
}

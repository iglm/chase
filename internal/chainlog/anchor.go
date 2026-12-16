package chainlog

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// DefaultCalendars are the free public OpenTimestamps calendar servers.
// They aggregate thousands of digests into one Merkle tree and commit the
// root to a Bitcoin OP_RETURN transaction, so anchoring costs the user
// nothing and needs no account, no wallet and no gas. A calendar cannot
// forge a timestamp: the worst it can do is go offline, which is why the
// client submits to several and keeps every partial proof.
var DefaultCalendars = []string{
	"https://a.pool.opentimestamps.org",
	"https://b.pool.opentimestamps.org",
	"https://a.pool.eternitywall.com",
	"https://b.pool.eternitywall.com",
}

// AnchorClient submits digests to OpenTimestamps calendars. It is opt-in:
// Chase works fully offline and only anchors when the owner asks, because
// even a bare hash reveals that something existed at a time.
type AnchorClient struct {
	Calendars []string
	HTTP      *http.Client
}

// SaltedDigest hides the anchored value from the calendars: they see
// SHA-256(nonce || digest) and learn nothing about the chain behind it.
// The nonce stays with the owner, next to the proof.
func SaltedDigest(digest, nonce []byte) []byte {
	h := sha256.New()
	h.Write(nonce)
	h.Write(digest)
	return h.Sum(nil)
}

// Submit sends one 32-byte digest to every calendar and returns the raw
// partial proofs keyed by calendar URL. A proof becomes a complete
// Bitcoin timestamp after the calendar's transaction confirms (typically
// hours); the owner upgrades and verifies it with the standard
// OpenTimestamps tools against Bitcoin block headers, trusting nobody.
func (c *AnchorClient) Submit(ctx context.Context, digest []byte) (map[string][]byte, error) {
	if len(digest) != sha256.Size {
		return nil, errors.New("chainlog: anchor digest must be 32 bytes")
	}
	calendars := c.Calendars
	if len(calendars) == 0 {
		calendars = DefaultCalendars
	}
	client := c.HTTP
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	proofs := make(map[string][]byte)
	var lastErr error
	for _, cal := range calendars {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost,
			cal+"/digest", bytes.NewReader(digest))
		if err != nil {
			lastErr = err
			continue
		}
		req.Header.Set("Content-Type", "application/octet-stream")
		req.Header.Set("Accept", "application/vnd.opentimestamps.v1")
		req.Header.Set("User-Agent", "chase-chainlog")
		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}
		if resp.StatusCode != http.StatusOK {
			lastErr = fmt.Errorf("chainlog: calendar %s answered %d", cal, resp.StatusCode)
			continue
		}
		proofs[cal] = body
	}
	if len(proofs) == 0 {
		return nil, fmt.Errorf("chainlog: no calendar accepted the digest: %w", lastErr)
	}
	return proofs, nil
}

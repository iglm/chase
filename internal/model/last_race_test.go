package model

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// Regression for the v0.21 CI race failure: one Client shared by
// swarm/filita turns wrote Last* unsynchronized while other turns
// read them for the ledger. Concurrent calls plus snapshot reads
// must be race-free (run with -race).
func TestClientLastConcurrent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"choices":[{"message":{"content":"ok","reasoning_content":"pienso"},"finish_reason":"stop"}],"usage":{"prompt_tokens":3,"completion_tokens":2,"cost":0.001}}`)
	}))
	defer srv.Close()
	c := &Client{BaseURL: srv.URL, APIKey: "k", Cheap: "m", Strong: "m"}
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			if _, _, _, err := c.AskMessages("s", "u", false, 10); err != nil {
				t.Error(err)
			}
		}()
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				_ = c.LastSnapshot()
			}
		}()
	}
	wg.Wait()
	if snap := c.LastSnapshot(); snap.Used == "" || snap.Attempts != 1 {
		t.Fatalf("snapshot tras concurrencia: %+v", snap)
	}
}

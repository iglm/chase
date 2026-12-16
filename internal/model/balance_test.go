package model

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func balanceClient(srv *httptest.Server, provider, cheap string) *Client {
	return &Client{Provider: provider, BaseURL: srv.URL + "/v1", APIKey: "test-key",
		Cheap: cheap, HTTP: srv.Client()}
}

func TestBalanceOpenRouterKeySpend(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Path != "/v1/auth/key" {
			t.Errorf("path %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("auth header missing")
		}
		fmt.Fprint(w, `{"data":{"usage":1.25,"limit":10,"limit_remaining":8.75,"is_free_tier":false}}`)
	}))
	defer srv.Close()
	c := balanceClient(srv, "openrouter", "openrouter/auto")
	bal := c.Balance()
	if !bal.Supported || bal.RemainingUSD == nil || *bal.RemainingUSD != 8.75 ||
		bal.UsedUSD == nil || *bal.UsedUSD != 1.25 || bal.LimitUSD == nil || *bal.LimitUSD != 10 {
		t.Fatalf("openrouter balance: %+v", bal)
	}
	// Cached 60s: second status does not hit the provider again.
	_ = c.Balance()
	if hits.Load() != 1 {
		t.Fatalf("cache: hits=%d", hits.Load())
	}
}

func TestBalanceLegacyWithRate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/balance" {
			t.Errorf("path %s", r.URL.Path)
		}
		fmt.Fprint(w, `{"balance_usd":9.1637,"model_rates":{"glm-5.3-flash":{"price_usd_per_mtok":0.025}}}`)
	}))
	defer srv.Close()
	c := balanceClient(srv, "7api", "glm-5.3-flash")
	bal := c.Balance()
	if bal.RemainingUSD == nil || *bal.RemainingUSD != 9.1637 ||
		bal.RateUSDPerMTok == nil || *bal.RateUSDPerMTok != 0.025 {
		t.Fatalf("legacy balance: %+v", bal)
	}
}

func TestBalanceDeepSeekAndHonestUnsupported(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"is_available":true,"balance_infos":[{"currency":"USD","total_balance":"12.50","granted_balance":"2.50","topped_up_balance":"10.00"}]}`)
	}))
	defer srv.Close()
	c := &Client{Provider: "deepseek", BaseURL: srv.URL, APIKey: "k", Cheap: "deepseek-flash", HTTP: srv.Client()}
	if bal := c.Balance(); !bal.Supported || bal.RemainingUSD == nil || *bal.RemainingUSD != 12.50 || bal.Currency != "USD" {
		t.Fatalf("deepseek balance: %+v", bal)
	}
	oa := &Client{Provider: "openai", BaseURL: "https://api.openai.com/v1", APIKey: "k", Cheap: "gpt-4o-mini", HTTP: srv.Client()}
	bal := oa.Balance()
	if bal.Supported || !strings.Contains(bal.NoteES, "no expone saldo") {
		t.Fatalf("openai must be honest unsupported: %+v", bal)
	}
	local := &Client{Provider: "ollama", BaseURL: "http://127.0.0.1:11434/v1", Cheap: "llama3.1", HTTP: srv.Client()}
	if bal := local.Balance(); bal.Supported || !strings.Contains(bal.NoteES, "local") {
		t.Fatalf("ollama local: %+v", bal)
	}
}

func TestBalanceErrorIsShownNotHidden(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()
	c := balanceClient(srv, "openrouter", "openrouter/auto")
	bal := c.Balance()
	if bal.Err == "" || !strings.Contains(bal.Err, "401") {
		t.Fatalf("error must surface: %+v", bal)
	}
	if strings.Contains(bal.Err, "test-key") {
		t.Fatal("key leaked in error")
	}
}

package model

// Live API balance for `status`, asked by Lucas 2026-12-15:
// "cuando yo ponga status, me ponga el saldo de la api que este
// manejando, y los tokens gastados con el modelo, bien detallado".
//
// Only providers with a real, documented balance endpoint are
// queried, with the owner's own key, read-only, short timeout and
// a 60s cache so repeated `status` does not hammer the provider.
// The key itself is never returned or printed. Providers without
// a balance endpoint say so honestly instead of inventing a number;
// the local ledger detail (tokens by model) always shows.
//
// Verified endpoints:
//   - Legacy existing provider: GET {base}/balance -> {balance_usd, model_rates{...}}
//     (measured live 2026-12-15; existing configs only).
//   - OpenRouter: GET {base}/auth/key -> data{usage, limit,
//     limit_remaining, usage_daily/weekly/monthly, is_free_tier}.
//     That is per-key spend/cap; the account credit balance needs
//     a management key, so it is labeled as key spend, not saldo.
//   - DeepSeek: GET https://api.deepseek.com/user/balance ->
//     {is_available, balance_infos[{currency,total_balance,...}]}
//     (official docs api-docs.deepseek.com/api/get-user-balance).
//   - Generic routers (custom/omnirouter/omniroute/9router/
//     litellm): GET {base}/credits OpenRouter-style
//     {data:{total_credits,total_usage}} when the gateway offers
//     it; a 404/405 means "no expone saldo", never a guess.
//
// CHASE_STATUS_BALANCE=off disables the live query entirely
// (status then stays 100% local, like before).

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// Balance is one live balance snapshot. Pointer fields are nil
// when the provider does not report them.
type Balance struct {
	Provider     string
	Supported    bool     // provider has a balance endpoint we query
	RemainingUSD *float64 // account/key remaining, when reported
	UsedUSD      *float64 // spend reported by the provider
	LimitUSD     *float64 // per-key cap, when set
	Currency     string   // USD unless the provider says otherwise
	IsFreeTier   bool
	// RateUSDPerMTok is the provider-reported price for the daily
	// model when the balance endpoint carries rates (legacy does),
	// so status can price today's measured tokens.
	RateUSDPerMTok *float64
	NoteES, NoteEN string // honest label: what the number means
	Err            string // query failed; status shows it, never hides it
}

const balanceCacheTTL = 60 * time.Second

type balanceCache struct {
	at  time.Time
	key string
	bal Balance
}

// Balance queries the configured provider's balance endpoint.
// It never spends model tokens (these are account endpoints) and
// never returns the key.
func (c *Client) Balance() Balance {
	if c == nil || !c.Available() {
		return Balance{Supported: false, NoteES: "sin modelo configurado", NoteEN: "no model configured"}
	}
	snap := c.Snapshot()
	provider := snap.Provider
	if provider == "" {
		if p, ok := ProviderForBase(snap.BaseURL); ok {
			provider = p.ID
		}
	}
	bal := Balance{Provider: provider, Currency: "USD"}
	if strings.EqualFold(os.Getenv("CHASE_STATUS_BALANCE"), "off") {
		bal.NoteES = "consulta de saldo apagada (CHASE_STATUS_BALANCE=off)"
		bal.NoteEN = "balance query disabled (CHASE_STATUS_BALANCE=off)"
		return bal
	}
	if c.httpClient() == nil {
		// Hand-built client (tests): never touch the network.
		bal.NoteES = "saldo no consultado en este cliente"
		bal.NoteEN = "balance not queried in this client"
		return bal
	}
	cacheKey := provider + "|" + snap.BaseURL + "|" + snap.Cheap
	c.mu.Lock()
	if c.balCache.key == cacheKey && c.now().Sub(c.balCache.at) < balanceCacheTTL {
		cached := c.balCache.bal
		c.mu.Unlock()
		return cached
	}
	c.mu.Unlock()

	bal = c.fetchBalance(provider, bal)

	c.mu.Lock()
	c.balCache = balanceCache{at: c.now(), key: cacheKey, bal: bal}
	c.mu.Unlock()
	return bal
}

func (c *Client) fetchBalance(provider string, bal Balance) Balance {
	snap := c.Snapshot()
	base := strings.TrimRight(snap.BaseURL, "/")
	switch provider {
	case legacyProviderID:
		var resp struct {
			BalanceUSD *float64 `json:"balance_usd"`
			ModelRates map[string]struct {
				PriceUSDPerMTok float64 `json:"price_usd_per_mtok"`
			} `json:"model_rates"`
		}
		if err := c.getJSON(base+"/balance", &resp); err != nil {
			bal.Supported, bal.Err = true, err.Error()
			return bal
		}
		bal.Supported = true
		bal.RemainingUSD = resp.BalanceUSD
		if r, ok := resp.ModelRates[snap.Cheap]; ok && r.PriceUSDPerMTok > 0 {
			rate := r.PriceUSDPerMTok
			bal.RateUSDPerMTok = &rate
		}
		bal.NoteES, bal.NoteEN = "saldo de la cuenta del proveedor configurado", "configured provider account balance"
		return bal
	case "openrouter":
		var resp struct {
			Data struct {
				Usage          *float64 `json:"usage"`
				Limit          *float64 `json:"limit"`
				LimitRemaining *float64 `json:"limit_remaining"`
				IsFreeTier     bool     `json:"is_free_tier"`
			} `json:"data"`
		}
		if err := c.getJSON(base+"/auth/key", &resp); err != nil {
			bal.Supported, bal.Err = true, err.Error()
			return bal
		}
		bal.Supported = true
		bal.UsedUSD = resp.Data.Usage
		bal.LimitUSD = resp.Data.Limit
		bal.RemainingUSD = resp.Data.LimitRemaining
		bal.IsFreeTier = resp.Data.IsFreeTier
		if resp.Data.Limit == nil {
			bal.NoteES = "gasto de esta clave OpenRouter; sin tope de clave (el saldo total de la cuenta exige clave de gestión)"
			bal.NoteEN = "this OpenRouter key's spend; no per-key cap (total account balance needs a management key)"
		} else {
			bal.NoteES = "tope de esta clave OpenRouter y lo que queda de ese tope"
			bal.NoteEN = "this OpenRouter key's cap and what remains of it"
		}
		return bal
	case "deepseek":
		var resp struct {
			IsAvailable  bool `json:"is_available"`
			BalanceInfos []struct {
				Currency       string `json:"currency"`
				TotalBalance   string `json:"total_balance"`
				GrantedBalance string `json:"granted_balance"`
				ToppedUp       string `json:"topped_up_balance"`
			} `json:"balance_infos"`
		}
		// Official base is https://api.deepseek.com (no /v1);
		// tolerate a /v1 suffix from owner overrides.
		url := strings.TrimSuffix(base, "/v1") + "/user/balance"
		if err := c.getJSON(url, &resp); err != nil {
			bal.Supported, bal.Err = true, err.Error()
			return bal
		}
		bal.Supported = true
		for _, info := range resp.BalanceInfos {
			if v, err := strconv.ParseFloat(info.TotalBalance, 64); err == nil {
				bal.RemainingUSD = &v
				if info.Currency != "" {
					bal.Currency = info.Currency
				}
				break
			}
		}
		bal.NoteES, bal.NoteEN = "saldo de la cuenta DeepSeek", "DeepSeek account balance"
		return bal
	case "ollama", "lmstudio", "9router", "omniroute", "litellm", "freellm", "freelm", "llamacpp", "localai", "vllm", "jan", "gpt4all":
		if isLoopbackBase(base) {
			bal.NoteES = "proveedor local en tu equipo: no hay saldo que consultar"
			bal.NoteEN = "local provider on your machine: no balance to query"
			return bal
		}
		return c.genericCredits(base, bal)
	case "custom", "omnirouter":
		return c.genericCredits(base, bal)
	case "google":
		bal.NoteES = "Google Gemini no expone saldo por API (tier gratis con límites de cuota)"
		bal.NoteEN = "Google Gemini exposes no balance API (free tier with quota limits)"
		return bal
	default:
		bal.NoteES = "este proveedor no expone saldo por API con la clave normal; el gasto medido local va abajo"
		bal.NoteEN = "this provider exposes no balance API with a normal key; measured local spend is below"
		return bal
	}
}

// genericCredits tries the OpenRouter-style /credits endpoint some
// gateways implement. Any non-200 means "not offered", honestly.
func (c *Client) genericCredits(base string, bal Balance) Balance {
	var resp struct {
		Data struct {
			TotalCredits *float64 `json:"total_credits"`
			TotalUsage   *float64 `json:"total_usage"`
		} `json:"data"`
	}
	if err := c.getJSON(base+"/credits", &resp); err != nil {
		bal.NoteES = "este gateway no expone saldo en /credits; el gasto medido local va abajo"
		bal.NoteEN = "this gateway exposes no balance at /credits; measured local spend is below"
		return bal
	}
	bal.Supported = true
	bal.UsedUSD = resp.Data.TotalUsage
	if resp.Data.TotalCredits != nil && resp.Data.TotalUsage != nil {
		rem := *resp.Data.TotalCredits - *resp.Data.TotalUsage
		bal.RemainingUSD = &rem
		bal.LimitUSD = resp.Data.TotalCredits
	}
	bal.NoteES, bal.NoteEN = "créditos del gateway (/credits)", "gateway credits (/credits)"
	return bal
}

func (c *Client) getJSON(url string, out any) error {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	_, base, key, _, _ := c.config()
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	for k, v := range headersFor(base) {
		req.Header.Set(k, v)
	}
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return fmt.Errorf("sin respuesta del proveedor")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("HTTP %d del proveedor", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(out)
}

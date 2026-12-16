package chainlog

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// AgentCard is the ERC-8004 "Trustless Agents" registration file: the
// JSON an agent publishes (conventionally at /.well-known/agent-card.json)
// so other agents can discover who it is, where it serves and which trust
// models it supports. Registering the card's URI in the on-chain Identity
// Registry is a separate, owner-approved step that costs gas; generating
// and serving the card is free and already useful for A2A/MCP discovery.
type AgentCard struct {
	Type           string         `json:"type"`
	Name           string         `json:"name"`
	Description    string         `json:"description"`
	Image          string         `json:"image,omitempty"`
	Services       []AgentService `json:"services"`
	Registrations  []Registration `json:"registrations"`
	SupportedTrust []string       `json:"supportedTrust"`
	// DID is a Chase extension: the signing identity behind the card, so a
	// counterparty can verify signed work receipts offline.
	DID string `json:"did,omitempty"`
}

type AgentService struct {
	Name     string `json:"name"` // A2A, MCP, web, email...
	Endpoint string `json:"endpoint"`
	Version  string `json:"version,omitempty"`
}

type Registration struct {
	AgentID       uint64 `json:"agentId"`
	AgentRegistry string `json:"agentRegistry"` // CAIP-10 style eip155:<chain>:<contract>
}

// NewAgentCard builds a registration file for a Chase instance. It claims
// only what Chase can prove today: reputation feedback and signed local
// receipts; no stake-secured validation, no zkML, no TEE attestation.
func NewAgentCard(name, description, image, did string, services []AgentService) AgentCard {
	return AgentCard{
		Type:           "https://eips.ethereum.org/EIPS/eip-8004#registration-v1",
		Name:           name,
		Description:    description,
		Image:          image,
		Services:       services,
		Registrations:  []Registration{},
		SupportedTrust: []string{"reputation", "signed-receipts"},
		DID:            did,
	}
}

// --- x402: pay-per-request offers, gated by policy, never auto-paid ---

// PaymentOption is one entry of an x402 PAYMENT-REQUIRED header: a server
// asking for a stablecoin micropayment before serving a resource.
type PaymentOption struct {
	Scheme            string `json:"scheme"`
	Network           string `json:"network"`           // CAIP-2, e.g. eip155:8453 (Base)
	MaxAmountRequired string `json:"maxAmountRequired"` // atomic units
	Asset             string `json:"asset"`
	PayTo             string `json:"payTo"`
	Resource          string `json:"resource"`
	Description       string `json:"description"`
}

// PaymentRequired is the decoded x402 header.
type PaymentRequired struct {
	X402Version int             `json:"x402Version"`
	Accepts     []PaymentOption `json:"accepts"`
}

// ParsePaymentRequired decodes the base64 JSON of a PAYMENT-REQUIRED
// header. Parsing is not paying: it only makes the offer legible so the
// owner (or a pre-approved policy) can decide with real numbers.
func ParsePaymentRequired(header string) (*PaymentRequired, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(header))
	if err != nil {
		return nil, fmt.Errorf("chainlog: x402 header is not base64: %w", err)
	}
	var pr PaymentRequired
	if err := json.Unmarshal(raw, &pr); err != nil {
		return nil, fmt.Errorf("chainlog: x402 header is not valid JSON: %w", err)
	}
	if len(pr.Accepts) == 0 {
		return nil, errors.New("chainlog: x402 offer has no payment options")
	}
	return &pr, nil
}

// AmountUSD converts atomic units of a 6-decimal stablecoin (USDC/USDT)
// to dollars. Other decimals must be declared by the caller.
func (o PaymentOption) AmountUSD(decimals int) (float64, error) {
	atomic, err := strconv.ParseFloat(o.MaxAmountRequired, 64)
	if err != nil {
		return 0, fmt.Errorf("chainlog: bad x402 amount %q", o.MaxAmountRequired)
	}
	div := 1.0
	for i := 0; i < decimals; i++ {
		div *= 10
	}
	return atomic / div, nil
}

// SpendPolicy is the owner's standing rule for machine payments. The zero
// policy pays nothing: every offer comes back for human confirmation,
// exactly like every other consequential action in Chase.
type SpendPolicy struct {
	// MaxPerRequestUSD is the hard ceiling for a single request.
	MaxPerRequestUSD float64
	// ConfirmAboveUSD: offers above this always ask the owner first,
	// even inside the ceiling. Zero means always ask.
	ConfirmAboveUSD float64
	// AllowedNetworks lists CAIP-2 networks the owner accepts.
	AllowedNetworks []string
}

// Decision is the policy verdict for one offer. Chase never signs a
// payment from a Decision alone; Allow only means "inside the owner's
// pre-approved envelope", and the wallet step stays a separate,
// confirmable action with its own receipt in the chain log.
type Decision struct {
	Allow   bool
	Confirm bool // ask the owner before paying
	Reason  string
}

// Decide judges the cheapest acceptable option of an offer.
func (p SpendPolicy) Decide(pr *PaymentRequired) Decision {
	if pr == nil || len(pr.Accepts) == 0 {
		return Decision{Reason: "empty offer"}
	}
	best := -1.0
	var bestOpt PaymentOption
	for _, opt := range pr.Accepts {
		if len(p.AllowedNetworks) > 0 && !contains(p.AllowedNetworks, opt.Network) {
			continue
		}
		usd, err := opt.AmountUSD(6)
		if err != nil {
			continue
		}
		if best < 0 || usd < best {
			best, bestOpt = usd, opt
		}
	}
	if best < 0 {
		return Decision{Reason: "no option on an allowed network with a readable amount"}
	}
	if p.MaxPerRequestUSD <= 0 || best > p.MaxPerRequestUSD {
		return Decision{Confirm: true, Reason: fmt.Sprintf(
			"offer is US$%.4f on %s, above the pre-approved ceiling US$%.4f; owner decides",
			best, bestOpt.Network, p.MaxPerRequestUSD)}
	}
	if p.ConfirmAboveUSD <= 0 || best > p.ConfirmAboveUSD {
		return Decision{Allow: true, Confirm: true, Reason: fmt.Sprintf(
			"offer US$%.4f on %s is inside the ceiling but above the confirm threshold",
			best, bestOpt.Network)}
	}
	return Decision{Allow: true, Reason: fmt.Sprintf(
		"offer US$%.4f on %s inside the owner's pre-approved envelope", best, bestOpt.Network)}
}

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

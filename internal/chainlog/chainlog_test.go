package chainlog

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testLog(t *testing.T) (*Log, string) {
	t.Helper()
	id, err := IdentityFromSeed(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "chain.jsonl")
	l, err := OpenLog(path, id)
	if err != nil {
		t.Fatal(err)
	}
	for i, kind := range []string{"mission", "budget", "release", "book", "vote"} {
		if _, err := l.Append(kind, "subject-"+kind, []byte{byte(i)}); err != nil {
			t.Fatal(err)
		}
	}
	return l, path
}

func TestDIDRoundTrip(t *testing.T) {
	id, err := NewIdentity()
	if err != nil {
		t.Fatal(err)
	}
	did := id.DID()
	if !strings.HasPrefix(did, "did:key:z6Mk") {
		t.Fatalf("unexpected did:key shape: %s", did)
	}
	pub, err := PublicKeyFromDID(did)
	if err != nil {
		t.Fatal(err)
	}
	if !pub.Equal(id.Public) {
		t.Fatal("public key mismatch after round trip")
	}
	if _, err := PublicKeyFromDID("did:web:example.com"); err == nil {
		t.Fatal("did:web must be rejected")
	}
}

func TestChainVerifiesAndDetectsTampering(t *testing.T) {
	_, path := testLog(t)
	entries, err := ReadEntries(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 5 {
		t.Fatalf("want 5 entries, got %d", len(entries))
	}
	if err := VerifyEntries(entries); err != nil {
		t.Fatalf("clean chain must verify: %v", err)
	}

	edited := append([]Entry(nil), entries...)
	edited[2].Subject = "subject-forged"
	if err := VerifyEntries(edited); err == nil {
		t.Fatal("edited entry must break verification")
	}

	deleted := append(append([]Entry(nil), entries[:2]...), entries[3:]...)
	if err := VerifyEntries(deleted); err == nil {
		t.Fatal("deleted entry must break verification")
	}

	reordered := append([]Entry(nil), entries...)
	reordered[1], reordered[3] = reordered[3], reordered[1]
	if err := VerifyEntries(reordered); err == nil {
		t.Fatal("reordered entries must break verification")
	}

	forged := append([]Entry(nil), entries...)
	forged[0].Signature = strings.Repeat("00", 64)
	if err := VerifyEntries(forged); err == nil {
		t.Fatal("forged signature must break verification")
	}
}

func TestOpenLogRefusesTamperedChain(t *testing.T) {
	l, path := testLog(t)
	entries, _ := ReadEntries(path)
	entries[1].Kind = "budget-forged"
	// Rewrite the file with the tampered entry.
	var sb strings.Builder
	for _, e := range entries {
		line, _ := json.Marshal(e)
		sb.Write(line)
		sb.WriteByte('\n')
	}
	if err := writeFile(path, sb.String()); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenLog(path, l.id); err == nil {
		t.Fatal("opening a tampered chain must fail loudly")
	}
}

func writeFile(path, content string) error {
	return os.WriteFile(path, []byte(content), 0o600)
}

func TestMerkleRootAndInclusionProof(t *testing.T) {
	_, path := testLog(t)
	entries, _ := ReadEntries(path)
	root, err := MerkleRoot(entries)
	if err != nil {
		t.Fatal(err)
	}
	if len(root) != 32 {
		t.Fatalf("root must be 32 bytes, got %d", len(root))
	}
	for i := range entries {
		proof, err := InclusionProof(entries, i)
		if err != nil {
			t.Fatal(err)
		}
		if !VerifyInclusion(entries[i].Hash, proof, root) {
			t.Fatalf("inclusion proof failed for entry %d", i)
		}
		// A proof for one entry must not validate another.
		other := entries[(i+1)%len(entries)].Hash
		if VerifyInclusion(other, proof, root) {
			t.Fatalf("proof of entry %d wrongly validates another entry", i)
		}
	}
	if _, err := MerkleRoot(nil); err == nil {
		t.Fatal("empty chain must have no root")
	}
}

func TestAnchorSubmitSendsOnlyDigest(t *testing.T) {
	var got []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/digest" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		buf := make([]byte, 64)
		n, _ := r.Body.Read(buf)
		got = buf[:n]
		w.Write([]byte{0x01, 0x02, 0x03}) // partial proof bytes
	}))
	defer srv.Close()

	digest := make([]byte, 32)
	for i := range digest {
		digest[i] = byte(i)
	}
	client := &AnchorClient{Calendars: []string{srv.URL}}
	proofs, err := client.Submit(context.Background(), digest)
	if err != nil {
		t.Fatal(err)
	}
	if len(proofs) != 1 || len(proofs[srv.URL]) != 3 {
		t.Fatalf("unexpected proofs: %v", proofs)
	}
	if hex.EncodeToString(got) != hex.EncodeToString(digest) {
		t.Fatal("calendar must receive exactly the 32-byte digest, nothing else")
	}
	if _, err := client.Submit(context.Background(), []byte{1}); err == nil {
		t.Fatal("short digest must be rejected")
	}
}

func TestSaltedDigestHidesRoot(t *testing.T) {
	root := make([]byte, 32)
	salted := SaltedDigest(root, []byte("nonce-del-dueno"))
	if hex.EncodeToString(salted) == hex.EncodeToString(root) {
		t.Fatal("salted digest must differ from the root")
	}
}

func TestAgentCardShape(t *testing.T) {
	card := NewAgentCard("Chase", "agente liviano", "", "did:key:z6Mkexample",
		[]AgentService{{Name: "MCP", Endpoint: "https://example.invalid/mcp"}})
	raw, err := json.Marshal(card)
	if err != nil {
		t.Fatal(err)
	}
	var back map[string]any
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"type", "name", "description", "services", "registrations", "supportedTrust"} {
		if _, ok := back[key]; !ok {
			t.Fatalf("agent card missing ERC-8004 field %q", key)
		}
	}
}

func TestX402PolicyNeverPaysAlone(t *testing.T) {
	offer := PaymentRequired{X402Version: 1, Accepts: []PaymentOption{{
		Scheme: "exact", Network: "eip155:8453", MaxAmountRequired: "10000", // US$0.01
		Asset: "USDC", PayTo: "0x0000000000000000000000000000000000000000",
		Resource: "https://example.invalid/data", Description: "un dato",
	}}}
	raw, _ := json.Marshal(offer)
	parsed, err := ParsePaymentRequired(base64.StdEncoding.EncodeToString(raw))
	if err != nil {
		t.Fatal(err)
	}

	zero := SpendPolicy{}.Decide(parsed)
	if zero.Allow || !zero.Confirm {
		t.Fatalf("zero policy must ask the owner, got %+v", zero)
	}
	inside := SpendPolicy{MaxPerRequestUSD: 0.05, ConfirmAboveUSD: 0.02,
		AllowedNetworks: []string{"eip155:8453"}}.Decide(parsed)
	if !inside.Allow || inside.Confirm {
		t.Fatalf("offer inside envelope must allow without confirm, got %+v", inside)
	}
	wrongNet := SpendPolicy{MaxPerRequestUSD: 1,
		AllowedNetworks: []string{"eip155:1"}}.Decide(parsed)
	if wrongNet.Allow {
		t.Fatalf("wrong network must not allow, got %+v", wrongNet)
	}
	if _, err := ParsePaymentRequired("not-base64!!"); err == nil {
		t.Fatal("garbage header must be rejected")
	}
}

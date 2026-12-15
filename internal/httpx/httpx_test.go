package httpx

import "testing"

func TestDNSOverride(t *testing.T) {
	t.Setenv("CHASE_DNS", "1.1.1.1, 8.8.8.8:53")
	got := dnsServers()
	if len(got) != 2 || got[0] != "1.1.1.1:53" || got[1] != "8.8.8.8:53" {
		t.Fatalf("dnsServers = %v", got)
	}
	if Client(0) == nil {
		t.Fatal("nil client")
	}
}

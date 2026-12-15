// Package httpx builds HTTP clients that also work on Android,
// where the pure-Go resolver finds no /etc/resolv.conf and would
// otherwise dial [::1]:53 (connection refused — the exact failure
// Lucas saw in the APK). When the system resolver is missing or
// points at loopback, fall back to public DNS; CHASE_DNS overrides
// (comma-separated, e.g. "1.1.1.1,8.8.8.8"). On a normal server with
// a real resolv.conf the system resolver is used untouched.
package httpx

import (
	"context"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

var publicDNS = []string{"1.1.1.1:53", "8.8.8.8:53", "9.9.9.9:53"}

func dnsServers() []string {
	if v := strings.TrimSpace(os.Getenv("CHASE_DNS")); v != "" {
		var out []string
		for _, s := range strings.Split(v, ",") {
			s = strings.TrimSpace(s)
			if s == "" {
				continue
			}
			if _, _, err := net.SplitHostPort(s); err != nil {
				s = net.JoinHostPort(s, "53")
			}
			out = append(out, s)
		}
		if len(out) > 0 {
			return out
		}
	}
	data, err := os.ReadFile("/etc/resolv.conf")
	if err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			f := strings.Fields(line)
			if len(f) == 2 && f[0] == "nameserver" {
				ip := net.ParseIP(f[1])
				if ip != nil && !ip.IsLoopback() && !ip.IsUnspecified() {
					return nil // real system resolver: leave it alone
				}
			}
		}
	}
	return publicDNS
}

// Client returns an HTTP client with the Android-safe resolver.
func Client(timeout time.Duration) *http.Client {
	servers := dnsServers()
	if servers == nil {
		return &http.Client{Timeout: timeout}
	}
	dialer := &net.Dialer{
		Timeout: 30 * time.Second,
		Resolver: &net.Resolver{
			PreferGo: true,
			Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
				var last error
				d := net.Dialer{Timeout: 5 * time.Second}
				for _, s := range servers {
					conn, err := d.DialContext(ctx, "udp", s)
					if err == nil {
						return conn, nil
					}
					last = err
				}
				return nil, last
			},
		},
	}
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.DialContext = dialer.DialContext
	return &http.Client{Timeout: timeout, Transport: tr}
}

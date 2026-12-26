package agent

import (
	"strings"
	"testing"
)

func TestCheckAttachableText(t *testing.T) {
	tests := []struct {
		name       string
		content    string
		wantOK     bool
		wantSubstr string
	}{
		{
			name:    "empty string",
			content: "",
			wantOK:  true,
		},
		{
			name:    "whitespace only",
			content: "   \n\t  ",
			wantOK:  true,
		},
		{
			name:    "normal documentation text",
			content: "Informe mensual de ventas.\nTotal: 1500 EUR.\nSin credenciales en este archivo.",
			wantOK:  true,
		},
		{
			name:    "word containing sk- substring does not false positive",
			content: "task-1234567890abcdef and disk-usage-report-2026 are valid names.",
			wantOK:  true,
		},
		{
			name:    "api_key with env var placeholder",
			content: "api_key=$OPENAI_API_KEY",
			wantOK:  true,
		},
		{
			name:    "api_key with angle bracket placeholder",
			content: `api_key="<YOUR_KEY_HERE>"`,
			wantOK:  true,
		},
		{
			name:    "api_key with YOUR_ placeholder",
			content: `api_key="YOUR_API_KEY_HERE"`,
			wantOK:  true,
		},
		{
			name:    "api_key with masked value",
			content: "api_key=************",
			wantOK:  true,
		},
		{
			name:    "api_key with os.Getenv",
			content: `api_key=os.Getenv("SERVICE_KEY")`,
			wantOK:  true,
		},
		{
			name:       "sk- OpenAI-style key",
			content:    "OPENAI=sk-abcdefghijklmnopqrstuvwxyz123456",
			wantOK:     false,
			wantSubstr: "sk-",
		},
		{
			name:       "sk-proj- key",
			content:    "export TOKEN=sk-proj-AbCdEf1234567890_xyz",
			wantOK:     false,
			wantSubstr: "sk-",
		},
		{
			name:       "ghp_ GitHub token",
			content:    "Authorization: token ghp_1234567890abcdef1234567890",
			wantOK:     false,
			wantSubstr: "ghp_",
		},
		{
			name:       "AKIA AWS access key ID",
			content:    "aws_access_key_id = AKIAIOSFODNN7EXAMPLE",
			wantOK:     false,
			wantSubstr: "AKIA",
		},
		{
			name:       "PEM RSA private key",
			content:    "-----BEGIN RSA PRIVATE KEY-----\nMIIEpAIBAAKCAQEA...\n-----END RSA PRIVATE KEY-----",
			wantOK:     false,
			wantSubstr: "PEM",
		},
		{
			name:       "PEM generic private key",
			content:    "-----BEGIN PRIVATE KEY-----\nabcdef\n-----END PRIVATE KEY-----",
			wantOK:     false,
			wantSubstr: "PEM",
		},
		{
			name:       "PEM OpenSSH private key",
			content:    "-----BEGIN OPENSSH PRIVATE KEY-----\nb3BlbnNzaC1rZXk\n-----END OPENSSH PRIVATE KEY-----",
			wantOK:     false,
			wantSubstr: "PEM",
		},
		{
			name:       "hardcoded api_key unquoted",
			content:    "api_key=AbCdEfGhIjKlMnOp1234",
			wantOK:     false,
			wantSubstr: "api_key",
		},
		{
			name:       "hardcoded API_KEY quoted",
			content:    `API_KEY = "live_9876543210fedcba"`,
			wantOK:     false,
			wantSubstr: "api_key",
		},
		{
			name:       "hardcoded api_key JSON style",
			content:    `{"api_key": "prod_secret_token_9988"}`,
			wantOK:     false,
			wantSubstr: "api_key",
		},
		{
			name:       "placeholder followed by real hardcoded api_key",
			content:    "api_key=YOUR_API_KEY\napi_key=real_secret_value_123456",
			wantOK:     false,
			wantSubstr: "api_key",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ok, reason := CheckAttachableText(tc.content)
			if ok != tc.wantOK {
				t.Fatalf("CheckAttachableText() ok = %v (reason=%q), want %v", ok, reason, tc.wantOK)
			}
			if tc.wantOK && reason != "" {
				t.Fatalf("CheckAttachableText() returned unexpected reason %q for safe text", reason)
			}
			if !tc.wantOK {
				if reason == "" {
					t.Fatalf("CheckAttachableText() returned empty reason for secret leak")
				}
				if tc.wantSubstr != "" && !strings.Contains(reason, tc.wantSubstr) {
					t.Fatalf("CheckAttachableText() reason = %q, want substring %q", reason, tc.wantSubstr)
				}
			}
		})
	}
}

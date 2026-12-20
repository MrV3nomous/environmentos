package security

import (
	"strings"
	"testing"
)

func TestSensitivePaths(t *testing.T) {
	for _, p := range []string{".env", ".env.production", "keys/private.pem", "secrets/service.json", "id_ed25519"} {
		if !IsSensitivePath(p) {
			t.Errorf("expected %q to be sensitive", p)
		}
	}
	for _, p := range []string{".env.example", "README.md", "src/app.go"} {
		if IsSensitivePath(p) {
			t.Errorf("unexpected sensitive path %q", p)
		}
	}
}
func TestRedactSecrets(t *testing.T) {
	input := "API_KEY=\"sk-abcdefghijklmnopqrstuvwxyz012345\"\npassword=supersecretpassword"
	got := Redact(input)
	if strings.Contains(got, "sk-abcdefghijklmnopqrstuvwxyz") || strings.Contains(got, "supersecretpassword") {
		t.Fatalf("secret was not redacted: %s", got)
	}
}

func TestRedactCommonCredentialForms(t *testing.T) {
	input := `API_KEY="sk-example-secret-value-123456" Authorization: Bearer abcdefghijklmnopqrstuvwxyz postgres://user:dbpassword@localhost:5432/app sk_live_abcdefghijklmnop`
	got := Redact(input)
	for _, secret := range []string{"sk-example-secret-value-123456", "abcdefghijklmnopqrstuvwxyz", "dbpassword", "sk_live_abcdefghijklmnop"} {
		if strings.Contains(got, secret) {
			t.Fatalf("secret %q was not redacted: %s", secret, got)
		}
	}
	if !strings.Contains(got, "[REDACTED]") {
		t.Fatalf("expected redaction markers: %s", got)
	}
}
func TestRedactPreservesNonSecretTokenMetrics(t *testing.T) {
	input := `{"approxTokens":7341,"access_token":"access-secret-value-123456","token":"generic-secret-value-123456"}`
	got := Redact(input)
	if !strings.Contains(got, `"approxTokens":7341`) {
		t.Fatalf("non-secret token metric was modified: %s", got)
	}
	for _, secret := range []string{"access-secret-value-123456", "generic-secret-value-123456"} {
		if strings.Contains(got, secret) {
			t.Fatalf("credential %q was not redacted: %s", secret, got)
		}
	}
	if !strings.Contains(got, "[REDACTED]") {
		t.Fatalf("expected credential redaction markers: %s", got)
	}
}

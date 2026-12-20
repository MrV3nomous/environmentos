package integrations

import (
	"strings"
	"testing"
)

func TestSanitizeExternalValueRemovesSupabaseCredentials(t *testing.T) {
	input := map[string]any{
		"API_URL":            "https://project.supabase.co",
		"ANON_KEY":           "eyJaaaaaaaaaaaa.eyJbbbbbbbbbb.eyJcccccccccc",
		"SERVICE_ROLE_KEY":   "service-role-secret-value",
		"DB_URL":             "postgres://postgres:database-password@127.0.0.1:5432/postgres",
		"nested":             map[string]any{"JWT_SECRET": "jwt-secret-value"},
		"nonSensitiveStatus": "running",
	}
	got := sanitizeExternalValue(input).(map[string]any)
	for _, key := range []string{"ANON_KEY", "SERVICE_ROLE_KEY"} {
		if got[key] != "[REDACTED]" {
			t.Fatalf("expected %s to be redacted, got %#v", key, got[key])
		}
	}
	if strings.Contains(got["DB_URL"].(string), "database-password") {
		t.Fatalf("database password leaked: %#v", got["DB_URL"])
	}
	nested := got["nested"].(map[string]any)
	if nested["JWT_SECRET"] != "[REDACTED]" {
		t.Fatalf("JWT secret leaked: %#v", nested)
	}
	if got["nonSensitiveStatus"] != "running" {
		t.Fatalf("non-sensitive status was unexpectedly changed: %#v", got)
	}
}

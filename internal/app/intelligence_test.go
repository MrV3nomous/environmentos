package app

import "testing"

func TestTokenCountsSplitIdentifiersAndPaths(t *testing.T) {
	got := tokenCounts("ValidateToken user_id src/authentication/AuthService.ts", 100)
	for _, term := range []string{"validatetoken", "validate", "token", "user_id", "user", "id", "authentication", "authservice", "auth", "service"} {
		if got[term] == 0 {
			t.Errorf("expected token %q in %#v", term, got)
		}
	}
}

func TestTermsAreDeterministicAndBounded(t *testing.T) {
	first := terms("ValidateToken token validate authorization organisation permission migration security context")
	second := terms("ValidateToken token validate authorization organisation permission migration security context")
	if len(first) == 0 || len(first) > 24 {
		t.Fatalf("unexpected token count: %d", len(first))
	}
	if len(first) != len(second) {
		t.Fatalf("tokenization is not deterministic: %v != %v", first, second)
	}
	for i := range first {
		if first[i] != second[i] {
			t.Fatalf("tokenization order differs: %v != %v", first, second)
		}
	}
}

func TestNormalizeMemorySourcePathRejectsAbsoluteAndSensitivePaths(t *testing.T) {
	for _, input := range []string{`C:\Users\Raj\.env`, `/etc/passwd`, `../outside.go`, `.env.production`, `secrets/token.txt`} {
		if got, err := normalizeMemorySourcePath(input); err == nil {
			t.Errorf("expected unsafe path %q to be rejected, got %q", input, got)
		}
	}
	got, err := normalizeMemorySourcePath(`internal\app\engine.go`)
	if err != nil || got != "internal/app/engine.go" {
		t.Fatalf("normal safe path was rejected or not normalized: %q, %v", got, err)
	}
}

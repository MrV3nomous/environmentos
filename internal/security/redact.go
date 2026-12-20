package security

import (
	"regexp"
	"strings"
)

var secretPatterns = []struct {
	re          *regexp.Regexp
	replacement string
}{
	{regexp.MustCompile(`(?i)\b(api[_-]?key|access[_-]?token|auth[_-]?token|refresh[_-]?token|_?auth|authorization|client[_-]?secret|password|passwd|secret|token)\b["']?\s*[:=]\s*["']?[^\s"']{8,}`), "$1=[REDACTED]"},
	{regexp.MustCompile(`(?i)(authorization["']?\s*[:=]\s*["']?Bearer\s+)[A-Za-z0-9._~+/-]{16,}`), "$1[REDACTED]"},
	{regexp.MustCompile(`(?i)(postgres(?:ql)?|mysql|mongodb(?:\+srv)?):\/\/([^:/\s]+):([^@\s]+)@`), "$1://$2:[REDACTED]@"},
	{regexp.MustCompile(`(?i)-----BEGIN (?:RSA |EC |OPENSSH )?PRIVATE KEY-----[\s\S]*?-----END (?:RSA |EC |OPENSSH )?PRIVATE KEY-----`), "[REDACTED PRIVATE KEY]"},
	{regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{20,}\b`), "[REDACTED TOKEN]"},
	{regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{20,}\b`), "[REDACTED TOKEN]"},
	{regexp.MustCompile(`\b(?:sk|rk)_(?:live|test)_[A-Za-z0-9]{16,}\b`), "[REDACTED TOKEN]"},
	{regexp.MustCompile(`\bxox[baprs]-[A-Za-z0-9-]{20,}\b`), "[REDACTED TOKEN]"},
	{regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`), "[REDACTED TOKEN]"},
	{regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\b`), "[REDACTED JWT]"},
}

func IsSensitivePath(path string) bool {
	p := strings.ToLower(strings.ReplaceAll(path, "\\", "/"))
	base := p[strings.LastIndex(p, "/")+1:]
	if base == ".env" || strings.HasPrefix(base, ".env.") && base != ".env.example" {
		return true
	}
	for _, suffix := range []string{".pem", ".key", ".p12", ".pfx", ".keystore", ".jks"} {
		if strings.HasSuffix(base, suffix) {
			return true
		}
	}
	for _, name := range []string{"id_rsa", "id_ed25519", "credentials.json", "service-account.json", "secrets.yaml", "secrets.yml"} {
		if base == name {
			return true
		}
	}
	normalized := "/" + strings.Trim(p, "/") + "/"
	return strings.Contains(normalized, "/secrets/") || strings.Contains(normalized, "/credentials/")
}

func Redact(input string) string {
	out := input
	for _, item := range secretPatterns {
		out = item.re.ReplaceAllString(out, item.replacement)
	}
	return out
}

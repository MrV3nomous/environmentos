package integrations

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/MrV3nomous/environment-os/internal/security"
	"github.com/jackc/pgx/v5"
)

var repositoryNameRE = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)

type Result struct {
	Provider  string         `json:"provider"`
	Status    string         `json:"status"`
	Message   string         `json:"message"`
	CheckedAt time.Time      `json:"checkedAt"`
	Details   map[string]any `json:"details,omitempty"`
}

func Check(ctx context.Context, provider, root string, config map[string]string) Result {
	r := Result{Provider: provider, CheckedAt: time.Now().UTC(), Details: map[string]any{}}
	switch provider {
	case "github":
		repo := config["repo"]
		if !repositoryNameRE.MatchString(repo) {
			r.Status = "needs_configuration"
			r.Message = "Set a valid repository in owner/name format."
			return r
		}
		req, reqErr := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/repos/"+repo, nil)
		if reqErr != nil {
			r.Status = "error"
			r.Message = "Could not create GitHub metadata request."
			return r
		}
		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("User-Agent", "EnvironmentOS/1.0")
		if token := os.Getenv("GITHUB_TOKEN"); token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		client := &http.Client{Timeout: 5 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			r.Status = "error"
			r.Message = err.Error()
			return r
		}
		defer resp.Body.Close()
		if resp.StatusCode == 200 {
			limited := http.MaxBytesReader(nil, resp.Body, 1<<20)
			var data struct {
				Name          string `json:"full_name"`
				DefaultBranch string `json:"default_branch"`
				Private       bool   `json:"private"`
				HTMLURL       string `json:"html_url"`
			}
			if err := json.NewDecoder(limited).Decode(&data); err != nil {
				r.Status = "error"
				r.Message = err.Error()
				return r
			}
			r.Status = "ok"
			r.Message = "GitHub repository metadata retrieved (read-only)."
			r.Details = map[string]any{"repository": data.Name, "defaultBranch": data.DefaultBranch, "private": data.Private, "url": data.HTMLURL}
			return r
		}
		r.Status = "error"
		r.Message = fmt.Sprintf("GitHub returned HTTP %d; check repository visibility, token and scopes.", resp.StatusCode)
		return r
	case "postgres":
		dsn := os.Getenv("ENVOS_POSTGRES_DSN")
		if dsn == "" {
			r.Status = "needs_configuration"
			r.Message = "Set ENVOS_POSTGRES_DSN to a read-only PostgreSQL connection string."
			return r
		}
		cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		conn, err := pgx.Connect(cctx, dsn)
		if err != nil {
			r.Status = "error"
			r.Message = "PostgreSQL connection failed; verify the read-only connection configuration."
			return r
		}
		defer conn.Close(context.Background())
		// Enforce read-only transactions for this connection even if the supplied
		// database role has broader privileges. A dedicated read-only role remains
		// the recommended defence-in-depth configuration.
		if _, err := conn.Exec(cctx, "SET SESSION CHARACTERISTICS AS TRANSACTION READ ONLY"); err != nil {
			r.Status = "error"
			r.Message = "PostgreSQL read-only session could not be established."
			return r
		}
		var version string
		if err := conn.QueryRow(cctx, "SELECT current_setting('server_version')").Scan(&version); err != nil {
			r.Status = "error"
			r.Message = err.Error()
			return r
		}
		rows, err := conn.Query(cctx, "SELECT table_schema, count(*) FROM information_schema.tables WHERE table_type='BASE TABLE' AND table_schema NOT IN ('pg_catalog','information_schema') GROUP BY table_schema ORDER BY table_schema")
		if err != nil {
			r.Status = "error"
			r.Message = err.Error()
			return r
		}
		schemas := map[string]int{}
		for rows.Next() {
			var name string
			var n int
			if err := rows.Scan(&name, &n); err == nil {
				schemas[name] = n
			}
		}
		rows.Close()
		r.Status = "ok"
		r.Message = "PostgreSQL is reachable; visible table inventory retrieved (read-only)."
		r.Details = map[string]any{"serverVersion": version, "schemas": schemas}
		return r
	case "docker":
		out, err := exec.CommandContext(ctx, "docker", "info", "--format", "{{.ServerVersion}}").Output()
		if err != nil {
			r.Status = "error"
			r.Message = "Docker Engine unavailable: " + err.Error()
			return r
		}
		ver := strings.TrimSpace(string(out))
		containers, err := exec.CommandContext(ctx, "docker", "ps", "--format", "{{.Names}}\t{{.Image}}\t{{.Status}}").Output()
		if err != nil {
			r.Status = "error"
			r.Message = "Docker is installed but container inspection failed: " + err.Error()
			return r
		}
		list := []string{}
		for _, line := range strings.Split(strings.TrimSpace(string(containers)), "\n") {
			if line != "" {
				list = append(list, line)
			}
		}
		r.Status = "ok"
		r.Message = "Docker Engine inspected (read-only)."
		r.Details = map[string]any{"serverVersion": ver, "runningContainers": list}
		return r
	case "supabase":
		cmd := exec.CommandContext(ctx, "supabase", "status", "--output", "json")
		cmd.Dir = root
		out, err := cmd.CombinedOutput()
		if err != nil {
			v, verr := exec.CommandContext(ctx, "supabase", "--version").CombinedOutput()
			if verr != nil {
				r.Status = "unavailable"
				r.Message = "Supabase CLI not found on PATH."
				return r
			}
			r.Status = "needs_configuration"
			r.Message = security.Redact("Supabase CLI is installed (" + strings.TrimSpace(string(v)) + ") but local project status is unavailable: " + strings.TrimSpace(string(out)))
			return r
		}
		var data map[string]any
		if json.Unmarshal(out, &data) == nil {
			clean, ok := sanitizeExternalValue(data).(map[string]any)
			if ok {
				r.Details = clean
			}
		}
		r.Status = "ok"
		r.Message = "Local Supabase project status retrieved (read-only)."
		return r
	default:
		r.Status = "unsupported"
		r.Message = "Unsupported integration provider: " + provider
		return r
	}
}

func sanitizeExternalValue(value any) any {
	switch v := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, item := range v {
			lower := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(key, "-", "_"), " ", "_"))
			if strings.Contains(lower, "secret") || strings.Contains(lower, "token") || strings.Contains(lower, "password") || strings.Contains(lower, "private_key") || strings.Contains(lower, "service_role") || strings.Contains(lower, "anon_key") || lower == "auth" || lower == "key" || strings.HasSuffix(lower, "_key") {
				out[key] = "[REDACTED]"
			} else {
				out[key] = sanitizeExternalValue(item)
			}
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = sanitizeExternalValue(item)
		}
		return out
	case string:
		return security.Redact(v)
	default:
		return value
	}
}

package integrations

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/MrV3nomous/environment-os/internal/process"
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
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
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
	case "gitlab":
		return checkGitLab(ctx, r, config["repo"])
	case "bitbucket":
		return checkBitbucket(ctx, r, config["repo"])
	case "mysql":
		out, err := process.CommandContext(ctx, "mysql", "--connect-timeout=5", "--batch", "--skip-column-names", "--execute", "SELECT VERSION()").CombinedOutput()
		if err != nil {
			r.Status = "unavailable"
			r.Message = security.Redact("MySQL client check failed: " + strings.TrimSpace(string(out)))
			return r
		}
		r.Status = "ok"
		r.Message = "MySQL-compatible server responded to a read-only version query."
		r.Details = map[string]any{"serverVersion": strings.TrimSpace(string(out))}
		return r
	case "redis":
		out, err := process.CommandContext(ctx, "redis-cli", "--no-auth-warning", "PING").CombinedOutput()
		if err != nil || !strings.Contains(strings.ToUpper(string(out)), "PONG") {
			r.Status = "unavailable"
			r.Message = security.Redact("Redis check failed: " + strings.TrimSpace(string(out)))
			return r
		}
		r.Status = "ok"
		r.Message = "Redis responded to PING. No keys were read or modified."
		return r
	case "kubernetes":
		out, err := process.CommandContext(ctx, "kubectl", "get", "namespaces", "-o", "name").CombinedOutput()
		if err != nil {
			r.Status = "unavailable"
			r.Message = security.Redact("Kubernetes namespace inspection failed: " + strings.TrimSpace(string(out)))
			return r
		}
		namespaces := 0
		for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			if strings.TrimSpace(line) != "" {
				namespaces++
			}
		}
		r.Status = "ok"
		r.Message = "Kubernetes context is reachable; namespace inventory retrieved (read-only)."
		r.Details = map[string]any{"namespaceCount": namespaces}
		return r
	case "terraform":
		cmd := process.CommandContext(ctx, "terraform", "workspace", "show")
		cmd.Dir = root
		out, err := cmd.CombinedOutput()
		if err != nil {
			r.Status = "needs_configuration"
			r.Message = security.Redact("Terraform workspace is unavailable in this project: " + strings.TrimSpace(string(out)))
			return r
		}
		r.Status = "ok"
		r.Message = "Terraform workspace inspected (read-only). No init, plan or apply was run."
		r.Details = map[string]any{"workspace": strings.TrimSpace(string(out))}
		return r
	case "aws":
		out, err := process.CommandContext(ctx, "aws", "sts", "get-caller-identity", "--output", "json").CombinedOutput()
		if err != nil {
			r.Status = "unavailable"
			r.Message = security.Redact("AWS identity check failed: " + strings.TrimSpace(string(out)))
			return r
		}
		var identity struct {
			Account string `json:"Account"`
			Arn     string `json:"Arn"`
		}
		if err := json.Unmarshal(out, &identity); err != nil {
			r.Status = "error"
			r.Message = "AWS returned an unreadable identity response."
			return r
		}
		r.Status = "ok"
		r.Message = "AWS identity verified through STS."
		r.Details = map[string]any{"account": identity.Account, "arn": security.Redact(identity.Arn)}
		return r
	case "firebase":
		out, err := process.CommandContext(ctx, "firebase", "projects:list", "--json").CombinedOutput()
		if err != nil {
			r.Status = "unavailable"
			r.Message = security.Redact("Firebase CLI project check failed: " + strings.TrimSpace(string(out)))
			return r
		}
		r.Status = "ok"
		r.Message = "Firebase CLI authentication and project listing succeeded (read-only)."
		return r
	case "vercel":
		out, err := process.CommandContext(ctx, "vercel", "whoami").CombinedOutput()
		if err != nil {
			r.Status = "unavailable"
			r.Message = security.Redact("Vercel identity check failed: " + strings.TrimSpace(string(out)))
			return r
		}
		r.Status = "ok"
		r.Message = "Vercel CLI identity verified."
		r.Details = map[string]any{"identity": security.Redact(strings.TrimSpace(string(out)))}
		return r
	case "netlify":
		out, err := process.CommandContext(ctx, "netlify", "status").CombinedOutput()
		if err != nil {
			r.Status = "unavailable"
			r.Message = security.Redact("Netlify status check failed: " + strings.TrimSpace(string(out)))
			return r
		}
		r.Status = "ok"
		r.Message = "Netlify CLI status inspected."
		r.Details = map[string]any{"status": security.Redact(strings.TrimSpace(string(out)))}
		return r
	case "cloudflare":
		out, err := process.CommandContext(ctx, "wrangler", "whoami").CombinedOutput()
		if err != nil {
			r.Status = "unavailable"
			r.Message = security.Redact("Cloudflare Wrangler identity check failed: " + strings.TrimSpace(string(out)))
			return r
		}
		r.Status = "ok"
		r.Message = "Cloudflare Wrangler identity verified."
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
		out, err := process.CommandContext(ctx, "docker", "info", "--format", "{{.ServerVersion}}").Output()
		if err != nil {
			r.Status = "error"
			r.Message = "Docker Engine unavailable: " + err.Error()
			return r
		}
		ver := strings.TrimSpace(string(out))
		containers, err := process.CommandContext(ctx, "docker", "ps", "--format", "{{.Names}}\t{{.Image}}\t{{.Status}}").Output()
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
		cmd := process.CommandContext(ctx, "supabase", "status", "--output", "json")
		cmd.Dir = root
		out, err := cmd.CombinedOutput()
		if err != nil {
			v, verr := process.CommandContext(ctx, "supabase", "--version").CombinedOutput()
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
func checkGitLab(ctx context.Context, result Result, repository string) Result {
	if !repositoryNameRE.MatchString(repository) {
		result.Status = "needs_configuration"
		result.Message = "Set a GitLab project path in group/project format."
		return result
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://gitlab.com/api/v4/projects/"+url.PathEscape(repository), nil)
	if err != nil {
		result.Status = "error"
		result.Message = "Could not create GitLab metadata request."
		return result
	}
	req.Header.Set("User-Agent", "EnvironmentOS/1.0")
	if token := os.Getenv("GITLAB_TOKEN"); token != "" {
		req.Header.Set("PRIVATE-TOKEN", token)
	}
	client := &http.Client{Timeout: 7 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		result.Status = "error"
		result.Message = security.Redact(err.Error())
		return result
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		result.Status = "error"
		result.Message = fmt.Sprintf("GitLab returned HTTP %d; verify project visibility and token permissions.", resp.StatusCode)
		return result
	}
	var data struct {
		Path   string `json:"path_with_namespace"`
		Branch string `json:"default_branch"`
		URL    string `json:"web_url"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(nil, resp.Body, 1<<20)).Decode(&data); err != nil {
		result.Status = "error"
		result.Message = "GitLab returned an unreadable project response."
		return result
	}
	result.Status = "ok"
	result.Message = "GitLab project metadata retrieved (read-only)."
	result.Details = map[string]any{"project": data.Path, "defaultBranch": data.Branch, "url": data.URL}
	return result
}

func checkBitbucket(ctx context.Context, result Result, repository string) Result {
	parts := strings.Split(repository, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" || !repositoryNameRE.MatchString(repository) {
		result.Status = "needs_configuration"
		result.Message = "Set a Bitbucket repository in workspace/repository format."
		return result
	}
	endpoint := "https://api.bitbucket.org/2.0/repositories/" + url.PathEscape(parts[0]) + "/" + url.PathEscape(parts[1])
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		result.Status = "error"
		result.Message = "Could not create Bitbucket metadata request."
		return result
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "EnvironmentOS/1.0")
	if token := os.Getenv("BITBUCKET_TOKEN"); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	client := &http.Client{Timeout: 7 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		result.Status = "error"
		result.Message = security.Redact(err.Error())
		return result
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		result.Status = "error"
		result.Message = fmt.Sprintf("Bitbucket returned HTTP %d; verify workspace, repository visibility and token permissions.", resp.StatusCode)
		return result
	}
	var data struct {
		FullName   string `json:"full_name"`
		MainBranch struct {
			Name string `json:"name"`
		} `json:"mainbranch"`
		Links struct {
			HTML struct {
				Href string `json:"href"`
			} `json:"html"`
		} `json:"links"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(nil, resp.Body, 1<<20)).Decode(&data); err != nil {
		result.Status = "error"
		result.Message = "Bitbucket returned an unreadable repository response."
		return result
	}
	result.Status = "ok"
	result.Message = "Bitbucket repository metadata retrieved (read-only)."
	result.Details = map[string]any{"repository": data.FullName, "defaultBranch": data.MainBranch.Name, "url": data.Links.HTML.Href}
	return result
}

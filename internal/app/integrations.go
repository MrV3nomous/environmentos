package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"regexp"
	"time"

	ext "github.com/MrV3nomous/environment-os/internal/integrations"
)

func (e *Engine) AddIntegration(projectID, provider, displayName string, config map[string]string) (Integration, error) {
	p, err := e.Project(projectID)
	if err != nil {
		return Integration{}, err
	}
	switch provider {
	case "github", "gitlab", "bitbucket", "postgres", "mysql", "redis", "docker", "kubernetes", "terraform", "supabase", "firebase", "aws", "cloudflare", "vercel", "netlify":
	default:
		return Integration{}, fmt.Errorf("unsupported provider %q; supported: github, gitlab, bitbucket, postgres, mysql, redis, docker, kubernetes, terraform, supabase, firebase, aws, cloudflare, vercel, netlify", provider)
	}
	if displayName == "" {
		displayName = provider
	}
	if config == nil {
		config = map[string]string{}
	}
	// Credentials are deliberately not accepted in integration config. Providers
	// use environment variables or their native CLI authentication instead.
	repoProvider := provider == "github" || provider == "gitlab" || provider == "bitbucket"
	for key := range config {
		if key != "repo" || !repoProvider {
			return Integration{}, fmt.Errorf("unsupported integration setting %q; credentials must remain in the OS credential store or provider environment", key)
		}
	}
	if (provider == "github" || provider == "gitlab" || provider == "bitbucket") && config["repo"] != "" && !regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`).MatchString(config["repo"]) {
		return Integration{}, fmt.Errorf("GitHub repository must be in owner/name format")
	}
	b, _ := json.Marshal(config)
	v := Integration{ID: id(), Provider: provider, DisplayName: displayName, Config: config, Enabled: true}
	_, err = e.db.Exec(`INSERT INTO integrations(id,project_id,provider,display_name,config_json,enabled) VALUES(?,?,?,?,?,1) ON CONFLICT(project_id,provider,display_name) DO UPDATE SET config_json=excluded.config_json,enabled=1`, v.ID, projectID, provider, displayName, string(b))
	if err != nil {
		return v, err
	}
	if err = e.db.QueryRow(`SELECT id FROM integrations WHERE project_id=? AND provider=? AND display_name=?`, projectID, provider, displayName).Scan(&v.ID); err != nil {
		return v, err
	}
	_ = e.recordEvent(p.ID, "integration.connected", "Integration configured", map[string]any{"provider": provider, "displayName": displayName}, "human", "")
	return v, nil
}
func (e *Engine) Integrations(projectID string) ([]Integration, error) {
	rows, err := e.db.Query(`SELECT id,provider,display_name,config_json,enabled,last_checked_at,COALESCE(last_status,''),COALESCE(last_message,'') FROM integrations WHERE project_id=? ORDER BY provider`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Integration
	for rows.Next() {
		var v Integration
		var raw string
		var enabled int
		var checked sql.NullString
		if err := rows.Scan(&v.ID, &v.Provider, &v.DisplayName, &raw, &enabled, &checked, &v.LastStatus, &v.LastMessage); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(raw), &v.Config)
		v.Enabled = enabled == 1
		v.LastCheckedAt = parseTime(checked)
		out = append(out, v)
	}
	return out, rows.Err()
}
func (e *Engine) CheckIntegration(
	ctx context.Context,
	projectID string,
	provider string,
) (IntegrationResult, error) {
	p, err := e.Project(projectID)
	if err != nil {
		return IntegrationResult{}, err
	}

	items, err := e.Integrations(projectID)
	if err != nil {
		return IntegrationResult{}, err
	}

	for _, item := range items {
		if item.Provider != provider || !item.Enabled {
			continue
		}

		result := ext.Check(ctx, item.Provider, p.RootPath, item.Config)

		checked := IntegrationResult{
			Provider:  result.Provider,
			Status:    result.Status,
			Message:   result.Message,
			CheckedAt: result.CheckedAt,
			Details:   result.Details,
		}

		_, updateErr := e.db.Exec(
			`UPDATE integrations
             SET last_checked_at=?, last_status=?, last_message=?
             WHERE id=?`,
			result.CheckedAt.UTC().Format(time.RFC3339Nano),
			result.Status,
			result.Message,
			item.ID,
		)
		if updateErr != nil {
			return checked, updateErr
		}

		_ = e.recordEvent(
			projectID,
			"integration.checked",
			"Integration checked",
			map[string]any{
				"provider": result.Provider,
				"status":   result.Status,
				"message":  result.Message,
			},
			"verified",
			"",
		)

		return checked, nil
	}

	return IntegrationResult{}, fmt.Errorf(
		"integration %q is not configured for this project",
		provider,
	)
}
func (e *Engine) CheckIntegrations(ctx context.Context, projectID string) ([]IntegrationResult, error) {
	p, err := e.Project(projectID)
	if err != nil {
		return nil, err
	}
	items, err := e.Integrations(projectID)
	if err != nil {
		return nil, err
	}
	var out []IntegrationResult
	for _, item := range items {
		if !item.Enabled {
			continue
		}
		res := ext.Check(ctx, item.Provider, p.RootPath, item.Config)
		out = append(out, IntegrationResult{Provider: res.Provider, Status: res.Status, Message: res.Message, CheckedAt: res.CheckedAt, Details: res.Details})
		_, _ = e.db.Exec(`UPDATE integrations SET last_checked_at=?,last_status=?,last_message=? WHERE id=?`, time.Now().UTC().Format(time.RFC3339Nano), res.Status, res.Message, item.ID)
		_ = e.recordEvent(projectID, "integration.checked", "Integration checked", map[string]any{"provider": res.Provider, "status": res.Status, "message": res.Message}, "verified", "")
	}
	return out, nil
}

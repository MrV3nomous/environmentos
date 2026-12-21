package app

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// DetectedService is non-secret evidence that a project appears to use a provider.
// It does not mean the provider is authenticated or connected.
type DetectedService struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Evidence string `json:"evidence"`
}

func detectProjectServices(root string) []DetectedService {
	if root == "" {
		return nil
	}

	found := make(map[string]DetectedService)
	add := func(id, name, category, evidence string) {
		if _, exists := found[id]; !exists {
			found[id] = DetectedService{ID: id, Name: name, Category: category, Evidence: evidence}
		}
	}
	exists := func(relative string) bool {
		info, err := os.Stat(filepath.Join(root, relative))
		return err == nil && (info.Mode().IsRegular() || info.IsDir())
	}

	// Git remotes are inspected only for the hosting domain. Remote URLs are never returned.
	if data, err := os.ReadFile(filepath.Join(root, ".git", "config")); err == nil && len(data) <= 256*1024 {
		remoteConfig := strings.ToLower(string(data))
		if strings.Contains(remoteConfig, "github.com") {
			add("github", "GitHub", "Source control", ".git/config contains a GitHub remote")
		}
		if strings.Contains(remoteConfig, "gitlab.com") {
			add("gitlab", "GitLab", "Source control", ".git/config contains a GitLab remote")
		}
		if strings.Contains(remoteConfig, "bitbucket.org") {
			add("bitbucket", "Bitbucket", "Source control", ".git/config contains a Bitbucket remote")
		}
	}

	if exists(filepath.Join("supabase", "config.toml")) {
		add("supabase", "Supabase", "Backend platforms", "supabase/config.toml")
	}
	if exists("Dockerfile") || exists("docker-compose.yml") || exists("docker-compose.yaml") || exists("compose.yml") || exists("compose.yaml") {
		add("docker", "Docker", "Containers", "Dockerfile or Compose manifest")
	}
	if exists("vercel.json") {
		add("vercel", "Vercel", "Deployment", "vercel.json")
	}
	if exists("netlify.toml") {
		add("netlify", "Netlify", "Deployment", "netlify.toml")
	}
	if exists("firebase.json") || exists(filepath.Join(".firebaserc")) {
		add("firebase", "Firebase", "Backend platforms", "Firebase project configuration")
	}
	if exists("wrangler.toml") || exists("wrangler.json") || exists("wrangler.jsonc") {
		add("cloudflare", "Cloudflare", "Cloud", "Wrangler configuration")
	}
	if exists("cdk.json") || exists("samconfig.toml") || exists(filepath.Join(".aws-sam", "build")) {
		add("aws", "AWS", "Cloud", "AWS CDK or SAM project configuration")
	}
	if exists("kustomization.yaml") || exists("kustomization.yml") || exists("Chart.yaml") || exists("k8s") || exists("kubernetes") {
		add("kubernetes", "Kubernetes", "Infrastructure", "Kubernetes or Helm manifest")
	}

	// Only inspect bounded Compose manifests for service image names. Their contents,
	// including environment values, are never returned or persisted.
	composeFiles := []string{"docker-compose.yml", "docker-compose.yaml", "compose.yml", "compose.yaml"}
	for _, relative := range composeFiles {
		data, err := os.ReadFile(filepath.Join(root, relative))
		if err != nil || len(data) > 1024*1024 {
			continue
		}
		content := strings.ToLower(string(data))
		if strings.Contains(content, "postgres") || strings.Contains(content, "postgis") {
			add("postgres", "PostgreSQL", "Databases", relative+" references a PostgreSQL image or service")
		}
		if strings.Contains(content, "mysql") || strings.Contains(content, "mariadb") {
			add("mysql", "MySQL", "Databases", relative+" references a MySQL-compatible image or service")
		}
		if strings.Contains(content, "mongo") {
			add("mongodb", "MongoDB", "Databases", relative+" references a MongoDB image or service")
		}
		if strings.Contains(content, "redis") {
			add("redis", "Redis", "Databases", relative+" references a Redis image or service")
		}
	}

	// Terraform detection is bounded to top-level files; it never traverses vendor/cache trees.
	if entries, err := os.ReadDir(root); err == nil {
		for _, entry := range entries {
			if !entry.IsDir() && strings.EqualFold(filepath.Ext(entry.Name()), ".tf") {
				add("terraform", "Terraform", "Infrastructure", entry.Name())
				break
			}
		}
	}

	out := make([]DetectedService, 0, len(found))
	for _, service := range found {
		out = append(out, service)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Category != out[j].Category {
			return out[i].Category < out[j].Category
		}
		return out[i].Name < out[j].Name
	})
	return out
}

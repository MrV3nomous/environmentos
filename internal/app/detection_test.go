package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetectProjectServicesUsesProjectEvidenceWithoutReturningSecrets(t *testing.T) {
	root := t.TempDir()
	write := func(relative, content string) {
		t.Helper()
		path := filepath.Join(root, relative)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	write(filepath.Join(".git", "config"), "[remote \"origin\"]\n url = https://github.com/example/project.git\n")
	write("compose.yaml", "services:\n  db:\n    image: postgres:16\n  cache:\n    image: redis:7\n    environment:\n      REDIS_PASSWORD: do-not-return-this\n")
	write(filepath.Join("supabase", "config.toml"), "project_id = \"test\"\n")
	write("main.tf", "terraform {}\n")

	services := detectProjectServices(root)
	seen := map[string]DetectedService{}
	for _, service := range services {
		seen[service.ID] = service
	}
	for _, id := range []string{"github", "docker", "postgres", "redis", "supabase", "terraform"} {
		if _, ok := seen[id]; !ok {
			t.Errorf("expected detected service %q; got %#v", id, services)
		}
	}
	for _, service := range services {
		if service.Evidence == "do-not-return-this" {
			t.Fatal("secret-like compose value leaked into project evidence")
		}
	}
}

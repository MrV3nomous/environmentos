package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDiscoverProjectProfileReadsSupportedManifests(t *testing.T) {
	root := t.TempDir()

	files := map[string]string{
		"package.json":     `{"name":"sample","version":"1.2.3","description":"Sample project","dependencies":{"fastify":"^5.0.0"},"devDependencies":{"vite":"^8.0.0"}}`,
		"go.mod":           "module example.com/sample\n\ngo 1.23\n\nrequire (\n example.com/library v1.2.0\n example.com/indirect v0.4.0 // indirect\n)\n",
		"requirements.txt": "requests>=2.0\npydantic==2.0\n",
	}

	for relative, content := range files {
		path := filepath.Join(root, relative)
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatalf("write %s: %v", relative, err)
		}
	}

	profile := discoverProjectProfile(root, "sample")

	if profile.ManifestCount != 3 {
		t.Fatalf("expected 3 manifests, got %d", profile.ManifestCount)
	}

	if profile.DependencyCount != 6 {
		t.Fatalf("expected 6 dependencies, got %d", profile.DependencyCount)
	}

	if profile.Version != "1.2.3" {
		t.Fatalf("expected npm version 1.2.3, got %q", profile.Version)
	}

	names := make(map[string]bool)
	for _, dependency := range profile.Dependencies {
		names[dependency.Name] = true
	}

	for _, name := range []string{
		"fastify", "vite", "example.com/library",
		"example.com/indirect", "requests", "pydantic",
	} {
		if !names[name] {
			t.Errorf("dependency %q was not discovered", name)
		}
	}
}

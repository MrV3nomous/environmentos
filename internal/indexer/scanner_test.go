package indexer

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanExtractsSymbolsAndRelativeImports(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "src", "auth.ts"), []byte("export function validateToken(token: string) { return Boolean(token) }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "src", "route.ts"), []byte("import { validateToken } from './auth'\nexport function route() { return validateToken('x') }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".env"), []byte("TOKEN=secret-token-value"), 0o600); err != nil {
		t.Fatal(err)
	}
	r, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Files) != 2 {
		t.Fatalf("expected 2 indexed files, got %d", len(r.Files))
	}
	known := map[string]bool{}
	for _, f := range r.Files {
		known[f.Record.Path] = true
	}
	if target := ResolveImport("src/route.ts", "./auth", known); target != "src/auth.ts" {
		t.Fatalf("resolved to %q", target)
	}
	found := false
	for _, f := range r.Files {
		for _, s := range f.Symbols {
			if s.Name == "validateToken" {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("expected validateToken symbol")
	}
}

func TestScanOneRejectsPathTraversal(t *testing.T) {
	root := t.TempDir()
	if _, _, err := ScanOne(root, "../outside.go"); err == nil {
		t.Fatal("expected traversal to be rejected")
	}
}

func TestModuleImportTarget(t *testing.T) {
	known := map[string]bool{"internal/core/engine.go": true, "internal/core/models.go": true, "cmd/tool/main.go": true}
	if got := ModuleImportTarget("github.com/example/app", "github.com/example/app/internal/core", known); got != "internal/core/engine.go" {
		t.Fatalf("expected package target, got %q", got)
	}
	if got := ModuleImportTarget("github.com/example/app", "github.com/other/pkg", known); got != "" {
		t.Fatalf("expected external package to remain unresolved, got %q", got)
	}
}

func TestScanOneHonoursIgnoreRules(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte("*.secret\n!sample.secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "hidden.secret"), []byte("private"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "sample.secret"), []byte("example"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := ScanOne(root, "hidden.secret"); err != nil || ok {
		t.Fatalf("ignored file was indexed: ok=%v err=%v", ok, err)
	}
	if _, ok, err := ScanOne(root, "sample.secret"); err != nil || ok {
		t.Fatalf("unrecognized extension should remain skipped: ok=%v err=%v", ok, err)
	}
}

func TestSafeProjectPathRejectsSymlinkTraversal(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	secret := filepath.Join(outside, "source.go")
	if err := os.WriteFile(secret, []byte("package secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "linked")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlink creation unavailable: %v", err)
	}
	if _, ok, err := ScanOne(root, "linked/source.go"); err != nil || ok {
		t.Fatalf("expected symlink source to be skipped, ok=%v err=%v", ok, err)
	}
	if _, err := ReadProjectFile(root, "linked/source.go"); err == nil {
		t.Fatal("expected source read through symlink to be rejected")
	}
}

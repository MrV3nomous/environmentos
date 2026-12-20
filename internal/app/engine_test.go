package app

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}
func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Skipf("Git not available or cannot initialize test repository: %v: %s", err, out)
	}
	return strings.TrimSpace(string(out))
}
func TestProjectLifecycleContextMemoryImpactReplay(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "go.mod"), "module sample\n\ngo 1.23\n")
	write(t, filepath.Join(root, "auth.go"), "package sample\n\nfunc ValidateToken(token string) bool { return token != \"\" }\n")
	write(t, filepath.Join(root, "auth_test.go"), "package sample\n\nfunc TestValidateToken() {}\n")
	git(t, root, "init")
	git(t, root, "config", "user.email", "test@example.invalid")
	git(t, root, "config", "user.name", "Environment OS Test")
	git(t, root, "add", ".")
	git(t, root, "commit", "-m", "initial project")
	e, err := Open(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	p, err := e.AddProject(root)
	if err != nil {
		t.Fatal(err)
	}
	scan, err := e.ScanProject(context.Background(), p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if scan["indexedFiles"].(int) != 3 {
		t.Fatalf("unexpected scan result: %#v", scan)
	}
	hits, err := e.Search(p.ID, "ValidateToken", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) == 0 {
		t.Fatal("expected search hit")
	}
	ctx, err := e.BuildContext(p.ID, "change token validation", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(ctx.Items) == 0 {
		t.Fatal("expected context items")
	}
	m, err := e.AddMemory(p.ID, "Token invariant", "Tokens are validated before protected routes execute.", "constraint", "human", "test", "auth.go", 0.95)
	if err != nil {
		t.Fatal(err)
	}
	if m.Trust != "human" {
		t.Fatalf("unexpected trust: %s", m.Trust)
	}
	commit := git(t, root, "rev-parse", "HEAD")
	write(t, filepath.Join(root, "auth.go"), "package sample\n\nfunc ValidateToken(token string) bool { return len(token) > 3 }\n")
	rep, err := e.Impact(p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.ChangedFiles) == 0 {
		t.Fatal("expected changed files")
	}
	if err := e.ReindexPath(p.ID, "auth.go"); err != nil {
		t.Fatal(err)
	}
	events, err := e.Timeline(p.ID, 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) == 0 {
		t.Fatal("expected timeline events")
	}
	replay, err := e.Replay(p.ID, commit)
	if err != nil {
		t.Fatal(err)
	}
	if replay.Revision != commit {
		t.Fatalf("wrong replay revision: %s", replay.Revision)
	}
	if len(replay.Files) == 0 {
		t.Fatal("expected replay to include redacted historical source files from the selected commit")
	}
	memories, err := e.SearchMemories(p.ID, "token validation", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(memories) == 0 {
		t.Fatal("expected memory retrieval")
	}
}
func TestProjectRegistrationPersists(t *testing.T) {
	root := t.TempDir()
	db := filepath.Join(t.TempDir(), "state.db")
	e, err := Open(db)
	if err != nil {
		t.Fatal(err)
	}
	p, err := e.AddProject(root)
	if err != nil {
		t.Fatal(err)
	}
	if err = e.Close(); err != nil {
		t.Fatal(err)
	}
	e2, err := Open(db)
	if err != nil {
		t.Fatal(err)
	}
	defer e2.Close()
	got, err := e2.Project(p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.RootPath != p.RootPath {
		t.Fatalf("project path did not persist: %+v", got)
	}
}
func TestSensitiveSourceDoesNotEnterSearchIndex(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, ".env"), "OPENAI_API_KEY=sk-private-secret-value")
	write(t, filepath.Join(root, "main.go"), "package main\n// API_KEY=\"ghp_abcdefghijklmnopqrstuvwxyz012345\"\nfunc main() {}\n")
	e, err := Open(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	p, err := e.AddProject(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = e.ScanProject(context.Background(), p.ID); err != nil {
		t.Fatal(err)
	}
	hits, err := e.Search(p.ID, "private-secret-value", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) > 0 {
		t.Fatalf("secret file was searchable: %+v", hits)
	}
	hits, err = e.Search(p.ID, "REDACTED", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) == 0 {
		t.Fatal("expected redacted source to be searchable")
	}
}

func TestIncrementalIndexUpdatesImportsSymbolsAndTerms(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "package.json"), `{"name":"incremental-test"}`)
	write(t, filepath.Join(root, "src", "client.ts"), "import { buildWidget } from './widget'\nexport function renderPage(){ return buildWidget() }\n")
	e, err := Open(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	p, err := e.AddProject(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = e.ScanProject(context.Background(), p.ID); err != nil {
		t.Fatal(err)
	}
	if edges, err := e.Edges(p.ID); err != nil || len(edges) != 0 {
		t.Fatalf("expected unresolved import before target appears, edges=%+v err=%v", edges, err)
	}
	write(t, filepath.Join(root, "src", "widget.ts"), "export function buildWidget(){ return 'old' }\n")
	if err := e.ReindexPath(p.ID, "src/widget.ts"); err != nil {
		t.Fatal(err)
	}
	edges, err := e.Edges(p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(edges) != 1 || edges[0].SourcePath != "src/client.ts" || edges[0].TargetPath != "src/widget.ts" {
		t.Fatalf("new target did not resolve persisted import: %+v", edges)
	}
	write(t, filepath.Join(root, "src", "widget.ts"), "export function createPanel(){ return 'new' }\n")
	if err := e.ReindexPath(p.ID, "src/widget.ts"); err != nil {
		t.Fatal(err)
	}
	symbols, err := e.Symbols(p.ID, 100)
	if err != nil {
		t.Fatal(err)
	}
	foundNew, foundOld := false, false
	for _, symbol := range symbols {
		foundNew = foundNew || symbol.Name == "createPanel"
		foundOld = foundOld || symbol.Name == "buildWidget" && symbol.FilePath == "src/widget.ts"
	}
	if !foundNew || foundOld {
		t.Fatalf("symbol index was not replaced atomically: %+v", symbols)
	}
	hits, err := e.Search(p.ID, "createPanel", 10)
	if err != nil || len(hits) == 0 || hits[0].Path != "src/widget.ts" {
		t.Fatalf("incremental term index did not find new symbol: hits=%+v err=%v", hits, err)
	}
	if err := os.Remove(filepath.Join(root, "src", "widget.ts")); err != nil {
		t.Fatal(err)
	}
	if err := e.ReindexPath(p.ID, "src/widget.ts"); err != nil {
		t.Fatal(err)
	}
	edges, err = e.Edges(p.ID)
	if err != nil || len(edges) != 0 {
		t.Fatalf("deleted target left a stale import edge: %+v err=%v", edges, err)
	}
}

func TestSanitizeEventValuePreservesValidJSONAndRedactsSensitiveFields(t *testing.T) {
	clean := sanitizeEventValue(map[string]any{
		"query":        "connect with API_KEY=abcdefghijk12345",
		"access_token": "very-secret-token-value",
		"nested":       []any{map[string]any{"authorization": "Bearer abcdefghijklmnopqrstuvwxyz"}},
		"approxTokens": 7341,
		"fileCount":    3,
	})
	b, err := json.Marshal(clean)
	if err != nil {
		t.Fatalf("sanitized event must remain valid JSON: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(b, &decoded); err != nil {
		t.Fatalf("sanitized event JSON did not round-trip: %v", err)
	}
	if decoded["access_token"] != "[REDACTED]" {
		t.Fatalf("sensitive event key was not redacted: %s", b)
	}
	if !strings.Contains(decoded["query"].(string), "[REDACTED]") {
		t.Fatalf("secret in event text was not redacted: %s", b)
	}
	if decoded["approxTokens"] != float64(7341) {
		t.Fatalf("non-sensitive token metric was unexpectedly changed: %s", b)
	}
	if decoded["fileCount"] != float64(3) {
		t.Fatalf("non-sensitive event data unexpectedly changed: %s", b)
	}
}

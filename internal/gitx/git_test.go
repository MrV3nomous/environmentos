package gitx

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitTestRun(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Skipf("Git is unavailable for this test: %v: %s", err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestCommitReplayIncludesRootCommitAndFileContents(t *testing.T) {
	root := t.TempDir()
	gitTestRun(t, root, "init")
	gitTestRun(t, root, "config", "user.name", "Environment OS Test")
	gitTestRun(t, root, "config", "user.email", "test@example.invalid")
	if err := os.WriteFile(filepath.Join(root, "main.go"), []byte("package main\nfunc main() {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	gitTestRun(t, root, "add", ".")
	gitTestRun(t, root, "commit", "-m", "initial")
	revision := gitTestRun(t, root, "rev-parse", "HEAD")
	if err := ValidateRevision(root, revision); err != nil {
		t.Fatalf("valid revision was rejected: %v", err)
	}
	commit, changed, err := CommitInfo(root, revision)
	if err != nil {
		t.Fatal(err)
	}
	if commit.Revision != revision || len(changed) != 1 || changed[0] != "main.go" {
		t.Fatalf("root commit files were not included: commit=%+v changed=%v", commit, changed)
	}
	size, err := ShowFileSize(root, revision, "main.go")
	if err != nil || size == 0 {
		t.Fatalf("unexpected blob size %d, err=%v", size, err)
	}
	body, err := ShowFile(root, revision, "main.go")
	if err != nil || !strings.Contains(string(body), "func main") {
		t.Fatalf("historical file content was not returned: %q err=%v", body, err)
	}
}

func TestValidateRevisionRejectsOptionInjection(t *testing.T) {
	if err := ValidateRevision(t.TempDir(), "--help"); err == nil {
		t.Fatal("expected option-like revision to be rejected")
	}
}

package gitx

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/MrV3nomous/environment-os/internal/domain"
	"github.com/MrV3nomous/environment-os/internal/process"
)

func run(root string, args ...string) ([]byte, error) {
	cmd := process.Command("git", args...)
	cmd.Dir = root
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if stderr.Len() > 0 {
			return out, fmt.Errorf("git %s: %s", strings.Join(args, " "), strings.TrimSpace(stderr.String()))
		}
		return out, err
	}
	return out, nil
}
func State(root string) (domain.GitState, error) {
	var s domain.GitState
	b, err := run(root, "rev-parse", "--show-toplevel")
	if err != nil {
		return s, fmt.Errorf("not a Git repository: %w", err)
	}
	b, err = run(root, "branch", "--show-current")
	if err != nil {
		return s, err
	}
	s.Branch = strings.TrimSpace(string(b))
	if s.Branch == "" {
		s.Branch = "(detached)"
	}
	b, err = run(root, "rev-parse", "HEAD")
	if err != nil {
		return s, err
	}
	s.Revision = strings.TrimSpace(string(b))
	b, err = run(root, "status", "--porcelain=v1", "--untracked-files=all")
	if err != nil {
		return s, err
	}
	s.Dirty = len(bytes.TrimSpace(b)) > 0
	if err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			line = strings.TrimSpace(line)
			if len(line) > 3 {
				s.Changed = append(s.Changed, strings.TrimSpace(line[3:]))
			}
		}
	}
	return s, nil
}
func ChangedFiles(root string) ([]string, error) {
	b, err := run(root, "status", "--porcelain=v1", "--untracked-files=all")
	if err != nil {
		return nil, err
	}
	var out []string
	for _, line := range strings.Split(string(b), "\n") {
		if len(line) > 3 {
			p := strings.TrimSpace(line[3:])
			if i := strings.LastIndex(p, " -> "); i >= 0 {
				p = p[i+4:]
			}
			out = append(out, filepath.ToSlash(p))
		}
	}
	return out, nil
}
func Log(root string, limit int) ([]GitCommit, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	// Git's unit-separator is used to avoid ambiguity with subjects containing spaces.
	b, err := run(root, "log", fmt.Sprintf("-%d", limit), "--format=%H%x1f%ct%x1f%s")
	if err != nil {
		return nil, err
	}
	var out []GitCommit
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		parts := strings.SplitN(line, "\x1f", 3)
		if len(parts) != 3 {
			continue
		}
		var ts int64
		fmt.Sscanf(parts[1], "%d", &ts)
		out = append(out, GitCommit{Revision: parts[0], At: time.Unix(ts, 0).UTC(), Subject: parts[2]})
	}
	return out, nil
}

type GitCommit struct {
	Revision string
	At       time.Time
	Subject  string
}

func ShowFile(root, revision, path string) ([]byte, error) {
	return run(root, "show", "--end-of-options", revision+":"+filepath.ToSlash(path))
}
func ShowFileSize(root, revision, path string) (int64, error) {
	b, err := run(root, "cat-file", "-s", "--end-of-options", revision+":"+filepath.ToSlash(path))
	if err != nil {
		return 0, err
	}
	n, err := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse Git blob size: %w", err)
	}
	return n, nil
}
func CommitInfo(root, revision string) (GitCommit, []string, error) {
	b, err := run(root, "show", "-s", "--format=%H%x1f%ct%x1f%s", "--end-of-options", revision)
	if err != nil {
		return GitCommit{}, nil, err
	}
	p := strings.SplitN(strings.TrimSpace(string(b)), "\x1f", 3)
	if len(p) != 3 {
		return GitCommit{}, nil, fmt.Errorf("unexpected commit response")
	}
	var ts int64
	fmt.Sscanf(p[1], "%d", &ts)
	files, err := run(root, "diff-tree", "--root", "--no-commit-id", "--name-only", "-r", "--end-of-options", revision)
	if err != nil {
		return GitCommit{}, nil, err
	}
	var names []string
	for _, v := range strings.Split(strings.TrimSpace(string(files)), "\n") {
		if v != "" {
			names = append(names, filepath.ToSlash(v))
		}
	}
	return GitCommit{Revision: p[0], At: time.Unix(ts, 0).UTC(), Subject: p[2]}, names, nil
}
func ValidateRevision(root, revision string) error {
	revision = strings.TrimSpace(revision)
	if revision == "" || len(revision) > 200 || strings.HasPrefix(revision, "-") || strings.ContainsAny(revision, "\x00\r\n") {
		return fmt.Errorf("invalid Git revision")
	}
	_, err := run(root, "cat-file", "-e", "--end-of-options", revision+"^{commit}")
	return err
}

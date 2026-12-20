package app

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/MrV3nomous/environment-os/internal/gitx"
	"github.com/MrV3nomous/environment-os/internal/security"
)

func (e *Engine) Timeline(projectID string, limit int) ([]Event, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := e.db.Query(`SELECT id,event_type,title,details_json,trust,COALESCE(revision,''),occurred_at FROM events WHERE project_id=? ORDER BY occurred_at DESC LIMIT ?`, projectID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Event
	for rows.Next() {
		var v Event
		var raw, at string
		if err := rows.Scan(&v.ID, &v.Type, &v.Title, &raw, &v.Trust, &v.Revision, &at); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(raw), &v.Details)
		v.OccurredAt, _ = time.Parse(time.RFC3339Nano, at)
		out = append(out, v)
	}
	return out, rows.Err()
}
func (e *Engine) Impact(projectID string) (ImpactReport, error) {
	p, err := e.Project(projectID)
	if err != nil {
		return ImpactReport{}, err
	}
	state, gitErr := gitx.State(p.RootPath)
	if gitErr != nil {
		return ImpactReport{}, gitErr
	}
	changed, err := gitx.ChangedFiles(p.RootPath)
	if err != nil {
		return ImpactReport{}, err
	}
	rep := ImpactReport{Project: p, GeneratedAt: time.Now().UTC(), Git: state, ChangedFiles: changed, Trust: "inferred"}
	targets := map[string]bool{}
	for _, c := range changed {
		targets[filepath.ToSlash(c)] = true
	}
	edges, err := e.Edges(projectID)
	if err != nil {
		return rep, err
	}
	for _, edge := range edges {
		if targets[edge.TargetPath] {
			rep.Dependants = append(rep.Dependants, edge)
		}
	}
	rows, err := e.db.Query(`SELECT path FROM files WHERE project_id=?`, projectID)
	if err != nil {
		return rep, err
	}
	defer rows.Close()
	tests := map[string]bool{}
	for rows.Next() {
		var path string
		if err := rows.Scan(&path); err != nil {
			return rep, err
		}
		low := strings.ToLower(path)
		if strings.Contains(low, "test") || strings.Contains(low, "spec") || strings.HasSuffix(low, "_test.go") {
			for _, c := range changed {
				base := strings.TrimSuffix(filepath.Base(c), filepath.Ext(c))
				if base != "" && strings.Contains(low, strings.ToLower(base)) {
					tests[path] = true
				}
			}
		}
	}
	for t := range tests {
		rep.SuggestedTests = append(rep.SuggestedTests, t)
	}
	sortStrings(rep.SuggestedTests)
	for _, c := range changed {
		m, _ := e.SearchMemories(projectID, c, 3)
		for _, v := range m {
			rep.RelevantMemories = appendUniqueMemory(rep.RelevantMemories, v)
		}
	}
	if len(changed) == 0 {
		rep.Findings = append(rep.Findings, "Working tree has no changes.")
	} else {
		rep.Findings = append(rep.Findings, fmt.Sprintf("%d changed paths found in the working tree.", len(changed)))
		if len(rep.Dependants) > 0 {
			rep.Findings = append(rep.Findings, fmt.Sprintf("%d recorded import relationships point to changed files.", len(rep.Dependants)))
		}
		rep.Findings = append(rep.Findings, "Impact results are heuristic; review the affected paths and run tests before merging.")
	}
	_ = e.recordEvent(projectID, "change.impact", "Change impact analysed", map[string]any{"changedFiles": len(changed), "dependants": len(rep.Dependants), "suggestedTests": len(rep.SuggestedTests)}, "inferred", state.Revision)
	return rep, nil
}
func sortStrings(a []string) {
	for i := 1; i < len(a); i++ {
		for j := i; j > 0 && a[j] < a[j-1]; j-- {
			a[j], a[j-1] = a[j-1], a[j]
		}
	}
}
func appendUniqueMemory(items []Memory, v Memory) []Memory {
	for _, i := range items {
		if i.ID == v.ID {
			return items
		}
	}
	return append(items, v)
}
func (e *Engine) timelineBefore(projectID string, at time.Time, limit int) ([]Event, error) {
	if limit <= 0 || limit > 1000 {
		limit = 500
	}
	rows, err := e.db.Query(`SELECT id,event_type,title,details_json,trust,COALESCE(revision,''),occurred_at FROM events WHERE project_id=? AND occurred_at<=? ORDER BY occurred_at DESC LIMIT ?`, projectID, at.UTC().Format(time.RFC3339Nano), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Event
	for rows.Next() {
		var v Event
		var raw, occurred string
		if err := rows.Scan(&v.ID, &v.Type, &v.Title, &raw, &v.Trust, &v.Revision, &occurred); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(raw), &v.Details)
		v.OccurredAt, _ = time.Parse(time.RFC3339Nano, occurred)
		out = append(out, v)
	}
	return out, rows.Err()
}

func (e *Engine) Replay(projectID, revision string) (ReplayResult, error) {
	p, err := e.Project(projectID)
	if err != nil {
		return ReplayResult{}, err
	}
	if err = gitx.ValidateRevision(p.RootPath, revision); err != nil {
		return ReplayResult{}, fmt.Errorf("revision not found: %w", err)
	}
	commit, changed, err := gitx.CommitInfo(p.RootPath, revision)
	if err != nil {
		return ReplayResult{}, err
	}
	events, err := e.timelineBefore(projectID, commit.At, 500)
	if err != nil {
		return ReplayResult{}, err
	}
	// Include a bounded, redacted sample of tracked files changed by this commit.
	// This is a useful historical source view without pretending to materialise
	// an entire checkout or restore external runtime state.
	var replayFiles []ReplayFile
	for _, filePath := range changed {
		if len(replayFiles) >= 20 || security.IsSensitivePath(filePath) || filepath.IsAbs(filePath) || strings.HasPrefix(filepath.ToSlash(filePath), "../") {
			continue
		}
		size, sizeErr := gitx.ShowFileSize(p.RootPath, commit.Revision, filePath)
		if sizeErr != nil || size > 1_500_000 {
			continue
		}
		raw, readErr := gitx.ShowFile(p.RootPath, commit.Revision, filePath)
		if readErr != nil || !utf8.Valid(raw) || strings.ContainsRune(string(raw), 0) {
			continue
		}
		content := security.Redact(string(raw))
		if strings.Count(content, "[REDACTED]") > 12 {
			continue
		}
		hash := sha256.Sum256(raw)
		replayFiles = append(replayFiles, ReplayFile{Path: filepath.ToSlash(filePath), ContentHash: fmt.Sprintf("%x", hash), SizeBytes: int64(len(raw)), Content: truncate(content, 12000)})
	}
	mem, err := e.Memories(projectID, 100)
	if err != nil {
		return ReplayResult{}, err
	}
	filtered := []Memory{}
	for _, m := range mem {
		// Memory is currently versioned at the record level, not as a full edit log.
		// Exclude entries changed after the target commit rather than projecting
		// their newer content into an older project view.
		if !m.UpdatedAt.IsZero() && !m.UpdatedAt.After(commit.At) {
			filtered = append(filtered, m)
		}
	}
	out := ReplayResult{Project: p, Revision: commit.Revision, CommitTime: commit.At, Subject: security.Redact(commit.Subject), ChangedFiles: changed, Files: replayFiles, RecordedEvents: events, Memories: filtered, Limitations: []string{"Includes up to 20 redacted, text-based files changed by this commit; it is not a full historical checkout.", "Reconstructs Git revision metadata and Environment OS events recorded at or before the commit timestamp.", "Does not restore external services, databases, containers, secrets, or uncaptured runtime state.", "Uncommitted work and files omitted by Git are not part of this historical view."}}
	_ = e.recordEvent(projectID, "timeline.replay", "Historical project context reconstructed", map[string]any{"revision": revision, "changedFiles": len(changed)}, "verified", revision)
	return out, nil
}
func (e *Engine) Dashboard(projectID string) (Dashboard, error) {
	projects, err := e.Projects()
	if err != nil {
		return Dashboard{}, err
	}
	d := Dashboard{Projects: projects, Health: "ok"}
	if projectID == "" && len(projects) == 1 {
		projectID = projects[0].ID
	}
	if projectID == "" {
		return d, nil
	}
	p, err := e.Project(projectID)
	if err != nil {
		return d, err
	}
	d.Project = &p
	d.FileCount, d.SymbolCount, d.EdgeCount, d.MemoryCount, d.EventCount, err = e.IndexCounts(projectID)
	if err != nil {
		return d, err
	}
	if gitState, gerr := gitx.State(p.RootPath); gerr == nil {
		d.Git = &gitState
	}
	d.RecentEvents, err = e.Timeline(projectID, 8)
	if err != nil {
		return d, err
	}
	d.RecentMemories, err = e.Memories(projectID, 5)
	if err != nil {
		return d, err
	}
	d.Integrations, err = e.Integrations(projectID)
	if err != nil {
		return d, err
	}
	return d, nil
}
func nullText(v sql.NullString) string {
	if !v.Valid {
		return ""
	}
	return v.String
}

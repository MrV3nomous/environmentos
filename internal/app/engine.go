package app

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/MrV3nomous/environment-os/internal/gitx"
	"github.com/MrV3nomous/environment-os/internal/indexer"
	"github.com/MrV3nomous/environment-os/internal/security"
	"github.com/MrV3nomous/environment-os/internal/storage"
)

type Engine struct {
	store *storage.Store
	db    *sql.DB
}

func OpenDefault() (*Engine, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	dir = filepath.Join(dir, "environment-os")
	return Open(filepath.Join(dir, "environment-os.db"))
}
func Open(dbPath string) (*Engine, error) {
	s, err := storage.Open(dbPath)
	if err != nil {
		return nil, err
	}
	return &Engine{store: s, db: s.DB()}, nil
}
func (e *Engine) Close() error { return e.store.Close() }
func id() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		sum := sha256.Sum256([]byte(fmt.Sprintf("%d", time.Now().UnixNano())))
		copy(b[:], sum[:16])
	}
	return hex.EncodeToString(b[:])
}
func now() string { return time.Now().UTC().Format(time.RFC3339Nano) }
func parseTime(v sql.NullString) *time.Time {
	if !v.Valid || v.String == "" {
		return nil
	}
	t, err := time.Parse(time.RFC3339Nano, v.String)
	if err != nil {
		return nil
	}
	return &t
}
func (e *Engine) AddProject(root string) (Project, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return Project{}, err
	}
	abs = filepath.Clean(abs)
	if resolved, resolveErr := filepath.EvalSymlinks(abs); resolveErr == nil {
		abs = resolved
	} else {
		return Project{}, fmt.Errorf("resolve project path: %w", resolveErr)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return Project{}, err
	}
	if !info.IsDir() {
		return Project{}, errors.New("project path must be a directory")
	}
	name := filepath.Base(abs)
	ts := now()
	pidHash := sha256.Sum256([]byte(strings.ToLower(abs)))
	pid := hex.EncodeToString(pidHash[:8])
	_, err = e.db.Exec(`INSERT INTO projects(id,name,root_path,created_at,updated_at) VALUES(?,?,?,?,?) ON CONFLICT(root_path) DO UPDATE SET name=excluded.name,updated_at=excluded.updated_at`, pid, name, abs, ts, ts)
	if err != nil {
		return Project{}, err
	}
	p, err := e.ProjectByPath(abs)
	if err != nil {
		return Project{}, err
	}
	_ = e.recordEvent(p.ID, "project.registered", "Project registered", map[string]any{"rootPath": abs}, "verified", "")
	return p, nil
}
func (e *Engine) ProjectByPath(root string) (Project, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return Project{}, err
	}
	return e.projectQuery(`SELECT id,name,root_path,created_at,updated_at,last_scan_at,last_revision,last_branch FROM projects WHERE root_path=?`, abs)
}
func (e *Engine) Project(projectID string) (Project, error) {
	return e.projectQuery(`SELECT id,name,root_path,created_at,updated_at,last_scan_at,last_revision,last_branch FROM projects WHERE id=?`, projectID)
}
func (e *Engine) projectQuery(q string, args ...any) (Project, error) {
	var p Project
	var created, updated string
	var scan, rev, branch sql.NullString
	err := e.db.QueryRow(q, args...).Scan(&p.ID, &p.Name, &p.RootPath, &created, &updated, &scan, &rev, &branch)
	if err != nil {
		return p, err
	}
	p.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	p.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updated)
	p.LastScanAt = parseTime(scan)
	p.LastRevision = rev.String
	p.LastBranch = branch.String
	return p, nil
}
func (e *Engine) Projects() ([]Project, error) {
	rows, err := e.db.Query(`SELECT id,name,root_path,created_at,updated_at,last_scan_at,last_revision,last_branch FROM projects ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Project
	for rows.Next() {
		var p Project
		var c, u string
		var s, r, b sql.NullString
		if err := rows.Scan(&p.ID, &p.Name, &p.RootPath, &c, &u, &s, &r, &b); err != nil {
			return nil, err
		}
		p.CreatedAt, _ = time.Parse(time.RFC3339Nano, c)
		p.UpdatedAt, _ = time.Parse(time.RFC3339Nano, u)
		p.LastScanAt = parseTime(s)
		p.LastRevision = r.String
		p.LastBranch = b.String
		out = append(out, p)
	}
	return out, rows.Err()
}
func (e *Engine) ResolveProject(idOrPath string) (Project, error) {
	if idOrPath != "" {
		if p, err := e.Project(idOrPath); err == nil {
			return p, nil
		}
		if p, err := e.ProjectByPath(idOrPath); err == nil {
			return p, nil
		}
	}
	ps, err := e.Projects()
	if err != nil {
		return Project{}, err
	}
	if len(ps) == 1 {
		return ps[0], nil
	}
	if len(ps) == 0 {
		return Project{}, errors.New("no projects registered; run `environment-os init` or `environment-os add <path>`")
	}
	return Project{}, errors.New("multiple projects registered; pass a project ID or path with --project")
}
func (e *Engine) recordEvent(projectID, typ, title string, details map[string]any, trust, revision string) error {
	return e.recordEventAt(projectID, typ, title, details, trust, revision, time.Now().UTC())
}
func (e *Engine) recordEventAt(projectID, typ, title string, details map[string]any, trust, revision string, occurredAt time.Time) error {
	// Sanitize values before JSON encoding. Redacting serialized JSON as plain
	// text can invalidate its quoting when a secret-looking key/value is found.
	clean := sanitizeEventValue(details)
	b, err := json.Marshal(clean)
	if err != nil {
		return fmt.Errorf("encode sanitized event details: %w", err)
	}
	title = security.Redact(title)
	_, err = e.db.Exec(`INSERT INTO events(id,project_id,event_type,title,details_json,trust,revision,occurred_at) VALUES(?,?,?,?,?,?,?,?)`, id(), projectID, typ, title, string(b), trust, revision, occurredAt.UTC().Format(time.RFC3339Nano))
	return err
}

func sanitizeEventValue(value any) any {
	switch v := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, item := range v {
			k := strings.ToLower(strings.NewReplacer("_", "", "-", "", " ", "").Replace(key))
			if strings.Contains(k, "secret") || strings.HasSuffix(k, "token") || strings.Contains(k, "password") || strings.Contains(k, "privatekey") || strings.Contains(k, "authorization") || strings.Contains(k, "apikey") || strings.Contains(k, "dsn") || strings.Contains(k, "credential") {
				out[key] = "[REDACTED]"
			} else {
				out[key] = sanitizeEventValue(item)
			}
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = sanitizeEventValue(item)
		}
		return out
	case string:
		return security.Redact(v)
	default:
		return value
	}
}
func (e *Engine) RecordEvent(projectID, typ, title string, details map[string]any, trust, revision string) error {
	return e.recordEvent(projectID, typ, title, details, trust, revision)
}
func (e *Engine) ScanProject(ctx context.Context, projectID string) (map[string]any, error) {
	return e.ScanProjectWithProgress(ctx, projectID, nil)
}

func (e *Engine) ScanProjectWithProgress(
	ctx context.Context,
	projectID string,
	report func(ScanProgress),
) (map[string]any, error) {
	emit := func(progress ScanProgress) {
		if report != nil {
			report(progress)
		}
	}
	p, err := e.Project(projectID)
	if err != nil {
		return nil, err
	}
	emit(ScanProgress{Phase: "discover", Message: "Discovering files and parsing source structure"})
	result, err := indexer.Scan(p.RootPath)
	if err != nil {
		return nil, fmt.Errorf("scan project: %w", err)
	}
	emit(ScanProgress{Phase: "index", Message: "Writing discovered files and symbols into the local index", Result: map[string]any{"discoveredFiles": len(result.Files), "skippedFiles": result.Skipped, "indexedBytes": result.Bytes}})
	tx, err := e.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	known := make(map[string]bool, len(result.Files))
	modulePath := indexer.ModulePath(p.RootPath)
	for _, f := range result.Files {
		known[f.Record.Path] = true
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM symbols WHERE project_id=?`, projectID); err != nil {
		return nil, err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM edges WHERE project_id=?`, projectID); err != nil {
		return nil, err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM file_imports WHERE project_id=?`, projectID); err != nil {
		return nil, err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM file_terms WHERE project_id=?`, projectID); err != nil {
		return nil, err
	}
	for _, f := range result.Files {
		_, err = tx.ExecContext(ctx, `INSERT INTO files(project_id,path,language,content_hash,size_bytes,modified_at,indexed_at,searchable_text) VALUES(?,?,?,?,?,?,?,?) ON CONFLICT(project_id,path) DO UPDATE SET language=excluded.language,content_hash=excluded.content_hash,size_bytes=excluded.size_bytes,modified_at=excluded.modified_at,indexed_at=excluded.indexed_at,searchable_text=excluded.searchable_text`, projectID, f.Record.Path, f.Record.Language, f.Record.Hash, f.Record.Size, f.Record.ModifiedAt.UTC().Format(time.RFC3339Nano), now(), f.Searchable)
		if err != nil {
			return nil, err
		}
		if err = insertFileTerms(tx, projectID, f.Record.Path, f.Searchable); err != nil {
			return nil, err
		}
		for _, imported := range f.Imports {
			if _, err = tx.ExecContext(ctx, `INSERT OR IGNORE INTO file_imports(project_id,source_path,source_language,import_path) VALUES(?,?,?,?)`, projectID, f.Record.Path, f.Record.Language, imported); err != nil {
				return nil, err
			}
		}
		for _, s := range f.Symbols {
			_, err = tx.ExecContext(ctx, `INSERT OR IGNORE INTO symbols(project_id,file_path,name,kind,line_start,line_end,confidence) VALUES(?,?,?,?,?,?,?)`, projectID, s.FilePath, s.Name, s.Kind, s.LineStart, s.LineEnd, s.Confidence)
			if err != nil {
				return nil, err
			}
		}
	}
	emit(ScanProgress{Phase: "relationships", Message: "Resolving imports and code relationships"})
	// Resolve only relative file imports. Module/package imports are retained as file-level evidence in searchable text, not guessed into graph nodes.
	for _, f := range result.Files {
		for _, imp := range f.Imports {
			target := indexer.ResolveImport(f.Record.Path, imp, known)
			if target == "" && f.Record.Language == "go" {
				target = indexer.ModuleImportTarget(modulePath, imp, known)
			}
			if target != "" {
				_, err = tx.ExecContext(ctx, `INSERT OR IGNORE INTO edges(project_id,source_path,target_path,relation,confidence,evidence) VALUES(?,?,?,?,?,?)`, projectID, f.Record.Path, target, "imports", "inferred", imp)
				if err != nil {
					return nil, err
				}
			}
		}
	}
	emit(ScanProgress{Phase: "persist", Message: "Reconciling removed files and saving project state"})
	rows, err := tx.QueryContext(ctx, `SELECT path FROM files WHERE project_id=?`, projectID)
	if err != nil {
		return nil, err
	}
	var stale []string
	for rows.Next() {
		var path string
		if err := rows.Scan(&path); err != nil {
			rows.Close()
			return nil, err
		}
		if !known[path] {
			stale = append(stale, path)
		}
	}
	rows.Close()
	for _, path := range stale {
		if _, err = tx.ExecContext(ctx, `DELETE FROM files WHERE project_id=? AND path=?`, projectID, path); err != nil {
			return nil, err
		}
	}
	state, gitErr := gitx.State(p.RootPath)
	if gitErr == nil {
		_, err = tx.ExecContext(ctx, `UPDATE projects SET last_scan_at=?,updated_at=?,last_revision=?,last_branch=? WHERE id=?`, now(), now(), state.Revision, state.Branch, projectID)
	} else {
		_, err = tx.ExecContext(ctx, `UPDATE projects SET last_scan_at=?,updated_at=? WHERE id=?`, now(), now(), projectID)
	}
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	if gitErr == nil {
		_ = e.captureGitTimeline(p, state)
	}
	_ = e.recordEvent(projectID, "project.scan", "Project index reconciled", map[string]any{"indexedFiles": len(result.Files), "removedFiles": len(stale), "skippedFiles": result.Skipped, "bytes": result.Bytes}, "verified", state.Revision)
	summary := map[string]any{
		"indexedFiles": len(result.Files),
		"removedFiles": len(stale),
		"skippedFiles": result.Skipped,
		"indexedBytes": result.Bytes,
		"branch":       state.Branch,
		"revision":     state.Revision,
	}

	emit(ScanProgress{
		Phase:    "complete",
		Message:  "Project environment is up to date",
		Complete: true,
		Result:   summary,
	})

	return summary, nil
}
func (e *Engine) captureGitTimeline(p Project, state GitState) error {
	commits, err := gitx.Log(p.RootPath, 200)
	if err != nil {
		return err
	}
	for _, c := range commits {
		var exists int
		_ = e.db.QueryRow(`SELECT COUNT(*) FROM events WHERE project_id=? AND event_type='git.commit' AND revision=?`, p.ID, c.Revision).Scan(&exists)
		if exists == 0 {
			_ = e.recordEventAt(p.ID, "git.commit", c.Subject, map[string]any{"commitTime": c.At.Format(time.RFC3339Nano)}, "verified", c.Revision, c.At)
		}
	}
	_, err = e.db.Exec(`INSERT INTO snapshots(id,project_id,revision,branch,captured_at,dirty,metadata_json) VALUES(?,?,?,?,?,?,?)`, id(), p.ID, state.Revision, state.Branch, now(), boolInt(state.Dirty), `{}`)
	if err != nil && !strings.Contains(err.Error(), "UNIQUE") {
		return err
	}
	return nil
}
func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
func (e *Engine) IndexCounts(projectID string) (files, symbols, edges, memories, events int, err error) {
	for _, q := range []struct {
		sql string
		dst *int
	}{{`SELECT COUNT(*) FROM files WHERE project_id=?`, &files}, {`SELECT COUNT(*) FROM symbols WHERE project_id=?`, &symbols}, {`SELECT COUNT(*) FROM edges WHERE project_id=?`, &edges}, {`SELECT COUNT(*) FROM memories WHERE project_id=? AND archived=0`, &memories}, {`SELECT COUNT(*) FROM events WHERE project_id=?`, &events}} {
		err = e.db.QueryRow(q.sql, projectID).Scan(q.dst)
		if err != nil {
			return
		}
	}
	return
}
func (e *Engine) Health() map[string]any {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	err := e.db.PingContext(ctx)
	status := "ok"
	if err != nil {
		status = "degraded"
	}
	return map[string]any{"status": status, "database": "sqlite", "platform": runtime.GOOS, "go": runtime.Version(), "checkedAt": now()}
}
func (e *Engine) DatabasePath() string {
	var p string
	_ = e.db.QueryRow(`PRAGMA database_list`).Scan(new(int), new(string), &p)
	return p
}
func isSensitive(path string) bool { return security.IsSensitivePath(path) }

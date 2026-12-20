package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/MrV3nomous/environment-os/internal/gitx"
	"github.com/MrV3nomous/environment-os/internal/indexer"
	"github.com/fsnotify/fsnotify"
)

func (e *Engine) ReindexPath(projectID, rel string) error {
	p, err := e.Project(projectID)
	if err != nil {
		return err
	}
	rel = filepath.ToSlash(filepath.Clean(rel))
	if rel == "." || rel == ".." || strings.HasPrefix(rel, "../") || filepath.IsAbs(filepath.FromSlash(rel)) {
		return errors.New("path must be repository-relative")
	}
	item, ok, err := indexer.ScanOne(p.RootPath, rel)
	if err != nil {
		return err
	}
	if !ok {
		res, deleteErr := e.db.Exec(`DELETE FROM files WHERE project_id=? AND path=?`, projectID, rel)
		if deleteErr == nil {
			_, deleteErr = e.db.Exec(`DELETE FROM symbols WHERE project_id=? AND file_path=?`, projectID, rel)
		}
		if deleteErr == nil {
			_, deleteErr = e.db.Exec(`DELETE FROM file_terms WHERE project_id=? AND file_path=?`, projectID, rel)
		}
		if deleteErr == nil {
			_, deleteErr = e.db.Exec(`DELETE FROM file_imports WHERE project_id=? AND source_path=?`, projectID, rel)
		}
		if deleteErr == nil {
			_, deleteErr = e.db.Exec(`DELETE FROM edges WHERE project_id=? AND (source_path=? OR target_path=?)`, projectID, rel, rel)
		}
		if deleteErr != nil {
			return deleteErr
		}
		if res != nil {
			if count, _ := res.RowsAffected(); count > 0 {
				_ = e.recordEvent(projectID, "file.removed", "Indexed file removed", map[string]any{"path": rel}, "verified", "")
			}
		}
		return nil
	}

	tx, err := e.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	f := *item
	if _, err = tx.Exec(`INSERT INTO files(project_id,path,language,content_hash,size_bytes,modified_at,indexed_at,searchable_text) VALUES(?,?,?,?,?,?,?,?) ON CONFLICT(project_id,path) DO UPDATE SET language=excluded.language,content_hash=excluded.content_hash,size_bytes=excluded.size_bytes,modified_at=excluded.modified_at,indexed_at=excluded.indexed_at,searchable_text=excluded.searchable_text`, projectID, f.Record.Path, f.Record.Language, f.Record.Hash, f.Record.Size, f.Record.ModifiedAt.UTC().Format(time.RFC3339Nano), now(), f.Searchable); err != nil {
		return err
	}
	for _, table := range []string{"symbols", "file_terms", "file_imports"} {
		column := "file_path"
		if table == "file_imports" {
			column = "source_path"
		}
		if _, err = tx.Exec(`DELETE FROM `+table+` WHERE project_id=? AND `+column+`=?`, projectID, rel); err != nil {
			return err
		}
	}
	if err = insertFileTerms(tx, projectID, f.Record.Path, f.Searchable); err != nil {
		return err
	}
	for _, s := range f.Symbols {
		if _, err = tx.Exec(`INSERT OR IGNORE INTO symbols(project_id,file_path,name,kind,line_start,line_end,confidence) VALUES(?,?,?,?,?,?,?)`, projectID, s.FilePath, s.Name, s.Kind, s.LineStart, s.LineEnd, s.Confidence); err != nil {
			return err
		}
	}
	for _, imported := range f.Imports {
		if _, err = tx.Exec(`INSERT OR IGNORE INTO file_imports(project_id,source_path,source_language,import_path) VALUES(?,?,?,?)`, projectID, f.Record.Path, f.Record.Language, imported); err != nil {
			return err
		}
	}
	if _, err = tx.Exec(`DELETE FROM edges WHERE project_id=? AND source_path=?`, projectID, rel); err != nil {
		return err
	}
	known := map[string]bool{}
	rows, err := tx.Query(`SELECT path FROM files WHERE project_id=?`, projectID)
	if err != nil {
		return err
	}
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			rows.Close()
			return err
		}
		known[v] = true
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	modulePath := indexer.ModulePath(p.RootPath)
	// Rebuild outgoing edges for the changed file.
	for _, imported := range f.Imports {
		target := resolveImport(f.Record.Path, f.Record.Language, imported, known, modulePath)
		if target != "" {
			if _, err = tx.Exec(`INSERT OR IGNORE INTO edges(project_id,source_path,target_path,relation,confidence,evidence) VALUES(?,?,?,?,?,?)`, projectID, f.Record.Path, target, "imports", "inferred", imported); err != nil {
				return err
			}
		}
	}
	// When a new file appears, imports previously unresolved by the graph can now
	// resolve. The raw import inventory lets us update those edges without parsing
	// every source file again.
	rows, err = tx.Query(`SELECT source_path,source_language,import_path FROM file_imports WHERE project_id=? AND source_path<>?`, projectID, rel)
	if err != nil {
		return err
	}
	type pendingImport struct{ source, language, imported string }
	var imports []pendingImport
	for rows.Next() {
		var v pendingImport
		if err := rows.Scan(&v.source, &v.language, &v.imported); err != nil {
			rows.Close()
			return err
		}
		imports = append(imports, v)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	for _, imported := range imports {
		if resolveImport(imported.source, imported.language, imported.imported, known, modulePath) == rel {
			if _, err = tx.Exec(`INSERT OR IGNORE INTO edges(project_id,source_path,target_path,relation,confidence,evidence) VALUES(?,?,?,?,?,?)`, projectID, imported.source, rel, "imports", "inferred", imported.imported); err != nil {
				return err
			}
		}
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	state, gitErr := gitx.State(p.RootPath)
	if gitErr == nil {
		_, _ = e.db.Exec(`UPDATE projects SET updated_at=?,last_revision=?,last_branch=? WHERE id=?`, now(), state.Revision, state.Branch, projectID)
	}
	return e.recordEvent(projectID, "file.updated", "Indexed file updated", map[string]any{"path": rel, "hash": f.Record.Hash}, "verified", state.Revision)
}

func resolveImport(source, language, imported string, known map[string]bool, modulePath string) string {
	target := indexer.ResolveImport(source, imported, known)
	if target == "" && language == "go" {
		target = indexer.ModuleImportTarget(modulePath, imported, known)
	}
	return target
}

// WatchProject monitors source changes and applies per-file updates. A periodic full
// scan is retained as reconciliation for missed OS notifications.
func (e *Engine) WatchProject(ctx context.Context, projectID string) error {
	p, err := e.Project(projectID)
	if err != nil {
		return err
	}
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer watcher.Close()
	if err = addTree(watcher, p.RootPath); err != nil {
		return err
	}
	// Watch first, then reconcile. Notifications that arrive during the scan stay
	// queued and are applied incrementally by the debounce loop below.
	if _, err = e.ScanProject(ctx, projectID); err != nil {
		return fmt.Errorf("initial project reconciliation: %w", err)
	}
	pending := map[string]time.Time{}
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	reconcile := time.NewTicker(15 * time.Minute)
	defer reconcile.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case event, ok := <-watcher.Events:
			if !ok {
				return errors.New("filesystem watcher closed")
			}
			rel, relErr := filepath.Rel(p.RootPath, event.Name)
			if relErr != nil {
				continue
			}
			rel = filepath.ToSlash(rel)
			if strings.HasPrefix(rel, "../") || strings.Contains("/"+rel+"/", "/.git/") {
				continue
			}
			if event.Op&fsnotify.Create != 0 {
				if info, statErr := os.Stat(event.Name); statErr == nil && info.IsDir() {
					_ = addTree(watcher, event.Name)
				}
			}
			pending[rel] = time.Now()
		case err, ok := <-watcher.Errors:
			if !ok {
				return errors.New("filesystem watcher error channel closed")
			}
			if err != nil {
				_ = e.recordEvent(projectID, "watcher.warning", "Filesystem watcher warning", map[string]any{"message": err.Error()}, "verified", "")
			}
		case <-ticker.C:
			for path, at := range pending {
				if time.Since(at) < 350*time.Millisecond {
					continue
				}
				delete(pending, path)
				info, statErr := os.Stat(filepath.Join(p.RootPath, filepath.FromSlash(path)))
				if statErr == nil && info.IsDir() {
					_, _ = e.ScanProject(ctx, projectID)
					continue
				}
				if err := e.ReindexPath(projectID, path); err != nil {
					_ = e.recordEvent(projectID, "watcher.error", "File update could not be indexed", map[string]any{"path": path, "message": err.Error()}, "verified", "")
				}
			}
		case <-reconcile.C:
			_, _ = e.ScanProject(ctx, projectID)
		}
	}
}
func addTree(w *fsnotify.Watcher, root string) error {
	return filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !d.IsDir() {
			return nil
		}
		base := d.Name()
		if path != root && (base == ".git" || base == "node_modules" || base == "vendor" || base == "dist" || base == "build" || base == "coverage" || base == "target" || base == ".next" || base == ".turbo" || base == ".venv" || base == "venv" || base == "__pycache__") {
			return filepath.SkipDir
		}
		if e := w.Add(path); e != nil {
			return nil
		}
		return nil
	})
}

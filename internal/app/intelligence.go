package app

import (
	"crypto/sha256"
	"database/sql"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/MrV3nomous/environment-os/internal/gitx"
	"github.com/MrV3nomous/environment-os/internal/indexer"
	"github.com/MrV3nomous/environment-os/internal/security"
)

var wordRE = regexp.MustCompile(`[A-Za-z0-9_./-]{2,}`)
var identifierBoundaryRE = regexp.MustCompile(`([A-Z]+)([A-Z][a-z])|([a-z0-9])([A-Z])`)
var alphaNumericRE = regexp.MustCompile(`[A-Za-z0-9]{2,}`)
var tokenPartRE = regexp.MustCompile(`[A-Za-z0-9_]{2,}`)

// tokenCounts preserves full identifiers while also indexing camelCase and
// delimiter-separated components (ValidateToken -> validatetoken, validate, token).
func tokenCounts(value string, uniqueLimit int) map[string]int {
	counts := map[string]int{}
	for _, raw := range wordRE.FindAllString(value, -1) {
		// Preserve path-level evidence while also indexing individual path segments.
		for _, part := range tokenPartRE.FindAllString(raw, -1) {
			full := strings.ToLower(part)
			if len(full) > 1 {
				counts[full]++
			}
			split := identifierBoundaryRE.ReplaceAllString(part, "$1$3 $2$4")
			for _, component := range alphaNumericRE.FindAllString(split, -1) {
				term := strings.ToLower(component)
				counts[term]++
				if uniqueLimit > 0 && len(counts) >= uniqueLimit {
					return counts
				}
			}
			if uniqueLimit > 0 && len(counts) >= uniqueLimit {
				return counts
			}
		}
	}
	return counts
}

func terms(query string) []string {
	counts := tokenCounts(query, 24)
	out := make([]string, 0, len(counts))
	for term := range counts {
		out = append(out, term)
	}
	sort.Strings(out)
	return out
}

type searchCandidate struct {
	path, language, hash, body string
	contentFrequency           int
	pathMatch                  bool
}

func (e *Engine) Search(projectID, query string, limit int) ([]SearchHit, error) {
	if strings.TrimSpace(query) == "" {
		return nil, fmt.Errorf("search query is required")
	}
	if limit <= 0 || limit > 50 {
		limit = 15
	}
	ts := terms(query)
	if len(ts) == 0 {
		return nil, nil
	}
	placeholders := strings.TrimRight(strings.Repeat("?,", len(ts)), ",")
	args := make([]any, 0, len(ts)+1)
	args = append(args, projectID)
	for _, term := range ts {
		args = append(args, term)
	}
	q := `SELECT f.path,f.language,f.content_hash,f.searchable_text,t.term,t.content_frequency,t.path_frequency
		FROM file_terms t JOIN files f ON f.project_id=t.project_id AND f.path=t.file_path
		WHERE t.project_id=? AND t.term IN (` + placeholders + `) ORDER BY f.path`
	rows, err := e.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	candidates := map[string]*searchCandidate{}
	for rows.Next() {
		var path, lang, hash, body, term string
		var frequency, pathFrequency int
		if err := rows.Scan(&path, &lang, &hash, &body, &term, &frequency, &pathFrequency); err != nil {
			return nil, err
		}
		candidate := candidates[path]
		if candidate == nil {
			candidate = &searchCandidate{path: path, language: lang, hash: hash, body: body}
			candidates[path] = candidate
		}
		candidate.contentFrequency += frequency
		candidate.pathMatch = candidate.pathMatch || pathFrequency > 0
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	hits := make([]SearchHit, 0, len(candidates))
	for _, candidate := range candidates {
		lower := strings.ToLower(candidate.body)
		first := -1
		for _, term := range ts {
			if i := strings.Index(lower, term); i >= 0 && (first < 0 || i < first) {
				first = i
			}
		}
		score := float64(candidate.contentFrequency) * 1.2
		if candidate.pathMatch {
			score += 3
		}
		lines := strings.Split(candidate.body, "\n")
		start := 1
		snippet := ""
		if first >= 0 {
			start = 1 + strings.Count(candidate.body[:first], "\n")
			from := max(0, start-3)
			to := min(len(lines), start+4)
			snippet = strings.Join(lines[from:to], "\n")
			start = from + 1
		} else {
			snippet = strings.Join(lines[:min(6, len(lines))], "\n")
		}
		hits = append(hits, SearchHit{Path: candidate.path, Score: score, Language: candidate.language, Snippet: truncate(snippet, 1200), LineStart: start, LineEnd: start + strings.Count(snippet, "\n"), Hash: candidate.hash})
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].Score == hits[j].Score {
			return hits[i].Path < hits[j].Path
		}
		return hits[i].Score > hits[j].Score
	})
	if len(hits) > limit {
		hits = hits[:limit]
	}
	return hits, nil
}

// insertFileTerms maintains a small inverted index so searches visit only files
// containing one or more query terms instead of scanning every indexed file.
func insertFileTerms(tx *sql.Tx, projectID, path, content string) error {
	contentCounts := tokenCounts(content, 4000)
	pathCounts := tokenCounts(path, 256)
	for term, count := range contentCounts {
		if _, err := tx.Exec(`INSERT INTO file_terms(project_id,file_path,term,content_frequency,path_frequency) VALUES(?,?,?,?,?)`, projectID, path, term, count, pathCounts[term]); err != nil {
			return err
		}
		delete(pathCounts, term)
	}
	for term, count := range pathCounts {
		if _, err := tx.Exec(`INSERT INTO file_terms(project_id,file_path,term,content_frequency,path_frequency) VALUES(?,?,?,?,?)`, projectID, path, term, 0, count); err != nil {
			return err
		}
	}
	return nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
func excerptLines(content string, focusLine, maxLines int) (string, int, int) {
	lines := strings.Split(content, "\n")
	if maxLines <= 0 || maxLines > 120 {
		maxLines = 80
	}
	if len(lines) <= maxLines {
		return content, 1, len(lines)
	}
	if focusLine < 1 {
		focusLine = 1
	}
	start := max(1, focusLine-maxLines/3)
	end := min(len(lines), start+maxLines-1)
	if end-start+1 < maxLines {
		start = max(1, end-maxLines+1)
	}
	return strings.Join(lines[start-1:end], "\n"), start, end
}

func (e *Engine) BuildContext(projectID, query string, limit int) (ContextResult, error) {
	p, err := e.Project(projectID)
	if err != nil {
		return ContextResult{}, err
	}
	if limit <= 0 || limit > 12 {
		limit = 8
	}
	state, _ := gitx.State(p.RootPath)
	hits, err := e.Search(projectID, query, limit)
	if err != nil {
		return ContextResult{}, err
	}
	result := ContextResult{Project: p, Query: query, Revision: state.Revision, Branch: state.Branch, GeneratedAt: time.Now().UTC(), Warnings: []string{}}
	selected := map[string]bool{}
	for _, hit := range hits {
		selected[hit.Path] = true
	}
	relatedReasons := map[string]string{}
	if len(hits) > 0 && len(hits) < 12 {
		edges, edgeErr := e.Edges(projectID)
		if edgeErr == nil {
			for _, edge := range edges {
				var candidate, reason string
				switch {
				case selected[edge.SourcePath] && !selected[edge.TargetPath]:
					candidate = edge.TargetPath
					reason = "Imported by a directly relevant file; relationship is inferred."
				case selected[edge.TargetPath] && !selected[edge.SourcePath]:
					candidate = edge.SourcePath
					reason = "Imports a directly relevant file; relationship is inferred."
				}
				if candidate != "" && !selected[candidate] && len(relatedReasons) < min(4, 12-len(hits)) {
					relatedReasons[candidate] = reason
					selected[candidate] = true
				}
			}
		}
	}
	if len(relatedReasons) > 0 {
		paths := make([]string, 0, len(relatedReasons))
		for path := range relatedReasons {
			paths = append(paths, path)
		}
		sort.Strings(paths)
		for _, path := range paths {
			var lang, hash string
			if err := e.db.QueryRow(`SELECT language,content_hash FROM files WHERE project_id=? AND path=?`, projectID, path).Scan(&lang, &hash); err == nil {
				hits = append(hits, SearchHit{Path: path, Score: 0.25, Language: lang, Hash: hash, LineStart: 1})
			}
		}
	}
	seen := map[string]bool{}
	for _, hit := range hits {
		if seen[hit.Path] {
			continue
		}
		seen[hit.Path] = true
		if security.IsSensitivePath(hit.Path) {
			continue
		}
		raw, readErr := indexer.ReadProjectFile(p.RootPath, hit.Path)
		if readErr != nil {
			result.Warnings = append(result.Warnings, "Skipped unavailable source: "+hit.Path)
			continue
		}
		sum := fmt.Sprintf("%x", sha256.Sum256(raw))
		if sum != hit.Hash {
			result.Warnings = append(result.Warnings, "Skipped stale index entry; rescan required: "+hit.Path)
			continue
		}
		content := security.Redact(string(raw))
		if strings.Count(content, "[REDACTED]") > 12 {
			continue
		}
		excerpt, lineStart, lineEnd := excerptLines(content, hit.LineStart, 80)
		reason, trust := fmt.Sprintf("Search relevance %.1f", hit.Score), "verified"
		if inferredReason, ok := relatedReasons[hit.Path]; ok {
			reason, trust = inferredReason, "inferred"
		}
		result.Items = append(result.Items, ContextItem{Path: hit.Path, Reason: reason, Hash: hit.Hash, LineStart: lineStart, LineEnd: lineEnd, Content: truncate(excerpt, 10000), Trust: trust})
	}
	mem, err := e.SearchMemories(projectID, query, 5)
	if err != nil {
		return result, err
	}
	result.Memories = mem
	total := len(query)
	for _, it := range result.Items {
		total += len(it.Content)
	}
	for _, m := range result.Memories {
		total += len(m.Title) + len(m.Content)
	}
	result.ApproxTokens = total / 4
	if len(result.Items) == 0 {
		result.Warnings = append(result.Warnings, "No fresh indexed source matched this query. Run `environment-os scan` and retry.")
	}
	queryHash := sha256.Sum256([]byte(query))
	_ = e.recordEvent(projectID, "context.compiled", "Project context compiled", map[string]any{"queryHash": fmt.Sprintf("%x", queryHash), "queryCharacters": len([]rune(query)), "items": len(result.Items), "memories": len(result.Memories), "approxTokens": result.ApproxTokens}, "verified", state.Revision)
	return result, nil
}
func (e *Engine) AddMemory(projectID, title, content, kind, trust, provenance, sourcePath string, confidence float64) (Memory, error) {
	title = strings.TrimSpace(security.Redact(title))
	content = strings.TrimSpace(security.Redact(content))
	var pathErr error
	sourcePath, pathErr = normalizeMemorySourcePath(sourcePath)
	if pathErr != nil {
		return Memory{}, pathErr
	}
	if title == "" || content == "" {
		return Memory{}, fmt.Errorf("memory title and content are required")
	}
	if len(title) > 300 || len(content) > 12000 {
		return Memory{}, fmt.Errorf("memory exceeds supported length")
	}
	if kind == "" {
		kind = "decision"
	}
	switch kind {
	case "decision", "constraint", "convention", "lesson", "unresolved", "architecture":
	default:
		return Memory{}, fmt.Errorf("unsupported memory kind %q", kind)
	}
	if trust == "" {
		trust = "human"
	}
	if trust != "human" && trust != "proposed" {
		return Memory{}, fmt.Errorf("memory trust must be human or proposed")
	}
	if confidence < 0 || confidence > 1 {
		confidence = 0.7
	}
	provenance = strings.TrimSpace(security.Redact(provenance))
	if len(provenance) > 500 {
		return Memory{}, fmt.Errorf("memory provenance exceeds supported length")
	}
	if provenance == "" {
		provenance = trust + " authored memory"
	}
	p, err := e.Project(projectID)
	if err != nil {
		return Memory{}, err
	}
	state, _ := gitx.State(p.RootPath)
	m := Memory{ID: id(), Title: title, Content: content, Kind: kind, Trust: trust, Confidence: confidence, Provenance: provenance, SourcePath: sourcePath, SourceRevision: state.Revision, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	_, err = e.db.Exec(`INSERT INTO memories(id,project_id,title,content,kind,trust,confidence,provenance,source_path,source_revision,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`, m.ID, projectID, m.Title, m.Content, m.Kind, m.Trust, m.Confidence, m.Provenance, nullIfEmpty(m.SourcePath), nullIfEmpty(m.SourceRevision), m.CreatedAt.Format(time.RFC3339Nano), m.UpdatedAt.Format(time.RFC3339Nano))
	if err != nil {
		return m, err
	}
	_ = e.recordEvent(projectID, "memory.created", "Engineering memory recorded", map[string]any{"memoryId": m.ID, "kind": m.Kind, "trust": m.Trust, "title": m.Title}, m.Trust, state.Revision)
	return m, nil
}
func normalizeMemorySourcePath(sourcePath string) (string, error) {
	sourcePath = strings.TrimSpace(strings.ReplaceAll(sourcePath, "\\", "/"))
	if sourcePath == "" {
		return "", nil
	}
	cleanSource := path.Clean(sourcePath)
	windowsAbsolute := len(cleanSource) >= 3 && ((cleanSource[0] >= 'a' && cleanSource[0] <= 'z') || (cleanSource[0] >= 'A' && cleanSource[0] <= 'Z')) && cleanSource[1] == ':' && cleanSource[2] == '/'
	if path.IsAbs(cleanSource) || windowsAbsolute || cleanSource == ".." || strings.HasPrefix(cleanSource, "../") || security.IsSensitivePath(cleanSource) {
		return "", fmt.Errorf("memory source path must be a safe, repository-relative source path")
	}
	return cleanSource, nil
}

func nullIfEmpty(v string) any {
	if v == "" {
		return nil
	}
	return v
}
func (e *Engine) Memories(projectID string, limit int) ([]Memory, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	rows, err := e.db.Query(`SELECT id,title,content,kind,trust,confidence,provenance,COALESCE(source_path,''),COALESCE(source_revision,''),created_at,updated_at FROM memories WHERE project_id=? AND archived=0 ORDER BY updated_at DESC LIMIT ?`, projectID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanMemories(rows)
}
func (e *Engine) SearchMemories(projectID, query string, limit int) ([]Memory, error) {
	mem, err := e.Memories(projectID, 100)
	if err != nil {
		return nil, err
	}
	ts := terms(query)
	sort.SliceStable(mem, func(i, j int) bool {
		score := func(m Memory) int {
			v := strings.ToLower(m.Title + " " + m.Content)
			n := 0
			for _, t := range ts {
				if strings.Contains(v, t) {
					n++
				}
			}
			return n
		}
		return score(mem[i]) > score(mem[j])
	})
	var out []Memory
	for _, m := range mem {
		if len(ts) == 0 || memoryMatches(m, ts) {
			out = append(out, m)
		}
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}
func memoryMatches(m Memory, ts []string) bool {
	v := strings.ToLower(m.Title + " " + m.Content)
	for _, t := range ts {
		if strings.Contains(v, t) {
			return true
		}
	}
	return false
}
func scanMemories(rows *sql.Rows) ([]Memory, error) {
	var out []Memory
	for rows.Next() {
		var m Memory
		var c, u string
		if err := rows.Scan(&m.ID, &m.Title, &m.Content, &m.Kind, &m.Trust, &m.Confidence, &m.Provenance, &m.SourcePath, &m.SourceRevision, &c, &u); err != nil {
			return nil, err
		}
		m.CreatedAt, _ = time.Parse(time.RFC3339Nano, c)
		m.UpdatedAt, _ = time.Parse(time.RFC3339Nano, u)
		out = append(out, m)
	}
	return out, rows.Err()
}
func (e *Engine) Edges(projectID string) ([]Edge, error) {
	rows, err := e.db.Query(`SELECT source_path,target_path,relation,confidence,evidence FROM edges WHERE project_id=? ORDER BY source_path,target_path`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Edge
	for rows.Next() {
		var v Edge
		if err := rows.Scan(&v.SourcePath, &v.TargetPath, &v.Relation, &v.Confidence, &v.Evidence); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (e *Engine) Symbols(projectID string, limit int) ([]Symbol, error) {
	if limit <= 0 || limit > 300 {
		limit = 200
	}
	rows, err := e.db.Query(`SELECT file_path,name,kind,line_start,line_end,confidence FROM symbols WHERE project_id=? ORDER BY file_path,line_start LIMIT ?`, projectID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Symbol
	for rows.Next() {
		var s Symbol
		if err := rows.Scan(&s.FilePath, &s.Name, &s.Kind, &s.LineStart, &s.LineEnd, &s.Confidence); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

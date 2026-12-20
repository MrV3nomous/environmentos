package indexer

import (
	"bufio"
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/MrV3nomous/environment-os/internal/domain"
	"github.com/MrV3nomous/environment-os/internal/security"
)

type ScanFile struct {
	Record     domain.FileRecord
	Searchable string
	Symbols    []domain.Symbol
	Imports    []string
}
type ScanResult struct {
	Files   []ScanFile
	Skipped int
	Bytes   int64
}

var declarationPatterns = []struct {
	re   *regexp.Regexp
	kind string
}{
	{regexp.MustCompile(`(?m)^\s*(?:export\s+)?(?:async\s+)?function\s+([A-Za-z_$][\w$]*)`), "function"},
	{regexp.MustCompile(`(?m)^\s*(?:export\s+)?class\s+([A-Za-z_$][\w$]*)`), "class"},
	{regexp.MustCompile(`(?m)^\s*(?:export\s+)?(?:const|let|var)\s+([A-Za-z_$][\w$]*)\s*=`), "variable"},
	{regexp.MustCompile(`(?m)^\s*(?:async\s+)?def\s+([A-Za-z_][\w]*)\s*\(`), "function"},
	{regexp.MustCompile(`(?m)^\s*class\s+([A-Za-z_][\w]*)\b`), "class"},
}
var importPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?m)^\s*import\s+(?:[^\n]*?\s+from\s+)?["']([^"']+)["']`),
	regexp.MustCompile(`(?m)require\(["']([^"']+)["']\)`),
	regexp.MustCompile(`(?m)^\s*from\s+([A-Za-z0-9_./]+)\s+import\s+`),
	regexp.MustCompile(`(?m)^\s*import\s+([A-Za-z0-9_./]+)`),
}

func Scan(root string) (ScanResult, error) {
	var result ScanResult
	ignore := loadIgnore(root)
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			if path == root {
				return walkErr
			}
			result.Skipped++
			return nil
		}
		if path == root {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if d.Type()&os.ModeSymlink != 0 {
			if d.IsDir() {
				return filepath.SkipDir
			}
			result.Skipped++
			return nil
		}
		if d.IsDir() {
			if excludedDirectoryPath(rel) {
				return filepath.SkipDir
			}
			if matchesIgnore(rel, true, ignore) {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || security.IsSensitivePath(rel) || matchesIgnore(rel, false, ignore) || !isTextCandidate(rel) {
			result.Skipped++
			return nil
		}
		info, err := d.Info()
		if err != nil {
			result.Skipped++
			return nil
		}
		if info.Size() > 1_500_000 {
			result.Skipped++
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			result.Skipped++
			return nil
		}
		if !utf8.Valid(data) || strings.ContainsRune(string(data), 0) {
			result.Skipped++
			return nil
		}
		raw := string(data)
		// Files containing a high density of likely credentials are omitted rather than indexed.
		redacted := security.Redact(raw)
		if strings.Count(redacted, "[REDACTED]") > 12 {
			result.Skipped++
			return nil
		}
		hash := fmt.Sprintf("%x", sha256.Sum256(data))
		lang := languageFor(rel)
		f := ScanFile{Record: domain.FileRecord{Path: rel, Language: lang, Hash: hash, Size: info.Size(), ModifiedAt: info.ModTime()}, Searchable: redacted}
		f.Symbols, f.Imports = extract(rel, raw, lang)
		result.Files = append(result.Files, f)
		result.Bytes += info.Size()
		return nil
	})
	if err != nil {
		return result, err
	}
	sort.Slice(result.Files, func(i, j int) bool { return result.Files[i].Record.Path < result.Files[j].Record.Path })
	return result, nil
}

func isTextCandidate(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	allowed := map[string]bool{".go": true, ".ts": true, ".tsx": true, ".js": true, ".jsx": true, ".mjs": true, ".cjs": true, ".py": true, ".rs": true, ".java": true, ".kt": true, ".kts": true, ".cs": true, ".fs": true, ".cpp": true, ".cc": true, ".c": true, ".h": true, ".hpp": true, ".php": true, ".rb": true, ".swift": true, ".dart": true, ".sql": true, ".sh": true, ".ps1": true, ".bat": true, ".yaml": true, ".yml": true, ".toml": true, ".json": true, ".md": true, ".mdx": true, ".txt": true, ".html": true, ".css": true, ".scss": true, ".vue": true, ".svelte": true, ".xml": true, ".graphql": true, ".proto": true, ".dockerfile": true, ".tf": true, ".hcl": true, ".ini": true, ".cfg": true, ".conf": true, ".mod": true, ".sum": true, ".work": true}
	if allowed[ext] {
		return true
	}
	base := strings.ToLower(filepath.Base(path))
	return base == "dockerfile" || base == "makefile" || base == "justfile" || base == "readme" || base == "license" || base == ".gitignore" || base == ".environment-osignore"
}
func languageFor(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	names := map[string]string{".go": "go", ".ts": "typescript", ".tsx": "typescript", ".js": "javascript", ".jsx": "javascript", ".mjs": "javascript", ".py": "python", ".rs": "rust", ".java": "java", ".kt": "kotlin", ".cs": "csharp", ".cpp": "cpp", ".cc": "cpp", ".c": "c", ".h": "c-header", ".php": "php", ".rb": "ruby", ".swift": "swift", ".dart": "dart", ".sql": "sql", ".sh": "shell", ".ps1": "powershell", ".yaml": "yaml", ".yml": "yaml", ".json": "json", ".md": "markdown", ".mdx": "markdown", ".html": "html", ".css": "css", ".scss": "scss", ".vue": "vue", ".svelte": "svelte", ".tf": "terraform"}
	if v := names[ext]; v != "" {
		return v
	}
	if strings.EqualFold(filepath.Base(path), "Dockerfile") {
		return "dockerfile"
	}
	return "text"
}
func loadIgnore(root string) []string {
	var out []string
	for _, file := range []string{".environment-osignore", ".gitignore"} {
		f, err := os.Open(filepath.Join(root, file))
		if err != nil {
			continue
		}
		s := bufio.NewScanner(f)
		for s.Scan() {
			line := strings.TrimSpace(s.Text())
			if line != "" && !strings.HasPrefix(line, "#") {
				out = append(out, line)
			}
		}
		f.Close()
	}
	return out
}
func excludedDirectoryPath(rel string) bool {
	for _, part := range strings.Split(filepath.ToSlash(rel), "/") {
		switch part {
		case ".git", "node_modules", "vendor", "dist", "build", "coverage", ".next", ".turbo", ".venv", "venv", "__pycache__", "target":
			return true
		}
	}
	return false
}

func matchesIgnore(rel string, dir bool, rules []string) bool {
	rel = strings.TrimPrefix(rel, "./")
	ignored := false
	for _, original := range rules {
		rule := strings.TrimSpace(strings.TrimSuffix(original, "/"))
		if rule == "" {
			continue
		}
		negate := strings.HasPrefix(rule, "!")
		if negate {
			rule = strings.TrimPrefix(rule, "!")
		}
		rule = strings.TrimPrefix(rule, "/")
		matched := false
		if strings.Contains(rule, "**") {
			pattern := strings.ReplaceAll(rule, "**/", "")
			if ok, _ := filepath.Match(pattern, filepath.Base(rel)); ok || strings.Contains(rel, strings.TrimSuffix(pattern, "*")) {
				matched = true
			}
		}
		if ok, _ := filepath.Match(rule, rel); ok {
			matched = true
		}
		if ok, _ := filepath.Match(rule, filepath.Base(rel)); ok {
			matched = true
		}
		if dir && strings.HasPrefix(rel, rule+"/") {
			matched = true
		}
		if matched {
			ignored = !negate
		}
	}
	return ignored
}

func extract(path, content, lang string) ([]domain.Symbol, []string) {
	if lang == "go" {
		return extractGo(path, content)
	}
	lines := strings.Split(content, "\n")
	var symbols []domain.Symbol
	for _, spec := range declarationPatterns {
		for _, loc := range spec.re.FindAllStringSubmatchIndex(content, -1) {
			if len(loc) < 4 {
				continue
			}
			name := content[loc[2]:loc[3]]
			line := 1 + strings.Count(content[:loc[0]], "\n")
			symbols = append(symbols, domain.Symbol{FilePath: path, Name: name, Kind: spec.kind, LineStart: line, LineEnd: line, Confidence: "inferred"})
		}
	}
	var imports []string
	for _, re := range importPatterns {
		for _, m := range re.FindAllStringSubmatch(content, -1) {
			if len(m) > 1 {
				imports = append(imports, m[1])
			}
		}
	}
	// Rust/Java/C#/C-style declarations are deliberately conservative.
	if lang == "rust" || lang == "java" || lang == "csharp" || lang == "cpp" || lang == "c" {
		re := regexp.MustCompile(`(?m)^\s*(?:pub\s+)?(?:async\s+)?(?:fn|struct|enum|trait|interface|namespace|record)\s+([A-Za-z_][\w]*)`)
		for _, m := range re.FindAllStringSubmatchIndex(content, -1) {
			line := 1 + strings.Count(content[:m[0]], "\n")
			symbols = append(symbols, domain.Symbol{FilePath: path, Name: content[m[2]:m[3]], Kind: "declaration", LineStart: line, LineEnd: line, Confidence: "inferred"})
		}
	}
	_ = lines
	imports = unique(imports)
	return symbols, imports
}
func extractGo(path, content string) ([]domain.Symbol, []string) {
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, path, content, parser.AllErrors|parser.ParseComments)
	if err != nil || node == nil {
		return extractGeneric(path, content)
	}
	var symbols []domain.Symbol
	var imports []string
	add := func(name, kind string, start, end token.Pos) {
		symbols = append(symbols, domain.Symbol{FilePath: path, Name: name, Kind: kind, LineStart: fset.Position(start).Line, LineEnd: fset.Position(end).Line, Confidence: "verified"})
	}
	for _, decl := range node.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			add(d.Name.Name, "function", d.Pos(), d.End())
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				if ts, ok := spec.(*ast.TypeSpec); ok {
					add(ts.Name.Name, "type", ts.Pos(), ts.End())
				} else if vs, ok := spec.(*ast.ValueSpec); ok {
					for _, name := range vs.Names {
						add(name.Name, "value", name.Pos(), name.End())
					}
				}
			}
		}
	}
	for _, imp := range node.Imports {
		imports = append(imports, strings.Trim(imp.Path.Value, "\"`"))
	}
	return symbols, unique(imports)
}
func extractGeneric(path, content string) ([]domain.Symbol, []string) {
	s, i := extract(path, content, "generic")
	return s, i
}
func unique(in []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, v := range in {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

func ResolveImport(sourcePath, imported string, known map[string]bool) string {
	if imported == "" || strings.HasPrefix(imported, "http://") || strings.HasPrefix(imported, "https://") || !strings.HasPrefix(imported, ".") && !strings.HasPrefix(imported, "/") {
		return ""
	}
	base := filepath.ToSlash(filepath.Clean(filepath.Join(filepath.Dir(sourcePath), imported)))
	candidates := []string{base, base + ".go", base + ".ts", base + ".tsx", base + ".js", base + ".jsx", base + ".py", base + "/index.ts", base + "/index.js", base + "/__init__.py"}
	for _, c := range candidates {
		c = filepath.ToSlash(c)
		if known[c] {
			return c
		}
	}
	return ""
}

func FormatScanTime() string { return time.Now().UTC().Format(time.RFC3339Nano) }

// SafeProjectPath resolves a repository-relative path without traversing symlinks.
// It is used both during indexing and when reading source for a context package.
func SafeProjectPath(root, rel string) (string, error) {
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	clean := filepath.Clean(filepath.FromSlash(rel))
	if rel == "" || filepath.IsAbs(clean) || clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path must be a repository-relative file path")
	}
	current := rootAbs
	for _, part := range strings.Split(clean, string(filepath.Separator)) {
		if part == "" || part == "." {
			continue
		}
		current = filepath.Join(current, part)
		info, statErr := os.Lstat(current)
		if os.IsNotExist(statErr) {
			// A just-created final path is permitted; its existing parents have
			// already been checked for symlinks.
			return current, nil
		}
		if statErr != nil {
			return "", statErr
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("symlink traversal is not permitted: %s", rel)
		}
	}
	relative, err := filepath.Rel(rootAbs, current)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path escapes project root")
	}
	return current, nil
}

// ReadProjectFile reads an indexed file only if every path component is a real
// filesystem entry beneath the repository root.
func ReadProjectFile(root, rel string) ([]byte, error) {
	path, err := SafeProjectPath(root, rel)
	if err != nil {
		return nil, err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("source path is not a regular file")
	}
	return os.ReadFile(path)
}

// ScanOne indexes one changed path without traversing the rest of the repository.
func ScanOne(root, rel string) (*ScanFile, bool, error) {
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return nil, false, err
	}
	abs, err := SafeProjectPath(rootAbs, rel)
	if err != nil {
		if strings.Contains(err.Error(), "symlink traversal is not permitted") {
			return nil, false, nil
		}
		return nil, false, err
	}
	clean, err := filepath.Rel(rootAbs, abs)
	if err != nil {
		return nil, false, fmt.Errorf("path escapes project root")
	}
	rel = filepath.ToSlash(clean)
	if excludedDirectoryPath(rel) || matchesIgnore(rel, false, loadIgnore(rootAbs)) {
		return nil, false, nil
	}
	info, err := os.Lstat(abs)
	if os.IsNotExist(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 || security.IsSensitivePath(rel) || !isTextCandidate(rel) || info.Size() > 1_500_000 {
		return nil, false, nil
	}
	raw, err := os.ReadFile(abs)
	if err != nil {
		return nil, false, err
	}
	if !utf8.Valid(raw) || strings.ContainsRune(string(raw), 0) {
		return nil, false, nil
	}
	content := string(raw)
	redacted := security.Redact(content)
	if strings.Count(redacted, "[REDACTED]") > 12 {
		return nil, false, nil
	}
	f := &ScanFile{Record: domain.FileRecord{Path: rel, Language: languageFor(rel), Hash: fmt.Sprintf("%x", sha256.Sum256(raw)), Size: info.Size(), ModifiedAt: info.ModTime()}, Searchable: redacted}
	f.Symbols, f.Imports = extract(rel, content, f.Record.Language)
	return f, true, nil
}

// ModuleImportTarget resolves an import under the root module to one indexed file
// in the imported package. It is explicitly a package-level inferred edge.
func ModuleImportTarget(modulePath, imported string, known map[string]bool) string {
	if modulePath == "" || (imported != modulePath && !strings.HasPrefix(imported, strings.TrimSuffix(modulePath, "/")+"/")) {
		return ""
	}
	rel := strings.TrimPrefix(strings.TrimPrefix(imported, modulePath), "/")
	prefix := rel
	if prefix == "" {
		prefix = "."
	}
	var candidates []string
	for path := range known {
		dir := filepath.ToSlash(filepath.Dir(path))
		if prefix == "." && dir == "." || prefix != "." && dir == prefix {
			candidates = append(candidates, path)
		}
	}
	sort.Strings(candidates)
	if len(candidates) > 0 {
		return candidates[0]
	}
	return ""
}

func ModulePath(root string) string {
	b, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(b), "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) == 2 && fields[0] == "module" {
			return strings.Trim(fields[1], "\"'")
		}
	}
	return ""
}

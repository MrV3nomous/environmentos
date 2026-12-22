package command

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode"

	core "github.com/MrV3nomous/environment-os/internal/app"
	"github.com/MrV3nomous/environment-os/internal/httpapi"
	"github.com/MrV3nomous/environment-os/internal/mcp"
)

const Version = "1.0.0"

type CommandInfo struct {
	Name        string `json:"name"`
	Usage       string `json:"usage"`
	Description string `json:"description"`
	Category    string `json:"category"`
	LongRunning bool   `json:"longRunning,omitempty"`
}

type Suggestion struct {
	Text        string `json:"text"`
	Description string `json:"description"`
}

var commandCatalog = []CommandInfo{
	{Name: "rootograph", Usage: "rootograph [path]", Description: "Map and index a software project (Rootography)", Category: "Project"},
	{Name: "init", Usage: "init [path]", Description: "Register and index the current project", Category: "Project"},
	{Name: "add", Usage: "add <path>", Description: "Register another project", Category: "Project"},
	{Name: "list", Usage: "list", Description: "List registered projects", Category: "Project"},
	{Name: "projects", Usage: "projects", Description: "Alias for list", Category: "Project"},
	{Name: "select", Usage: "select <ID|PATH>", Description: "Select the active project in the desktop workspace", Category: "Project"},
	{Name: "status", Usage: "status [--project ID|PATH]", Description: "Show project status and Git state", Category: "Project"},
	{Name: "dashboard", Usage: "dashboard [--project ID|PATH]", Description: "Show the project dashboard", Category: "Project"},
	{Name: "profile", Usage: "profile [--project ID|PATH]", Description: "Inspect detected project metadata and dependencies", Category: "Project"},
	{Name: "scan", Usage: "scan [--project ID|PATH]", Description: "Reconcile the project index", Category: "Project"},
	{Name: "reconcile", Usage: "reconcile [--project ID|PATH]", Description: "Alias for scan", Category: "Project"},
	{Name: "search", Usage: "search <query>", Description: "Search indexed project content", Category: "Intelligence"},
	{Name: "context", Usage: "context <task or question>", Description: "Compile task-specific engineering context", Category: "Intelligence"},
	{Name: "symbols", Usage: "symbols [--project ID|PATH]", Description: "Inspect indexed code symbols", Category: "Intelligence"},
	{Name: "edges", Usage: "edges [--project ID|PATH]", Description: "Inspect inferred code relationships", Category: "Intelligence"},
	{Name: "memory", Usage: "memory add|list", Description: "Persist and inspect engineering knowledge", Category: "Memory"},
	{Name: "integration", Usage: "integration add|list|check", Description: "Configure and inspect integrations", Category: "Connections"},
	{Name: "connections", Usage: "connections add|list|check", Description: "Alias for integration", Category: "Connections"},
	{Name: "impact", Usage: "impact [--project ID|PATH]", Description: "Analyse changes and likely dependants", Category: "Changes"},
	{Name: "timeline", Usage: "timeline [--project ID|PATH]", Description: "View recorded project history", Category: "History"},
	{Name: "replay", Usage: "replay <revision>", Description: "Reconstruct captured context at a Git revision", Category: "History"},
	{Name: "watch", Usage: "watch [--project ID|PATH]", Description: "Watch and incrementally reindex a project", Category: "Runtime", LongRunning: true},
	{Name: "mcp", Usage: "mcp [config]", Description: "Start the stdio MCP server or print client configuration", Category: "Runtime", LongRunning: true},
	{Name: "serve", Usage: "serve [port]", Description: "Start the loopback HTTP API", Category: "Runtime", LongRunning: true},
	{Name: "doctor", Usage: "doctor", Description: "Check local prerequisites and storage health", Category: "System"},
	{Name: "version", Usage: "version", Description: "Print Environment OS version", Category: "System"},
	{Name: "help", Usage: "help [command]", Description: "Show command help", Category: "System"},
}

func Catalog() []CommandInfo {
	out := make([]CommandInfo, len(commandCatalog))
	copy(out, commandCatalog)
	return out
}

func Completions(input string) []Suggestion {
	trimmed := strings.TrimLeft(input, " \t\r\n")
	trailingSpace := len(trimmed) > 0 && unicode.IsSpace(rune(trimmed[len(trimmed)-1]))
	tokens, err := ParseLine(trimmed)
	if err != nil {
		return nil
	}
	prefix := ""
	base := tokens
	if !trailingSpace && len(tokens) > 0 {
		prefix = tokens[len(tokens)-1]
		base = tokens[:len(tokens)-1]
	}
	choices := make([]Suggestion, 0)
	if len(base) == 0 {
		for _, item := range commandCatalog {
			if strings.HasPrefix(item.Name, prefix) {
				choices = append(choices, Suggestion{Text: item.Name, Description: item.Description})
			}
		}
	} else {
		var options []string
		switch base[0] {
		case "memory":
			options = []string{"add", "list"}
		case "integration", "connections":
			options = []string{"add", "list", "check"}
		}
		for _, option := range options {
			if strings.HasPrefix(option, prefix) {
				choices = append(choices, Suggestion{Text: option, Description: base[0] + " subcommand"})
			}
		}
	}
	sort.SliceStable(choices, func(i, j int) bool { return choices[i].Text < choices[j].Text })
	return choices
}

// ParseLine tokenizes a single command line, preserving quoted arguments and spaces.
// Backslashes remain literal so quoted Windows paths are not damaged. This is a
// command-line lexer, not an operating-system shell and does not execute shell syntax.
func ParseLine(line string) ([]string, error) {
	var args []string
	var token strings.Builder
	var quote rune
	started := false
	for _, r := range line {
		if r == '\'' || r == '"' {
			if quote == 0 {
				quote = r
				started = true
				continue
			}
			if quote == r {
				quote = 0
				continue
			}
		}
		if unicode.IsSpace(r) && quote == 0 {
			if started {
				args = append(args, token.String())
				token.Reset()
				started = false
			}
			continue
		}
		token.WriteRune(r)
		started = true
	}
	if quote != 0 {
		return nil, errors.New("unclosed quote in command")
	}
	if started {
		args = append(args, token.String())
	}
	return args, nil
}

func RunCLI(ctx context.Context, args []string, in io.Reader, out, errOut io.Writer) error {
	if out == nil {
		out = io.Discard
	}
	if errOut == nil {
		errOut = io.Discard
	}
	if len(args) == 0 {
		writeUsage(out)
		return nil
	}
	first := args[0]
	if first == "version" || first == "--version" || first == "-v" {
		_, err := fmt.Fprintf(out, "Environment OS %s\n", Version)
		return err
	}
	if first == "help" {
		if len(args) > 1 {
			return writeCommandHelp(out, args[1])
		}
		writeUsage(out)
		return nil
	}
	if first == "--help" || first == "-h" {
		writeUsage(out)
		return nil
	}
	engine, err := core.OpenDefault()
	if err != nil {
		return err
	}
	defer engine.Close()
	return ExecuteArgs(ctx, engine, "", args, in, out, errOut, nil)
}

func ExecuteLine(ctx context.Context, engine *core.Engine, defaultProject, line string, in io.Reader, out, errOut io.Writer, onProjectSelected func(string)) error {
	args, err := ParseLine(line)
	if err != nil {
		return err
	}
	return ExecuteArgs(ctx, engine, defaultProject, args, in, out, errOut, onProjectSelected)
}

func ExecuteArgs(ctx context.Context, engine *core.Engine, defaultProject string, args []string, in io.Reader, out, errOut io.Writer, onProjectSelected func(string)) error {
	if out == nil {
		out = io.Discard
	}
	if errOut == nil {
		errOut = io.Discard
	}
	if len(args) == 0 {
		writeUsage(out)
		return nil
	}
	projectArg, remaining, err := extractOption(args, "--project")
	if err != nil {
		return err
	}
	if projectArg == "" {
		projectArg = defaultProject
	}
	if len(remaining) == 0 {
		writeUsage(out)
		return nil
	}
	cmd := remaining[0]
	remaining = remaining[1:]
	if projectOverride, rest, optionErr := extractOption(remaining, "--project"); optionErr != nil {
		return optionErr
	} else if projectOverride != "" {
		projectArg = projectOverride
		remaining = rest
	}

	if cmd == "--help" || cmd == "-h" || cmd == "help" {
		if len(remaining) == 0 {
			writeUsage(out)
			return nil
		}
		return writeCommandHelp(out, remaining[0])
	}
	if cmd == "version" || cmd == "--version" || cmd == "-v" {
		_, err := fmt.Fprintf(out, "Environment OS %s\n", Version)
		return err
	}
	if !isKnownCommand(cmd) {
		return fmt.Errorf("unknown command %q; run `help` to see available commands", cmd)
	}
	if engine == nil {
		return errors.New("Environment OS engine is not ready")
	}

	switch cmd {
	case "rootograph", "init", "add":
		root := "."
		if len(remaining) > 0 {
			root = remaining[0]
		}
		if cmd == "add" && len(remaining) == 0 {
			return errors.New("usage: environment-os add <path>")
		}
		project, addErr := engine.AddProject(root)
		if addErr != nil {
			return addErr
		}
		if _, writeErr := fmt.Fprintf(out, "Rootographed %s (%s)\n", project.Name, project.ID); writeErr != nil {
			return writeErr
		}
		result, scanErr := scanProjectWithProgress(ctx, engine, project.ID, out)
		if scanErr != nil {
			return scanErr
		}
		if onProjectSelected != nil {
			onProjectSelected(project.ID)
		}
		return writeJSON(out, result)

	case "list", "projects":
		projects, listErr := engine.Projects()
		if listErr != nil {
			return listErr
		}
		return writeJSON(out, projects)

	case "select":
		if len(remaining) == 0 {
			return errors.New("usage: environment-os select <ID|PATH>")
		}
		project, resolveErr := engine.ResolveProject(remaining[0])
		if resolveErr != nil {
			return resolveErr
		}
		if onProjectSelected != nil {
			onProjectSelected(project.ID)
		}
		return writeJSON(out, project)

	case "status", "dashboard":
		project, resolveErr := engine.ResolveProject(projectArg)
		if resolveErr != nil {
			return resolveErr
		}
		dashboard, dashErr := engine.Dashboard(project.ID)
		if dashErr != nil {
			return dashErr
		}
		return writeJSON(out, dashboard)

	case "profile":
		project, resolveErr := engine.ResolveProject(projectArg)
		if resolveErr != nil {
			return resolveErr
		}
		profile, profileErr := engine.ProjectProfile(project.ID)
		if profileErr != nil {
			return profileErr
		}
		return writeJSON(out, profile)

	case "scan", "reconcile":
		project, resolveErr := engine.ResolveProject(projectArg)
		if resolveErr != nil {
			return resolveErr
		}
		result, scanErr := scanProjectWithProgress(ctx, engine, project.ID, out)
		if scanErr != nil {
			return scanErr
		}
		return writeJSON(out, result)

	case "search":
		if len(remaining) == 0 {
			return errors.New("usage: environment-os search <query>")
		}
		project, resolveErr := engine.ResolveProject(projectArg)
		if resolveErr != nil {
			return resolveErr
		}
		hits, searchErr := engine.Search(project.ID, strings.Join(remaining, " "), 20)
		if searchErr != nil {
			return searchErr
		}
		return writeJSON(out, hits)

	case "context":
		if len(remaining) == 0 {
			return errors.New("usage: environment-os context <task or question>")
		}
		project, resolveErr := engine.ResolveProject(projectArg)
		if resolveErr != nil {
			return resolveErr
		}
		result, contextErr := engine.BuildContext(project.ID, strings.Join(remaining, " "), 8)
		if contextErr != nil {
			return contextErr
		}
		return writeContext(out, result)

	case "symbols":
		project, resolveErr := engine.ResolveProject(projectArg)
		if resolveErr != nil {
			return resolveErr
		}
		items, symbolsErr := engine.Symbols(project.ID, 300)
		if symbolsErr != nil {
			return symbolsErr
		}
		return writeJSON(out, items)

	case "edges":
		project, resolveErr := engine.ResolveProject(projectArg)
		if resolveErr != nil {
			return resolveErr
		}
		items, edgesErr := engine.Edges(project.ID)
		if edgesErr != nil {
			return edgesErr
		}
		return writeJSON(out, items)

	case "memory":
		return memoryCommand(engine, projectArg, remaining, out, errOut)

	case "integration", "connections":
		return integrationCommand(ctx, engine, projectArg, remaining, in, out, errOut)

	case "impact":
		project, resolveErr := engine.ResolveProject(projectArg)
		if resolveErr != nil {
			return resolveErr
		}
		result, impactErr := engine.Impact(project.ID)
		if impactErr != nil {
			return impactErr
		}
		return writeJSON(out, result)

	case "timeline":
		project, resolveErr := engine.ResolveProject(projectArg)
		if resolveErr != nil {
			return resolveErr
		}
		result, timelineErr := engine.Timeline(project.ID, 100)
		if timelineErr != nil {
			return timelineErr
		}
		return writeJSON(out, result)

	case "replay":
		if len(remaining) == 0 {
			return errors.New("usage: environment-os replay <git-revision>")
		}
		project, resolveErr := engine.ResolveProject(projectArg)
		if resolveErr != nil {
			return resolveErr
		}
		result, replayErr := engine.Replay(project.ID, remaining[0])
		if replayErr != nil {
			return replayErr
		}
		return writeJSON(out, result)

	case "watch":
		project, resolveErr := engine.ResolveProject(projectArg)
		if resolveErr != nil {
			return resolveErr
		}
		if onProjectSelected != nil {
			_, writeErr := fmt.Fprintf(out, "The desktop workspace is already watching %s and reconciling file changes.\n", project.RootPath)
			return writeErr
		}
		if _, writeErr := fmt.Fprintf(out, "Watching %s. Stop the command to end the watcher.\n", project.RootPath); writeErr != nil {
			return writeErr
		}
		return engine.WatchProject(ctx, project.ID)

	case "mcp":
		if len(remaining) > 0 && remaining[0] == "config" {
			executable, executableErr := os.Executable()
			if executableErr != nil {
				return executableErr
			}
			candidate := filepath.Join(filepath.Dir(executable), "environment-os.exe")
			if _, statErr := os.Stat(candidate); statErr == nil {
				executable = candidate
			}
			config := map[string]any{"mcpServers": map[string]any{"environment-os": map[string]any{"command": filepath.Clean(executable), "args": []string{"mcp"}}}}
			return writeJSON(out, config)
		}
		if in == nil {
			return errors.New("MCP stdio needs a connected stdin/stdout transport. Run `environment-os mcp` from the standalone CLI, or use `mcp config` to print its client configuration.")
		}
		return withProjectWatchers(ctx, engine, func() error { return mcp.New(engine, in, out).Run(ctx) })

	case "serve":
		port := 47832
		if len(remaining) > 0 {
			parsed, parseErr := strconv.Atoi(remaining[0])
			if parseErr != nil || parsed < 1 || parsed > 65535 {
				return errors.New("serve port must be an integer between 1 and 65535")
			}
			port = parsed
		}
		if _, writeErr := fmt.Fprintf(out, "Environment OS API listening on 127.0.0.1:%d\n", port); writeErr != nil {
			return writeErr
		}
		server := httpapi.Server{Engine: engine}
		if onProjectSelected != nil {
			return server.Listen(ctx, port)
		}
		return withProjectWatchers(ctx, engine, func() error { return server.Listen(ctx, port) })

	case "doctor":
		_, _ = fmt.Fprintf(out, "Environment OS %s\n", Version)
		health := map[string]any{"engine": engine.Health(), "gitAvailable": false}
		if _, lookErr := exec.LookPath("git"); lookErr == nil {
			health["gitAvailable"] = true
		}
		return writeJSON(out, health)

	default:
		return fmt.Errorf("unknown command %q; run `help` to see available commands", cmd)
	}
}

func scanProjectWithProgress(ctx context.Context, engine *core.Engine, projectID string, out io.Writer) (map[string]any, error) {
	return engine.ScanProjectWithProgress(ctx, projectID, func(progress core.ScanProgress) {
		if progress.Error != "" {
			_, _ = fmt.Fprintf(out, "[error] %s\n", progress.Error)
			return
		}
		_, _ = fmt.Fprintf(out, "[%s] %s\n", progress.Phase, progress.Message)
	})
}

func isKnownCommand(name string) bool {
	for _, item := range commandCatalog {
		if item.Name == name {
			return true
		}
	}
	return false
}

func extractOption(args []string, name string) (string, []string, error) {
	value := ""
	out := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		if args[i] == name {
			if i+1 >= len(args) {
				return "", nil, fmt.Errorf("%s requires an ID or path", name)
			}
			value = args[i+1]
			i++
			continue
		}
		if strings.HasPrefix(args[i], name+"=") {
			value = strings.TrimPrefix(args[i], name+"=")
			if value == "" {
				return "", nil, fmt.Errorf("%s requires an ID or path", name)
			}
			continue
		}
		out = append(out, args[i])
	}
	return value, out, nil
}

func memoryCommand(engine *core.Engine, projectArg string, args []string, out, errOut io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: environment-os memory add|list")
	}
	project, err := engine.ResolveProject(projectArg)
	if err != nil {
		return err
	}
	switch args[0] {
	case "list":
		items, listErr := engine.Memories(project.ID, 100)
		if listErr != nil {
			return listErr
		}
		return writeJSON(out, items)
	case "add":
		fs := flag.NewFlagSet("memory add", flag.ContinueOnError)
		fs.SetOutput(errOut)
		title := fs.String("title", "", "Memory title")
		content := fs.String("content", "", "Memory content")
		kind := fs.String("kind", "decision", "decision, constraint, convention, lesson, unresolved")
		trust := fs.String("trust", "human", "human or proposed")
		source := fs.String("source", "", "Source file path")
		confidence := fs.Float64("confidence", 0.9, "Confidence 0..1")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if strings.TrimSpace(*title) == "" || strings.TrimSpace(*content) == "" {
			return errors.New("memory add requires --title and --content")
		}
		item, addErr := engine.AddMemory(project.ID, *title, *content, *kind, *trust, "created via Environment OS command mode", *source, *confidence)
		if addErr != nil {
			return addErr
		}
		return writeJSON(out, item)
	default:
		return fmt.Errorf("unknown memory command %q", args[0])
	}
}

func integrationCommand(ctx context.Context, engine *core.Engine, projectArg string, args []string, in io.Reader, out, errOut io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: integration add|list|check")
	}
	project, err := engine.ResolveProject(projectArg)
	if err != nil {
		return err
	}
	switch args[0] {
	case "list":
		items, listErr := engine.Integrations(project.ID)
		if listErr != nil {
			return listErr
		}
		return writeJSON(out, items)
	case "check":
		if len(args) > 1 {
			result, checkErr := engine.CheckIntegration(ctx, project.ID, args[1])
			if checkErr != nil {
				return checkErr
			}
			return writeJSON(out, result)
		}
		items, checkErr := engine.CheckIntegrations(ctx, project.ID)
		if checkErr != nil {
			return checkErr
		}
		return writeJSON(out, items)
	case "add":
		if len(args) < 2 {
			return errors.New("usage: integration add <github|postgres|docker|supabase> [--repo owner/name]")
		}
		fs := flag.NewFlagSet("integration add", flag.ContinueOnError)
		fs.SetOutput(errOut)
		repo := fs.String("repo", "", "GitHub owner/name")
		name := fs.String("name", "", "Display name")
		if err := fs.Parse(args[2:]); err != nil {
			return err
		}
		config := map[string]string{}
		if *repo != "" {
			config["repo"] = *repo
		}
		item, addErr := engine.AddIntegration(project.ID, args[1], *name, config)
		if addErr != nil {
			return addErr
		}
		return writeJSON(out, item)
	default:
		return fmt.Errorf("unknown integration command %q", args[0])
	}
}

func withProjectWatchers(ctx context.Context, engine *core.Engine, runService func() error) error {
	projects, err := engine.Projects()
	if err != nil {
		return err
	}
	watchCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	var watchers sync.WaitGroup
	for _, project := range projects {
		id := project.ID
		watchers.Add(1)
		go func() {
			defer watchers.Done()
			if watchErr := engine.WatchProject(watchCtx, id); watchErr != nil && watchCtx.Err() == nil {
				_ = engine.RecordEvent(id, "watcher.error", "Project watcher stopped", map[string]any{"message": watchErr.Error()}, "verified", "")
			}
		}()
	}
	serviceErr := runService()
	cancel()
	watchers.Wait()
	return serviceErr
}

func writeJSON(out io.Writer, value any) error {
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

func writeContext(out io.Writer, result core.ContextResult) error {
	if _, err := fmt.Fprintf(out, "# Context for %s\n\nTask: %s\nBranch: %s\nRevision: %s\nApprox. tokens: %d\n", result.Project.Name, result.Query, result.Branch, result.Revision, result.ApproxTokens); err != nil {
		return err
	}
	for _, warning := range result.Warnings {
		if _, err := fmt.Fprintf(out, "\nWarning: %s\n", warning); err != nil {
			return err
		}
	}
	for _, memory := range result.Memories {
		if _, err := fmt.Fprintf(out, "\n## Memory: %s [%s / %s]\n%s\n", memory.Title, memory.Kind, memory.Trust, memory.Content); err != nil {
			return err
		}
	}
	for _, item := range result.Items {
		if _, err := fmt.Fprintf(out, "\n## %s (lines %d-%d; %s)\nReason: %s\n```\n%s\n```\n", item.Path, item.LineStart, item.LineEnd, item.Trust, item.Reason, item.Content); err != nil {
			return err
		}
	}
	return nil
}

func writeUsage(out io.Writer) {
	_, _ = fmt.Fprintln(out, "Environment OS - Rootography and project intelligence")
	_, _ = fmt.Fprintln(out, "")
	for _, item := range commandCatalog {
		_, _ = fmt.Fprintf(out, "  %-38s %s\n", item.Usage, item.Description)
	}
	_, _ = fmt.Fprintln(out, "")
	_, _ = fmt.Fprintln(out, "Global option: --project ID|PATH")
	_, _ = fmt.Fprintln(out, "Command mode runs Environment OS commands only; it does not execute arbitrary OS shell commands.")
}

func writeCommandHelp(out io.Writer, name string) error {
	for _, item := range commandCatalog {
		if item.Name == name {
			_, err := fmt.Fprintf(out, "%s\n%s\n", item.Usage, item.Description)
			return err
		}
	}
	return fmt.Errorf("unknown command %q", name)
}

package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"sync"
	"syscall"

	"github.com/MrV3nomous/environment-os/internal/app"
	"github.com/MrV3nomous/environment-os/internal/httpapi"
	"github.com/MrV3nomous/environment-os/internal/mcp"
)

const version = "1.0.0"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "environment-os:", err)
		os.Exit(1)
	}
}
func run(args []string) error {
	if len(args) == 0 {
		usage()
		return nil
	}
	projectArg, args := extractOption(args, "--project")
	if len(args) == 0 {
		usage()
		return nil
	}
	if args[0] == "version" || args[0] == "--version" || args[0] == "-v" {
		fmt.Println("Environment OS", version)
		return nil
	}
	if args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		usage()
		return nil
	}
	engine, err := app.OpenDefault()
	if err != nil {
		return err
	}
	defer engine.Close()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	cmd := args[0]
	args = args[1:]
	if selectedProject, remaining := extractOption(args, "--project"); selectedProject != "" {
		projectArg = selectedProject
		args = remaining
	}
	switch cmd {
	case "version", "--version", "-v":
		fmt.Println("Environment OS", version)
		return nil
	case "help", "--help", "-h":
		usage()
		return nil
	case "init":
		root := "."
		if len(args) > 0 {
			root = args[0]
		}
		p, err := engine.AddProject(root)
		if err != nil {
			return err
		}
		fmt.Printf("Registered %s (%s)\n", p.Name, p.ID)
		res, err := engine.ScanProject(ctx, p.ID)
		if err != nil {
			return err
		}
		printJSON(res)
		return nil
	case "add":
		if len(args) == 0 {
			return errors.New("usage: environment-os add <path>")
		}
		p, err := engine.AddProject(args[0])
		if err != nil {
			return err
		}
		fmt.Printf("Registered %s (%s)\n", p.Name, p.ID)
		res, err := engine.ScanProject(ctx, p.ID)
		if err != nil {
			return err
		}
		printJSON(res)
		return nil
	case "list":
		ps, err := engine.Projects()
		if err != nil {
			return err
		}
		printJSON(ps)
		return nil
	case "status":
		p, err := engine.ResolveProject(projectArg)
		if err != nil {
			return err
		}
		d, err := engine.Dashboard(p.ID)
		if err != nil {
			return err
		}
		printJSON(d)
		return nil
	case "scan":
		p, err := engine.ResolveProject(projectArg)
		if err != nil {
			return err
		}
		res, err := engine.ScanProject(ctx, p.ID)
		if err != nil {
			return err
		}
		printJSON(res)
		return nil
	case "search":
		if len(args) == 0 {
			return errors.New("usage: environment-os search <query>")
		}
		p, err := engine.ResolveProject(projectArg)
		if err != nil {
			return err
		}
		hits, err := engine.Search(p.ID, strings.Join(args, " "), 20)
		if err != nil {
			return err
		}
		printJSON(hits)
		return nil
	case "context":
		if len(args) == 0 {
			return errors.New("usage: environment-os context <task or question>")
		}
		p, err := engine.ResolveProject(projectArg)
		if err != nil {
			return err
		}
		r, err := engine.BuildContext(p.ID, strings.Join(args, " "), 8)
		if err != nil {
			return err
		}
		printContext(r)
		return nil
	case "memory":
		return memoryCommand(engine, projectArg, args)
	case "integration":
		return integrationCommand(ctx, engine, projectArg, args)
	case "impact":
		p, err := engine.ResolveProject(projectArg)
		if err != nil {
			return err
		}
		v, err := engine.Impact(p.ID)
		if err != nil {
			return err
		}
		printJSON(v)
		return nil
	case "timeline":
		p, err := engine.ResolveProject(projectArg)
		if err != nil {
			return err
		}
		v, err := engine.Timeline(p.ID, 50)
		if err != nil {
			return err
		}
		printJSON(v)
		return nil
	case "replay":
		if len(args) == 0 {
			return errors.New("usage: environment-os replay <git-revision>")
		}
		p, err := engine.ResolveProject(projectArg)
		if err != nil {
			return err
		}
		v, err := engine.Replay(p.ID, args[0])
		if err != nil {
			return err
		}
		printJSON(v)
		return nil
	case "mcp":
		return withProjectWatchers(ctx, engine, func() error {
			return mcp.New(engine, os.Stdin, os.Stdout).Run(ctx)
		})
	case "serve":
		port := 47832
		if len(args) > 0 {
			_, _ = fmt.Sscan(args[0], &port)
		}
		return withProjectWatchers(ctx, engine, func() error {
			return (httpapi.Server{Engine: engine}).Listen(ctx, port)
		})
	case "watch":
		p, err := engine.ResolveProject(projectArg)
		if err != nil {
			return err
		}
		fmt.Printf("Watching %s. Press Ctrl+C to stop.\n", p.RootPath)
		return engine.WatchProject(ctx, p.ID)
	case "doctor":
		fmt.Println("Environment OS", version)
		printJSON(engine.Health())
		if _, err := os.Stat("."); err != nil {
			return err
		}
		if _, err := execLookPath("git"); err != nil {
			fmt.Fprintln(os.Stderr, "warning: Git executable not found")
		}
		return nil
	default:
		usage()
		return fmt.Errorf("unknown command %q", cmd)
	}
}
func extractOption(args []string, name string) (string, []string) {
	var value string
	out := []string{}
	for i := 0; i < len(args); i++ {
		if args[i] == name && i+1 < len(args) {
			value = args[i+1]
			i++
			continue
		}
		if strings.HasPrefix(args[i], name+"=") {
			value = strings.TrimPrefix(args[i], name+"=")
			continue
		}
		out = append(out, args[i])
	}
	return value, out
}
func memoryCommand(e *app.Engine, project string, args []string) error {
	if len(args) == 0 {
		return errors.New("usage: environment-os memory add|list")
	}
	p, err := e.ResolveProject(project)
	if err != nil {
		return err
	}
	switch args[0] {
	case "list":
		v, err := e.Memories(p.ID, 100)
		if err != nil {
			return err
		}
		printJSON(v)
		return nil
	case "add":
		fs := flag.NewFlagSet("memory add", flag.ContinueOnError)
		title := fs.String("title", "", "Memory title")
		content := fs.String("content", "", "Memory content")
		kind := fs.String("kind", "decision", "decision, constraint, convention, lesson, unresolved")
		trust := fs.String("trust", "human", "human or proposed")
		source := fs.String("source", "", "Source file path")
		confidence := fs.Float64("confidence", 0.9, "Confidence 0..1")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		m, err := e.AddMemory(p.ID, *title, *content, *kind, *trust, "created via CLI", *source, *confidence)
		if err != nil {
			return err
		}
		printJSON(m)
		return nil
	default:
		return fmt.Errorf("unknown memory command %q", args[0])
	}
}
func integrationCommand(ctx context.Context, e *app.Engine, project string, args []string) error {
	if len(args) == 0 {
		return errors.New("usage: environment-os integration add|list|check")
	}
	p, err := e.ResolveProject(project)
	if err != nil {
		return err
	}
	switch args[0] {
	case "list":
		v, err := e.Integrations(p.ID)
		if err != nil {
			return err
		}
		printJSON(v)
		return nil
	case "check":
		v, err := e.CheckIntegrations(ctx, p.ID)
		if err != nil {
			return err
		}
		printJSON(v)
		return nil
	case "add":
		if len(args) < 2 {
			return errors.New("usage: environment-os integration add <github|postgres|docker|supabase> [--repo owner/name]")
		}
		fs := flag.NewFlagSet("integration add", flag.ContinueOnError)
		repo := fs.String("repo", "", "GitHub owner/name")
		name := fs.String("name", "", "Display name")
		if err := fs.Parse(args[2:]); err != nil {
			return err
		}
		config := map[string]string{}
		if *repo != "" {
			config["repo"] = *repo
		}
		v, err := e.AddIntegration(p.ID, args[1], *name, config)
		if err != nil {
			return err
		}
		printJSON(v)
		return nil
	default:
		return fmt.Errorf("unknown integration command %q", args[0])
	}
}
func withProjectWatchers(ctx context.Context, engine *app.Engine, runService func() error) error {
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
			if err := engine.WatchProject(watchCtx, id); err != nil && watchCtx.Err() == nil {
				_ = engine.RecordEvent(id, "watcher.error", "Project watcher stopped", map[string]any{"message": err.Error()}, "verified", "")
			}
		}()
	}
	serviceErr := runService()
	cancel()
	watchers.Wait()
	return serviceErr
}

func printJSON(v any) { enc := json.NewEncoder(os.Stdout); enc.SetIndent("", "  "); _ = enc.Encode(v) }
func printContext(r app.ContextResult) {
	fmt.Printf("# Context for %s\n\nTask: %s\nBranch: %s\nRevision: %s\nApprox. tokens: %d\n", r.Project.Name, r.Query, r.Branch, r.Revision, r.ApproxTokens)
	for _, w := range r.Warnings {
		fmt.Printf("\nWarning: %s\n", w)
	}
	for _, m := range r.Memories {
		fmt.Printf("\n## Memory: %s [%s / %s]\n%s\n", m.Title, m.Kind, m.Trust, m.Content)
	}
	for _, item := range r.Items {
		fmt.Printf("\n## %s (lines %d-%d; %s)\nReason: %s\n```\n%s\n```\n", item.Path, item.LineStart, item.LineEnd, item.Trust, item.Reason, item.Content)
	}
}
func usage() {
	fmt.Print(`Environment OS — persistent project intelligence

Commands:
  init [path]                   Register and index a project (default: current directory)
  add <path>                    Register another project
  list                          List registered projects
  status [--project ID|PATH]    Project dashboard and Git state
  scan [--project ID|PATH]      Reconcile the complete project index
  search <query>                Search indexed project content
  context <task>                Compile fresh task-specific context
  memory add|list               Persist and inspect engineering knowledge
  integration add|list|check    Configure and inspect read-only integrations
  impact                        Analyse uncommitted changes and likely dependants
  timeline                      View recorded project history
  replay <revision>             Reconstruct captured context at a Git revision
  watch                         Watch filesystem changes and incrementally reindex
  mcp                           Start MCP plus project watchers for AI agents
  serve [port]                  Start the loopback-only API plus project watchers
  doctor                        Check local prerequisites and storage health
  version                       Print version

Global option: --project ID|PATH
`)
}
func execLookPath(name string) (string, error) { return exec.LookPath(name) }

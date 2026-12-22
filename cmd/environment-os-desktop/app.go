package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"

	core "github.com/MrV3nomous/environment-os/internal/app"
	cmdregistry "github.com/MrV3nomous/environment-os/internal/command"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx             context.Context
	engine          *core.Engine
	currentProject  string
	mu              sync.RWMutex
	cancel          context.CancelFunc
	watchCtx        context.Context
	watchers        sync.WaitGroup
	watching        map[string]bool
	terminalMu      sync.Mutex
	terminalJobs    map[string]context.CancelFunc
	terminalWG      sync.WaitGroup
	terminalSeq     atomic.Uint64
	terminalClosing bool
}

func NewApp() *App { return &App{} }
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.watching = make(map[string]bool)
	a.terminalJobs = make(map[string]context.CancelFunc)
	eng, err := core.OpenDefault()
	if err != nil {
		return
	}
	a.engine = eng
	a.watchCtx, a.cancel = context.WithCancel(ctx)
	projects, _ := eng.Projects()
	if len(projects) > 0 {
		a.currentProject = projects[0].ID
	}
	for _, p := range projects {
		a.startWatching(p.ID)
	}
}
func (a *App) shutdown(ctx context.Context) {
	if a.cancel != nil {
		a.cancel()
	}
	a.terminalMu.Lock()
	a.terminalClosing = true
	for _, stopJob := range a.terminalJobs {
		stopJob()
	}
	a.terminalMu.Unlock()
	a.watchers.Wait()
	a.terminalWG.Wait()
	if a.engine != nil {
		_ = a.engine.Close()
	}
}
func (a *App) requireEngine() (*core.Engine, error) {
	if a.engine == nil {
		return nil, errors.New("Environment OS engine is not ready")
	}
	return a.engine, nil
}
func (a *App) ListProjects() ([]core.Project, error) {
	e, err := a.requireEngine()
	if err != nil {
		return nil, err
	}
	return e.Projects()
}
func (a *App) CurrentProject() string { a.mu.RLock(); defer a.mu.RUnlock(); return a.currentProject }
func (a *App) SelectProject(id string) error {
	e, err := a.requireEngine()
	if err != nil {
		return err
	}
	if _, err = e.Project(id); err != nil {
		return err
	}
	a.mu.Lock()
	a.currentProject = id
	a.mu.Unlock()
	return nil
}
func (a *App) OpenProject() (core.Project, error) {
	e, err := a.requireEngine()
	if err != nil {
		return core.Project{}, err
	}
	path, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: "Open a software project"})
	if err != nil {
		return core.Project{}, err
	}
	if path == "" {
		return core.Project{}, nil
	}
	p, err := e.AddProject(path)
	if err != nil {
		return p, err
	}
	_, err = a.scanProject(p.ID)
	if err != nil {
		return p, err
	}
	a.mu.Lock()
	a.currentProject = p.ID
	a.mu.Unlock()
	a.startWatching(p.ID)
	return p, nil
}

func (a *App) startWatching(projectID string) {
	a.mu.Lock()
	if a.watching[projectID] || a.engine == nil || a.watchCtx == nil || a.watchCtx.Err() != nil {
		a.mu.Unlock()
		return
	}
	a.watching[projectID] = true
	engine, watchCtx := a.engine, a.watchCtx
	a.watchers.Add(1)
	a.mu.Unlock()
	go func() {
		defer a.watchers.Done()
		defer func() {
			a.mu.Lock()
			delete(a.watching, projectID)
			a.mu.Unlock()
		}()
		if err := engine.WatchProject(watchCtx, projectID); err != nil && watchCtx.Err() == nil {
			_ = engine.RecordEvent(projectID, "watcher.error", "Project watcher stopped", map[string]any{"message": err.Error()}, "verified", "")
		}
	}()
}
func (a *App) Dashboard() (core.Dashboard, error) {
	e, err := a.requireEngine()
	if err != nil {
		return core.Dashboard{}, err
	}
	return e.Dashboard(a.CurrentProject())
}
func (a *App) scanProject(projectID string) (map[string]any, error) {
	e, err := a.requireEngine()
	if err != nil {
		return nil, err
	}

	report := func(progress core.ScanProgress) {
		runtime.EventsEmit(a.ctx, "environmentos:reconcile", progress)
	}

	result, err := e.ScanProjectWithProgress(a.ctx, projectID, report)
	if err != nil {
		report(core.ScanProgress{
			Phase:   "failed",
			Message: "Reconciliation stopped",
			Error:   err.Error(),
		})
		return nil, err
	}

	return result, nil
}
func (a *App) ScanNow() (map[string]any, error) {
	e, err := a.requireEngine()
	if err != nil {
		return nil, err
	}
	p, err := e.ResolveProject(a.CurrentProject())
	if err != nil {
		return nil, err
	}
	return a.scanProject(p.ID)
}
func (a *App) Search(query string) ([]core.SearchHit, error) {
	e, err := a.requireEngine()
	if err != nil {
		return nil, err
	}
	p, err := e.ResolveProject(a.CurrentProject())
	if err != nil {
		return nil, err
	}
	return e.Search(p.ID, query, 20)
}
func (a *App) BuildContext(query string) (core.ContextResult, error) {
	e, err := a.requireEngine()
	if err != nil {
		return core.ContextResult{}, err
	}
	p, err := e.ResolveProject(a.CurrentProject())
	if err != nil {
		return core.ContextResult{}, err
	}
	return e.BuildContext(p.ID, query, 8)
}
func (a *App) AddMemory(title, content, kind string) (core.Memory, error) {
	e, err := a.requireEngine()
	if err != nil {
		return core.Memory{}, err
	}
	p, err := e.ResolveProject(a.CurrentProject())
	if err != nil {
		return core.Memory{}, err
	}
	return e.AddMemory(p.ID, title, content, kind, "human", "entered in desktop app", "", 0.95)
}
func (a *App) Memories() ([]core.Memory, error) {
	e, err := a.requireEngine()
	if err != nil {
		return nil, err
	}
	p, err := e.ResolveProject(a.CurrentProject())
	if err != nil {
		return nil, err
	}
	return e.Memories(p.ID, 100)
}
func (a *App) AddIntegration(provider, repo string) (core.Integration, error) {
	e, err := a.requireEngine()
	if err != nil {
		return core.Integration{}, err
	}
	p, err := e.ResolveProject(a.CurrentProject())
	if err != nil {
		return core.Integration{}, err
	}
	cfg := map[string]string{}
	if repo != "" {
		cfg["repo"] = repo
	}
	return e.AddIntegration(p.ID, provider, "default", cfg)
}
func (a *App) CheckIntegration(provider string) (core.IntegrationResult, error) {
	e, err := a.requireEngine()
	if err != nil {
		return core.IntegrationResult{}, err
	}

	p, err := e.ResolveProject(a.CurrentProject())
	if err != nil {
		return core.IntegrationResult{}, err
	}

	return e.CheckIntegration(a.ctx, p.ID, provider)
}
func (a *App) CheckIntegrations() ([]core.IntegrationResult, error) {
	e, err := a.requireEngine()
	if err != nil {
		return nil, err
	}
	p, err := e.ResolveProject(a.CurrentProject())
	if err != nil {
		return nil, err
	}
	return e.CheckIntegrations(a.ctx, p.ID)
}
func (a *App) Integrations() ([]core.Integration, error) {
	e, err := a.requireEngine()
	if err != nil {
		return nil, err
	}
	p, err := e.ResolveProject(a.CurrentProject())
	if err != nil {
		return nil, err
	}
	return e.Integrations(p.ID)
}
func (a *App) Impact() (core.ImpactReport, error) {
	e, err := a.requireEngine()
	if err != nil {
		return core.ImpactReport{}, err
	}
	p, err := e.ResolveProject(a.CurrentProject())
	if err != nil {
		return core.ImpactReport{}, err
	}
	return e.Impact(p.ID)
}
func (a *App) Timeline() ([]core.Event, error) {
	e, err := a.requireEngine()
	if err != nil {
		return nil, err
	}
	p, err := e.ResolveProject(a.CurrentProject())
	if err != nil {
		return nil, err
	}
	return e.Timeline(p.ID, 100)
}
func (a *App) Replay(revision string) (core.ReplayResult, error) {
	e, err := a.requireEngine()
	if err != nil {
		return core.ReplayResult{}, err
	}
	p, err := e.ResolveProject(a.CurrentProject())
	if err != nil {
		return core.ReplayResult{}, err
	}
	return e.Replay(p.ID, revision)
}
func (a *App) Symbols() ([]core.Symbol, error) {
	e, err := a.requireEngine()
	if err != nil {
		return nil, err
	}
	p, err := e.ResolveProject(a.CurrentProject())
	if err != nil {
		return nil, err
	}
	return e.Symbols(p.ID, 300)
}
func (a *App) Edges() ([]core.Edge, error) {
	e, err := a.requireEngine()
	if err != nil {
		return nil, err
	}
	p, err := e.ResolveProject(a.CurrentProject())
	if err != nil {
		return nil, err
	}
	return e.Edges(p.ID)
}
func (a *App) ProjectProfile() (core.ProjectProfile, error) {
	e, err := a.requireEngine()
	if err != nil {
		return core.ProjectProfile{}, err
	}

	projectID := a.CurrentProject()
	if projectID == "" {
		projects, projectErr := e.Projects()
		if projectErr != nil {
			return core.ProjectProfile{}, projectErr
		}
		if len(projects) == 1 {
			projectID = projects[0].ID
		}
	}

	if projectID == "" {
		return core.ProjectProfile{}, errors.New("no project selected")
	}

	return e.ProjectProfile(projectID)
}
func (a *App) MCPConfig() string {
	command := "environment-os"
	if os.PathSeparator == '\\' {
		command = "environment-os.exe"
	}
	if found, err := exec.LookPath(command); err == nil {
		command = found
	} else if desktopExe, exeErr := os.Executable(); exeErr == nil {
		candidate := filepath.Join(filepath.Dir(desktopExe), command)
		if _, statErr := os.Stat(candidate); statErr == nil {
			command = candidate
		}
	}
	return fmt.Sprintf("{\n  \"mcpServers\": {\n    \"environment-os\": {\n      \"command\": %q,\n      \"args\": [\"mcp\"]\n    }\n  }\n}", filepath.Clean(command))
}

type terminalEventWriter struct {
	app   *App
	jobID string
}

func (w terminalEventWriter) Write(data []byte) (int, error) {
	if len(data) == 0 {
		return 0, nil
	}
	if w.app != nil && w.app.ctx != nil {
		runtime.EventsEmit(w.app.ctx, "environmentos:command:output", map[string]any{
			"jobId": w.jobID,
			"chunk": string(data),
		})
	}
	return len(data), nil
}

func (a *App) CommandCatalog() []cmdregistry.CommandInfo {
	return cmdregistry.Catalog()
}

func (a *App) CommandCompletions(input string) []cmdregistry.Suggestion {
	return cmdregistry.Completions(input)
}

func (a *App) StartCommand(line string) (string, error) {
	if strings.TrimSpace(line) == "" {
		return "", errors.New("enter an Environment OS command")
	}
	engine, err := a.requireEngine()
	if err != nil {
		return "", err
	}
	if a.ctx == nil || a.ctx.Err() != nil {
		return "", errors.New("Environment OS is shutting down")
	}

	jobID := fmt.Sprintf("terminal-%d", a.terminalSeq.Add(1))
	jobCtx, cancelJob := context.WithCancel(a.ctx)
	a.terminalMu.Lock()
	if a.terminalClosing {
		a.terminalMu.Unlock()
		cancelJob()
		return "", errors.New("Environment OS is shutting down")
	}
	if a.terminalJobs == nil {
		a.terminalJobs = make(map[string]context.CancelFunc)
	}
	a.terminalJobs[jobID] = cancelJob
	a.terminalWG.Add(1)
	projectID := a.CurrentProject()
	a.terminalMu.Unlock()

	go func() {
		defer a.terminalWG.Done()
		stream := terminalEventWriter{app: a, jobID: jobID}
		onProjectSelected := func(id string) {
			a.mu.Lock()
			a.currentProject = id
			a.mu.Unlock()
			a.startWatching(id)
			runtime.EventsEmit(a.ctx, "environmentos:command:project", map[string]string{"projectId": id})
		}
		err := cmdregistry.ExecuteLine(jobCtx, engine, projectID, line, nil, stream, stream, onProjectSelected)
		exitCode := 0
		errorText := ""
		cancelled := errors.Is(err, context.Canceled)
		if err != nil && !cancelled {
			exitCode = 1
			errorText = err.Error()
			_, _ = fmt.Fprintf(stream, "\nError: %s\n", errorText)
		} else if cancelled {
			exitCode = 130
			_, _ = fmt.Fprintln(stream, "\nCommand stopped.")
		}
		a.terminalMu.Lock()
		delete(a.terminalJobs, jobID)
		a.terminalMu.Unlock()
		runtime.EventsEmit(a.ctx, "environmentos:command:complete", map[string]any{
			"jobId":     jobID,
			"exitCode":  exitCode,
			"error":     errorText,
			"cancelled": cancelled,
		})
	}()
	return jobID, nil
}

func (a *App) StopCommand(jobID string) bool {
	a.terminalMu.Lock()
	cancelJob, exists := a.terminalJobs[jobID]
	a.terminalMu.Unlock()
	if !exists {
		return false
	}
	cancelJob()
	return true
}

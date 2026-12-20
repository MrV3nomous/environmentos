package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/MrV3nomous/environment-os/internal/app"
)

type Server struct {
	engine *app.Engine
	in     io.Reader
	out    io.Writer
}
type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  map[string]any  `json:"params"`
}
type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}
type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func New(engine *app.Engine, in io.Reader, out io.Writer) *Server {
	return &Server{engine: engine, in: in, out: out}
}
func (s *Server) Run(ctx context.Context) error {
	scanner := bufio.NewScanner(s.in)
	scanner.Buffer(make([]byte, 4096), 4*1024*1024)
	lines := make(chan string)
	scanErr := make(chan error, 1)
	go func() {
		defer close(lines)
		for scanner.Scan() {
			select {
			case lines <- scanner.Text():
			case <-ctx.Done():
				return
			}
		}
		scanErr <- scanner.Err()
	}()
	for {
		select {
		case <-ctx.Done():
			return nil
		case line, ok := <-lines:
			if !ok {
				return <-scanErr
			}
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			var req request
			if err := json.Unmarshal([]byte(line), &req); err != nil {
				_ = s.write(response{JSONRPC: "2.0", Error: &rpcError{Code: -32700, Message: "Parse error"}})
				continue
			}
			if req.Method == "notifications/initialized" || strings.HasPrefix(req.Method, "notifications/") {
				continue
			}
			result, err := s.handle(ctx, req)
			if req.ID == nil {
				continue
			}
			if err != nil {
				_ = s.write(response{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32603, Message: err.Error()}})
			} else {
				_ = s.write(response{JSONRPC: "2.0", ID: req.ID, Result: result})
			}
		}
	}
}
func (s *Server) write(v response) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if _, err = s.out.Write(append(b, '\n')); err != nil {
		return err
	}
	return nil
}
func (s *Server) handle(ctx context.Context, req request) (any, error) {
	switch req.Method {
	case "initialize":
		return map[string]any{"protocolVersion": "2024-11-05", "capabilities": map[string]any{"tools": map[string]any{"listChanged": false}}, "serverInfo": map[string]any{"name": "environment-os", "version": "1.0.0"}}, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		return map[string]any{"tools": toolDefinitions()}, nil
	case "tools/call":
		return s.call(ctx, req.Params)
	default:
		return nil, fmt.Errorf("method not found: %s", req.Method)
	}
}
func toolDefinitions() []map[string]any {
	return []map[string]any{
		{"name": "project_status", "description": "Get the registered project status, index counts, Git state and recent activity.", "inputSchema": schema(map[string]any{"project_id": strProp("Project ID or absolute path; optional when one project is registered.")}, []string{})},
		{"name": "project_search", "description": "Search the current local project index and return evidence-backed file snippets.", "inputSchema": schema(map[string]any{"query": strProp("The developer's question or search terms."), "project_id": strProp("Optional project ID or path."), "limit": intProp("Maximum results, 1-30.")}, []string{"query"})},
		{"name": "build_context", "description": "Compile a compact project context package with fresh source evidence, revision and relevant engineering memories.", "inputSchema": schema(map[string]any{"query": strProp("The task or question to prepare context for."), "project_id": strProp("Optional project ID or path."), "limit": intProp("Maximum source files, 1-12.")}, []string{"query"})},
		{"name": "add_memory", "description": "Record an engineering decision, constraint, lesson or unresolved question. Agent-created memory is marked proposed until a human confirms it.", "inputSchema": schema(map[string]any{"title": strProp("Short title."), "content": strProp("Detailed knowledge to remember."), "kind": strProp("decision, constraint, convention, lesson, unresolved, architecture."), "project_id": strProp("Optional project ID or path.")}, []string{"title", "content"})},
		{"name": "list_memories", "description": "Retrieve persistent project engineering memories.", "inputSchema": schema(map[string]any{"query": strProp("Optional search query."), "project_id": strProp("Optional project ID or path."), "limit": intProp("Maximum results.")}, []string{})},
		{"name": "change_impact", "description": "Analyse uncommitted Git changes and identify recorded importers, likely tests and relevant memories. Results are heuristic.", "inputSchema": schema(map[string]any{"project_id": strProp("Optional project ID or path.")}, []string{})},
		{"name": "project_timeline", "description": "Read the recorded development timeline.", "inputSchema": schema(map[string]any{"project_id": strProp("Optional project ID or path."), "limit": intProp("Maximum events.")}, []string{})},
		{"name": "check_integrations", "description": "Check configured read-only GitHub, PostgreSQL, Docker and Supabase integrations.", "inputSchema": schema(map[string]any{"project_id": strProp("Optional project ID or path.")}, []string{})},
		{"name": "project_replay", "description": "Reconstruct recorded project context at a Git commit. Does not restore external runtime systems.", "inputSchema": schema(map[string]any{"revision": strProp("Git commit SHA, tag or revision."), "project_id": strProp("Optional project ID or path.")}, []string{"revision"})},
	}
}
func schema(props map[string]any, required []string) map[string]any {
	return map[string]any{"type": "object", "properties": props, "required": required}
}
func strProp(d string) map[string]any          { return map[string]any{"type": "string", "description": d} }
func intProp(d string) map[string]any          { return map[string]any{"type": "integer", "description": d} }
func getStr(m map[string]any, k string) string { v, _ := m[k].(string); return v }
func getInt(m map[string]any, k string, def int) int {
	if v, ok := m[k].(float64); ok {
		return int(v)
	}
	return def
}
func (s *Server) call(ctx context.Context, params map[string]any) (any, error) {
	name := getStr(params, "name")
	args, _ := params["arguments"].(map[string]any)
	if args == nil {
		args = map[string]any{}
	}
	p, err := s.engine.ResolveProject(getStr(args, "project_id"))
	if err != nil {
		return nil, err
	}
	var result any
	switch name {
	case "project_status":
		result, err = s.engine.Dashboard(p.ID)
	case "project_search":
		result, err = s.engine.Search(p.ID, getStr(args, "query"), getInt(args, "limit", 15))
	case "build_context":
		result, err = s.engine.BuildContext(p.ID, getStr(args, "query"), getInt(args, "limit", 8))
	case "add_memory":
		result, err = s.engine.AddMemory(p.ID, getStr(args, "title"), getStr(args, "content"), getStr(args, "kind"), "proposed", "proposed by connected AI agent", "", 0.65)
	case "list_memories":
		if q := getStr(args, "query"); q != "" {
			result, err = s.engine.SearchMemories(p.ID, q, getInt(args, "limit", 20))
		} else {
			result, err = s.engine.Memories(p.ID, getInt(args, "limit", 30))
		}
	case "change_impact":
		result, err = s.engine.Impact(p.ID)
	case "project_timeline":
		result, err = s.engine.Timeline(p.ID, getInt(args, "limit", 50))
	case "check_integrations":
		result, err = s.engine.CheckIntegrations(ctx, p.ID)
	case "project_replay":
		rev := getStr(args, "revision")
		if rev == "" {
			return nil, fmt.Errorf("revision is required")
		}
		result, err = s.engine.Replay(p.ID, rev)
	default:
		return nil, fmt.Errorf("unknown tool: %s", name)
	}
	if err != nil {
		return nil, err
	}
	b, _ := json.MarshalIndent(result, "", "  ")
	return map[string]any{"content": []map[string]any{{"type": "text", "text": string(b)}}, "structuredContent": result, "isError": false}, nil
}

func (s *Server) RunWithTimeout(timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return s.Run(ctx)
}

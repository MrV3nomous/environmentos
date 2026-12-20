package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/MrV3nomous/environment-os/internal/app"
)

func TestMCPInitializeListAndToolCall(t *testing.T) {
	root := t.TempDir()
	e, err := app.Open(t.TempDir() + "/state.db")
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	p, err := e.AddProject(root)
	if err != nil {
		t.Fatal(err)
	}
	input := strings.Join([]string{`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`, `{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`, fmt.Sprintf(`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"project_status","arguments":{"project_id":%q}}}`, p.ID)}, "\n") + "\n"
	var out bytes.Buffer
	s := New(e, strings.NewReader(input), &out)
	if err := s.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 responses, got %d: %s", len(lines), out.String())
	}
	for _, line := range lines {
		var v map[string]any
		if err := json.Unmarshal([]byte(line), &v); err != nil {
			t.Fatal(err)
		}
		if v["error"] != nil {
			t.Fatalf("MCP returned error: %s", line)
		}
	}
}

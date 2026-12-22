package command

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestParseLineKeepsQuotedArguments(t *testing.T) {
	got, err := ParseLine(`memory add --title "Important decision" --content 'Use one shared command registry'`)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"memory", "add", "--title", "Important decision", "--content", "Use one shared command registry"}
	if len(got) != len(want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("token %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestParseLinePreservesWindowsPaths(t *testing.T) {
	got, err := ParseLine(`rootograph "D:\projects\environmentos"`)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"rootograph", `D:\projects\environmentos`}
	if len(got) != len(want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("token %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestParseLineRejectsUnclosedQuote(t *testing.T) {
	if _, err := ParseLine(`search "unfinished`); err == nil {
		t.Fatal("expected unclosed quote error")
	}
}

func TestCatalogHasUniqueNames(t *testing.T) {
	seen := map[string]bool{}
	for _, item := range Catalog() {
		if item.Name == "" || seen[item.Name] {
			t.Fatalf("empty or duplicate command name: %q", item.Name)
		}
		seen[item.Name] = true
	}
}

func TestCompletionsIncludeCommandAndSubcommands(t *testing.T) {
	root := Completions("inte")
	if len(root) == 0 || root[0].Text != "integration" {
		t.Fatalf("unexpected root completions: %#v", root)
	}
	sub := Completions("integration c")
	if len(sub) != 1 || sub[0].Text != "check" {
		t.Fatalf("unexpected subcommand completions: %#v", sub)
	}
}

func TestHelpDoesNotRequireEngine(t *testing.T) {
	var out bytes.Buffer
	if err := ExecuteArgs(context.Background(), nil, "", []string{"help"}, strings.NewReader(""), &out, &out, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "rootograph") {
		t.Fatalf("help missing Rootography command: %s", out.String())
	}
}

func TestUnknownCommandDoesNotPretendToRun(t *testing.T) {
	var out bytes.Buffer
	err := ExecuteArgs(context.Background(), nil, "", []string{"not-a-command"}, strings.NewReader(""), &out, &out, nil)
	if err == nil || !strings.Contains(err.Error(), "unknown command") {
		t.Fatalf("unexpected error: %v", err)
	}
}

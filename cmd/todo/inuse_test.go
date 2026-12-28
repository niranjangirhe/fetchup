package main

import (
	"strings"
	"testing"
)

func TestBridgeAgent(t *testing.T) {
	for _, c := range []struct {
		args string
		name string
		ok   bool
	}{
		{"todo.exe mcp --agent claude-code", "Claude Code", true},
		{"todo.exe mcp --agent=codex", "Codex", true},
		{"todo.exe mcp --agent claude-desktop", "Claude Chat", true},
		{"todo.exe mcp -agent my-agent", "my-agent", true},
		{"todo.exe mcp", "an agent", true},
		{"todo.exe mcp --agent", "an agent", true},
		{"todo.exe serve --quiet", "", false},
		{"todo.exe add mcp", "", false},
		{"todo.exe", "", false},
	} {
		if name, ok := bridgeAgent(strings.Fields(c.args)); name != c.name || ok != c.ok {
			t.Errorf("%s: %q, %v; want %q, %v", c.args, name, ok, c.name, c.ok)
		}
	}
}

func TestInUseMessage(t *testing.T) {
	if m := inUseMessage(nil); m != "" {
		t.Errorf("without agents it says %q", m)
	}
	var names []string
	for _, n := range []string{"Claude Code", "Codex", "Claude Code"} {
		names = addName(names, n)
	}
	if m := inUseMessage(names); !strings.Contains(m, "In use by: Claude Code, Codex.") {
		t.Errorf("message = %q", m)
	}
}

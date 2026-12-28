package main

import (
	"slices"
	"strings"

	"github.com/niranjangirhe/fetchup/internal/agents"
)

// inUseMessage says which agents have to be closed before uninstalling, or
// nothing if there are none. The Windows app shows it as it is.
func inUseMessage(names []string) string {
	if len(names) == 0 {
		return ""
	}
	return "Fetchup can’t be uninstalled while an agent is using it. In use by: " + strings.Join(names, ", ") + ".\n\n" +
		"Close every app and terminal where it is open. If an app has an icon next to the clock, quit it there too: closing its window may not be enough. Then try again."
}

// bridgeAgent looks at a program's arguments, its own name first. For an
// agent's bridge (`todo mcp`) it returns the agent's name for people.
func bridgeAgent(args []string) (name string, ok bool) {
	if len(args) < 2 || args[1] != "mcp" {
		return "", false
	}
	for i, a := range args[2:] {
		flag, value, hasValue := strings.Cut(strings.TrimLeft(a, "-"), "=")
		if flag != "agent" || !strings.HasPrefix(a, "-") {
			continue
		}
		if !hasValue && i+3 < len(args) {
			value = args[i+3]
		}
		if value != "" {
			return agents.DisplayName(value), true
		}
	}
	return "an agent", true
}

// addName adds a name that isn't there yet: an agent has one bridge per chat.
func addName(names []string, name string) []string {
	if slices.Contains(names, name) {
		return names
	}
	return append(names, name)
}

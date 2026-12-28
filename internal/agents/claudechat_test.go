package agents

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// claudeEnv is a temp home on the given OS, with the Claude desktop app
// installed and its settings file at the path it returns.
func claudeEnv(t *testing.T, goos string) (Env, string) {
	t.Helper()
	e, home := testEnv(t)
	e.OS = goos
	var config string
	switch goos {
	case "darwin":
		write(t, filepath.Join(home, "Applications", "Claude.app", "Contents", "Info.plist"), "")
		config = filepath.Join(home, "Library", "Application Support", "Claude", claudeChatFile)
	case "windows":
		write(t, filepath.Join(home, "AppData", "Local", "Packages", "Claude_abc", "x"), "")
		config = filepath.Join(home, "AppData", "Local", "Claude-Data", "claude_abc", claudeChatFile)
	default:
		config = filepath.Join(home, ".config", "Claude", claudeChatFile)
	}
	write(t, config, `{"preferences": {"theme": "dark", "big": 12345678901234567890}, "mcpServers": {"other": {"command": "x", "env": {"A": "1"}}}}`)
	return e, config
}

func TestClaudeChatSetup(t *testing.T) {
	for _, goos := range []string{"windows", "darwin", "linux"} {
		t.Run(goos, func(t *testing.T) {
			e, path := claudeEnv(t, goos)
			todo := filepath.Join(e.HomeDir, "todo")
			write(t, todo, "")
			before := read(t, path)

			if st, err := e.Status(ClaudeChat); err != nil || !st.Installed || st.Configured || st.ConfigPath != path || st.Name != "Claude Chat" {
				t.Fatalf("before: %+v, %v", st, err)
			}
			changed, err := e.Setup(ClaudeChat, todo, false)
			must(t, true, changed, err)

			var got struct {
				Preferences json.RawMessage            `json:"preferences"`
				MCPServers  map[string]json.RawMessage `json:"mcpServers"`
			}
			if err := json.Unmarshal([]byte(read(t, path)), &got); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(got.Preferences), "12345678901234567890") || !strings.Contains(string(got.MCPServers["other"]), `"A"`) {
				t.Fatalf("Claude's own settings changed:\n%s", read(t, path))
			}
			var en jsonEntry
			if err := json.Unmarshal(got.MCPServers[ServerName], &en); err != nil || en.Command != todo || !slices.Equal(en.Args, []string{"mcp", "--agent", "claude-desktop"}) {
				t.Fatalf("entry: %+v, %v", en, err)
			}
			if read(t, path+BackupSuffix) != before {
				t.Fatal("the backup isn't the file from before")
			}
			// It has no guide, and nothing asks for one.
			if st, _ := e.Status(ClaudeChat); !st.Configured || st.Problem != "" || st.NeedsGuide {
				t.Fatalf("after: %+v", st)
			}
			for _, base := range []string{".claude", ".agents"} {
				if exists(filepath.Join(e.HomeDir, base)) {
					t.Fatalf("made %s", base)
				}
			}
			changed, err = e.Setup(ClaudeChat, todo, false)
			must(t, false, changed, err)

			changed, err = e.Remove(ClaudeChat)
			must(t, true, changed, err)
			if s := read(t, path); strings.Contains(s, ServerName) || !strings.Contains(s, `"other"`) || !strings.Contains(s, `"theme"`) {
				t.Fatalf("after remove:\n%s", s)
			}
			changed, err = e.Remove(ClaudeChat)
			must(t, false, changed, err)
		})
	}
}

// Claude Chat and Claude Code are set up and removed on their own.
func TestClaudeChatIsNotClaudeCode(t *testing.T) {
	e, _ := claudeEnv(t, "windows")
	configured := func() (chat, code bool) {
		a, _ := e.Status(ClaudeChat)
		b, _ := e.Status(ClaudeCode)
		return a.Configured, b.Configured
	}
	for i, s := range []struct {
		do         func(string) (bool, error)
		id         string
		chat, code bool
	}{
		{func(id string) (bool, error) { return e.Setup(id, todoBin, true) }, ClaudeChat, true, false},
		{func(id string) (bool, error) { return e.Setup(id, todoBin, true) }, ClaudeCode, true, true},
		{e.Remove, ClaudeChat, false, true},
	} {
		changed, err := s.do(s.id)
		must(t, true, changed, err)
		if chat, code := configured(); chat != s.chat || code != s.code {
			t.Fatalf("step %d: chat %v, code %v", i, chat, code)
		}
	}
	if !exists(skillFile(e.HomeDir, ".claude")) {
		t.Fatal("removing Claude Chat took Claude Code's guide")
	}
}

// On Windows the settings file has moved twice, and old ones stay behind.
func TestClaudeChatFindsTheFileThatClaudeReads(t *testing.T) {
	const (
		data    = "AppData/Local/Claude-Data/claude_abc/" + claudeChatFile
		other   = "AppData/Local/Claude-Data/claude_old/" + claudeChatFile
		private = "AppData/Local/Packages/Claude_abc/LocalCache/Roaming/Claude/" + claudeChatFile
		plain   = "AppData/Roaming/Claude/" + claudeChatFile
	)
	for name, c := range map[string]struct {
		files []string
		want  string
	}{
		"nothing yet":                 {nil, plain},
		"older installer":             {[]string{plain}, plain},
		"packaged, own file":          {[]string{plain, private}, private},
		"packaged, reads the plain":   {[]string{plain, filepath.Dir(private) + "/config.json"}, plain},
		"packaged, no file":           {[]string{filepath.Dir(private) + "/config.json"}, private},
		"moved, others left behind":   {[]string{plain, private, data}, data},
		"moved, no file there yet":    {[]string{plain, filepath.Dir(data) + "/config.json"}, data},
		"moved, two, the one in use":  {[]string{other, data}, data},
		"moved, a note in the folder": {[]string{data, "AppData/Local/Claude-Data/README.txt"}, data},
	} {
		t.Run(name, func(t *testing.T) {
			e, home := testEnv(t)
			e.OS = "windows"
			for _, f := range c.files {
				write(t, filepath.Join(home, filepath.FromSlash(f)), "{}")
			}
			if old := filepath.Join(home, filepath.FromSlash(filepath.Dir(other))); exists(old) {
				past := time.Now().Add(-time.Hour)
				if err := os.Chtimes(old, past, past); err != nil {
					t.Fatal(err)
				}
			}
			if got := e.claudeChatConfig(); got != filepath.Join(home, filepath.FromSlash(c.want)) {
				t.Fatalf("got %s, want %s", got, c.want)
			}
		})
	}
}

func TestClaudeChatFolders(t *testing.T) {
	e, home := testEnv(t)
	at := func(dir string) string { return filepath.Join(home, dir) }
	e.Getenv = func(k string) string {
		return map[string]string{"APPDATA": at("R"), "LOCALAPPDATA": at("L"), "XDG_CONFIG_HOME": at("X")}[k]
	}
	for goos, want := range map[string]string{"windows": at("R"), "linux": at("X")} {
		e.OS = goos
		if got := e.claudeChatConfig(); got != filepath.Join(want, "Claude", claudeChatFile) {
			t.Errorf("%s: %s", goos, got)
		}
	}
	e.OS = "windows"
	write(t, filepath.Join(at("L"), "AnthropicClaude", "claude.exe"), "")
	if st, _ := e.Status(ClaudeChat); !st.Installed {
		t.Error("the older installer's Claude isn't found")
	}
}

// Claude's data stays when it is uninstalled, and other programs write to
// its old folder: neither means that it is installed.
func TestClaudeChatLeftovers(t *testing.T) {
	e, home := testEnv(t)
	e.OS = "windows"
	write(t, filepath.Join(home, "AppData", "Local", "Claude-Data", "claude_abc", claudeChatFile), "{}")
	write(t, filepath.Join(home, "AppData", "Roaming", "Claude", claudeChatFile), "{}")
	if st, _ := e.Status(ClaudeChat); st.Installed {
		t.Fatalf("status: %+v", st)
	}
}

// Added by hand under the name from before 0.6.
func TestClaudeChatRename(t *testing.T) {
	e, path := claudeEnv(t, "darwin")
	write(t, path, `{"mcpServers": {"todo-for-ai": {"command": "/x/todo", "args": ["mcp"]}}}`)
	wd := t.TempDir()
	t.Chdir(wd)
	changed, err := e.Rename(ClaudeChat)
	must(t, true, changed, err)
	if s := read(t, path); strings.Contains(s, oldName) || !strings.Contains(s, `"fetchup"`) {
		t.Fatalf("not renamed:\n%s", s)
	}
	changed, err = e.Rename(ClaudeChat)
	must(t, false, changed, err)
	changed, err = e.RefreshSkill(ClaudeChat)
	must(t, false, changed, err)
	if left, _ := os.ReadDir(wd); len(left) > 0 {
		t.Fatalf("wrote to the current folder: %v", left)
	}
}

func TestClaudeChatRefusesBrokenFile(t *testing.T) {
	e, path := claudeEnv(t, "windows")
	write(t, path, `{"preferences": `)
	if st, _ := e.Status(ClaudeChat); !strings.Contains(st.Problem, "not valid JSON") {
		t.Fatalf("status: %+v", st)
	}
	if _, err := e.Setup(ClaudeChat, todoBin, false); err == nil {
		t.Fatal("want an error")
	}
	if read(t, path) != `{"preferences": ` {
		t.Fatal("a broken file must not be changed")
	}
}

package test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestTabs: a slot's tabs take turns in its place, as studio tab asks.
func TestTabs(t *testing.T) {
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("no tmux")
	}
	studio := built(t)
	home, bin, dir := t.TempDir(), t.TempDir(), t.TempDir()
	plant(t, bin, map[string]string{"fm": stand})
	env := append(os.Environ(), "TMUX_PANE=", "HOME="+home,
		"PROMPT_COMMAND=", "PS1=$ ", "PATH="+bin+":"+os.Getenv("PATH"))
	tm, ask, server := served(t, fmt.Sprintf("sys-tabs-%d", os.Getpid()),
		dir, env)
	note := filepath.Join(t.TempDir(), "frame")
	os.WriteFile(note, []byte(frame), 0o644)
	if out := says(studio, server, "", dir, env, note); out != "" {
		t.Fatalf("studio: %s", out)
	}
	w := tm("show", "-gv", "@studio")
	// pane is a slot's tab's, wherever it waits
	pane := func(slot, tab string) string {
		return tm("list-panes", "-a", "-f", "#{&&:#{==:#{@frame},"+w+
			"},#{&&:#{==:#{@slot},"+slot+"},#{==:#{@tab},"+tab+
			"}}}", "-F", "#{pane_id}")
	}
	// verb is studio's words as a slot's tab runs them; bound is a verb
	// as a binding asks it, from no pane, naming a tab's with -t
	verb := func(slot, tab string, args ...string) func() string {
		return func() string {
			return says(studio, server, pane(slot, tab), dir, env,
				args...)
		}
	}
	bound := func(verb, slot, tab string, args ...string) func() string {
		return func() string {
			return says(studio, server, "", dir, env,
				append([]string{verb, "-t", pane(slot, tab)},
					args...)...)
		}
	}
	keys := func(slot, tab string, keys ...string) func() string {
		return func() string {
			tm(append([]string{"send-keys", "-t", pane(slot, tab)},
				keys...)...)
			return ""
		}
	}
	// then is each of dos in turn, and what the last says
	then := func(dos ...func() string) func() string {
		return func() string {
			said := ""
			for _, do := range dos {
				said = do()
			}
			return said
		}
	}
	for i, s := range []struct {
		do   func() string
		want string
	}{
		{func() string { return "" }, laid},
		{verb("view", "source", "tab", "next"), `eye: view
fm: *fm top left "in fm"
shell: *shell [1 +] bottom left right
view: source *outline [source outline] top right "in view outline"
`},
		{verb("shell", "shell", "tab", "new", "sh", "-c",
			"echo told $STUDIO.; exec cat"), `eye: shell
fm: *fm top left "in fm"
shell: shell *2 [1 2 + ×] bottom left right "told ."
view: source *outline [source outline] top right "in view outline"
`},
		{verb("shell", "2", "tab", "1"), `eye: shell
fm: *fm top left "in fm"
shell: *shell 2 [1 2 + ×] bottom left right
view: source *outline [source outline] top right "in view outline"
`},
		{verb("shell", "shell", "panel", "hide"), `eye: view
fm: *fm top bottom left "in fm"
shell: shell 2
view: source *outline [source outline] top bottom right "in view outline"
`},
		{bound("panel", "view", "outline"), `eye: shell
fm: *fm top left "in fm"
shell: *shell 2 [1 2 + ×] bottom left right
view: source *outline [source outline] top right "in view outline"
`},
		{verb("shell", "shell", "panel", "hide"), `eye: view
fm: *fm top bottom left "in fm"
shell: shell 2
view: source *outline [source outline] top bottom right "in view outline"
`},
		{verb("view", "source", "tab", "2"), `eye: view
fm: *fm top bottom left "in fm"
shell: shell 2
view: source *outline [source outline] top bottom right "in view outline"
`},
		{bound("tab", "shell", "2", "1"), `eye: shell
fm: *fm top left "in fm"
shell: *shell 2 [1 2 + ×] bottom left right
view: source *outline [source outline] top right "in view outline"
`},
		{verb("shell", "shell", "tab", "2"), `eye: shell
fm: *fm top left "in fm"
shell: shell *2 [1 2 + ×] bottom left right "told ."
view: source *outline [source outline] top right "in view outline"
`},
		{keys("shell", "2", "C-d"), `eye: shell
fm: *fm top left "in fm"
shell: *shell [1 +] bottom left right
view: source *outline [source outline] top right "in view outline"
`},
		{verb("shell", "shell", "tab", "new"), `eye: shell
fm: *fm top left "in fm"
shell: shell *2 [1 2 + ×] bottom left right
view: source *outline [source outline] top right "in view outline"
`},
		{keys("shell", "2", studio+" tab close", "Enter"), `eye: shell
fm: *fm top left "in fm"
shell: *shell [1 +] bottom left right
view: source *outline [source outline] top right "in view outline"
`},
		{bound("tab", "shell", "shell", "9"), `eye: shell
fm: *fm top left "in fm"
shell: *shell [1 +] bottom left right
view: source *outline [source outline] top right "in view outline"
`},
		{verb("view", "outline", "tab", "close"), `eye: view
fm: *fm top left "in fm"
shell: *shell [1 +] bottom left right
view: *source top right "in view source"
`},
		{verb("view", "source", "tab", "close"),
			`view keeps its last tab: it is the slot
exit status 1
eye: view
fm: *fm top left "in fm"
shell: *shell [1 +] bottom left right
view: *source top right "in view source"
`},
		{then(verb("shell", "shell", "panel", "hide"),
			verb("view", "source", "tab", "new")), `eye: shell
fm: *fm top left "in fm"
shell: shell *2 [1 2 + ×] bottom left right
view: *source top right "in view source"
`},
		{then(verb("view", "source", "tab", "new"),
			bound("tab", "shell", "3", "2")), `eye: shell
fm: *fm top left "in fm"
shell: shell *2 3 [1 2 3 + ×] bottom left right
view: *source top right "in view source"
`},
		{keys("shell", "2", "exit", "Enter"), `eye: shell
fm: *fm top left "in fm"
shell: shell *3 [1 2 + ×] bottom left right
view: *source top right "in view source"
`},
		{verb("view", "source", "tab", "new", "sh", "-c",
			"echo 'a b'; exec sleep 100"), `eye: shell
fm: *fm top left "in fm"
shell: shell 3 *4 [1 2 3 + ×] bottom left right "a b"
view: *source top right "in view source"
`},
		{bound("tab", "shell", "4", "1"), `eye: shell
fm: *fm top left "in fm"
shell: *shell 3 4 [1 2 3 + ×] bottom left right
view: *source top right "in view source"
`},
		{keys("fm", "fm", "C-d"), `plain
eye: -
-: top bottom left right "a b"
`},
	} {
		said := s.do()
		got := ""
		settle(func() bool {
			got = said + held(ask, w, dir)
			return got == s.want
		})
		if got != s.want {
			t.Fatalf("step %d: got\n%s\nwant\n%s", i, got, s.want)
		}
	}
}

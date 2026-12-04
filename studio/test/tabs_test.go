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
	// said is what studio said last; verb is studio's words as a slot's
	// tab runs them, and bound as a binding asks them, from no pane,
	// naming a tab's with -t
	said := ""
	verb := func(slot, tab string, args ...string) func() {
		return func() {
			said = says(studio, server, pane(slot, tab), dir, env,
				args...)
		}
	}
	bound := func(verb, slot, tab string, args ...string) func() {
		return func() {
			said = says(studio, server, "", dir, env,
				append([]string{verb, "-t", pane(slot, tab)},
					args...)...)
		}
	}
	keys := func(slot, tab string, keys ...string) func() {
		return func() {
			said = ""
			tm(append([]string{"send-keys", "-t", pane(slot, tab)},
				keys...)...)
		}
	}
	// ended waits for what runs in a tab to end, its pane left dead
	ended := func(slot, tab string) func() {
		return func() {
			settle(func() bool {
				return tm("display", "-p", "-t",
					pane(slot, tab), "#{pane_dead}") == "1"
			})
		}
	}
	// then is each of dos in turn
	then := func(dos ...func()) func() {
		return func() {
			for _, do := range dos {
				do()
			}
		}
	}
	// a step for each act tmux carries out, and what only a host has; what
	// the words mean is TestTurn's (`tabs/tabs_test.go`)
	walk(t, func() string { return said + held(ask, w, dir) }, []step{
		{func() {}, laid},
		{verb("view", "source", "tab", "next"), `eye: view
fm: *fm top "in fm"
shell: *shell [1 +] bottom
view: source *render [source render] top "in view render"
`},
		{verb("view", "render", "tab", "last"), `eye: view
fm: *fm top "in fm"
shell: *shell [1 +] bottom
view: *source render [source render] top "in view source"
`},
		{verb("view", "source", "tab", "last"), `eye: view
fm: *fm top "in fm"
shell: *shell [1 +] bottom
view: source *render [source render] top "in view render"
`},
		{verb("shell", "shell", "tab", "new", "sh", "-c",
			"echo told $STUDIO.; exec cat"), `eye: shell
fm: *fm top "in fm"
shell: shell *2 [1 2 + ×] bottom "told ."
view: source *render [source render] top "in view render"
`},
		{verb("shell", "2", "panel", "hide"), `eye: view
fm: *fm top bottom "in fm"
shell: shell 2
view: source *render [source render] top bottom "in view render"
`},
		{bound("panel", "view", "render"), `eye: shell
fm: *fm top "in fm"
shell: shell *2 [1 2 + ×] bottom "told ."
view: source *render [source render] top "in view render"
`},
		{keys("shell", "2", "C-d"), `eye: shell
fm: *fm top "in fm"
shell: *shell [1 +] bottom
view: source *render [source render] top "in view render"
`},
		{verb("shell", "shell", "tab", "new"), `eye: shell
fm: *fm top "in fm"
shell: shell *2 [1 2 + ×] bottom
view: source *render [source render] top "in view render"
`},
		{keys("shell", "2", studio+" tab close", "Enter"), `eye: shell
fm: *fm top "in fm"
shell: *shell [1 +] bottom
view: source *render [source render] top "in view render"
`},
		{verb("view", "render", "tab", "close"), `eye: view
fm: *fm top "in fm"
shell: *shell [1 +] bottom
view: *source top "in view source"
`},
		{then(verb("shell", "shell", "panel", "hide"),
			verb("view", "source", "tab", "new")), `eye: shell
fm: *fm top "in fm"
shell: shell *2 [1 2 + ×] bottom
view: *source top "in view source"
`},
		{verb("view", "source", "tab", "new", "sh", "-c",
			"echo 'a b'; exec sleep 100"), `eye: shell
fm: *fm top "in fm"
shell: shell 2 *3 [1 2 3 + ×] bottom "a b"
view: *source top "in view source"
`},
		{bound("tab", "shell", "3", "1"), `eye: shell
fm: *fm top "in fm"
shell: *shell 2 3 [1 2 3 + ×] bottom
view: *source top "in view source"
`},
		{verb("shell", "shell", "tab", "join", "2"), `eye: shell
fm: *fm top "in fm"
shell: *shell *2 3 [1 2 3 + ×] bottom right
view: *source top "in view source"
`},
		{verb("shell", "2", "tab", "break"), `eye: shell
fm: *fm top "in fm"
shell: shell *2 3 [1 2 3 + ×] bottom
view: *source top "in view source"
`},
		{verb("shell", "2", "tab", "stack"), `eye: shell
fm: *fm top "in fm"
shell: shell *2 3 *4 [1 2 3 4 + ×] bottom left right
view: *source top "in view source"
`},
		{then(verb("shell", "4", "panel", "hide"),
			keys("shell", "2", "exit", "Enter"),
			ended("shell", "2")), `eye: view
fm: *fm top bottom "in fm"
shell: shell 2 3 4
view: *source top bottom "in view source"
`},
		{verb("view", "source", "panel", "show"), `eye: shell
fm: *fm top "in fm"
shell: shell 3 *4 [1 2 3 + ×] bottom
view: *source top "in view source"
`},
		{verb("shell", "4", "tab", "split"), `eye: shell
fm: *fm top "in fm"
shell: shell 3 *4 *5 [1 2 3 4 + ×] bottom right
view: *source top "in view source"
`},
		{verb("shell", "4", "tab"), `  shell
  3
* 4
+ 5
eye: shell
fm: *fm top "in fm"
shell: shell 3 *4 *5 [1 2 3 4 + ×] bottom right
view: *source top "in view source"
`},
		{keys("fm", "fm", "C-d"), `plain
eye: -
-: top bottom "a b"
`},
	})
}

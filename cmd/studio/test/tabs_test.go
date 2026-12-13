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
	copied(t, bin, "fm=stand")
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
	ended := func(slot, tab string) func() {
		return func() {
			settle(func() bool {
				return tm("display", "-p", "-t",
					pane(slot, tab), "#{pane_dead}") == "1"
			})
		}
	}
	zoom := func(slot, tab string) func() {
		return func() {
			tm("resize-pane", "-Z", "-t", pane(slot, tab))
		}
	}
	then := func(dos ...func()) func() {
		return func() {
			for _, do := range dos {
				do()
			}
		}
	}
	// a step for each act tmux carries out, and what only a host has; what
	// the words mean is TestTurn's (`lib/tabs/test/tabs_test.go`)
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
		{then(zoom("view", "render"),
			verb("view", "render", "tab", "last")),
			`eye: view zoomed
fm: *fm top "in fm"
shell: *shell [1 +] bottom
view: *source render [source render] top bottom "in view source"
`},
		{verb("view", "source", "tab", "fm"), `eye: fm zoomed
fm: *fm top bottom "in fm"
shell: *shell [1 +] bottom
view: *source render [source render] top "in view source"
`},
		{then(zoom("fm", "fm"),
			verb("fm", "fm", "tab", "render")), `eye: view
fm: *fm top "in fm"
shell: *shell [1 +] bottom
view: source *render [source render] top "in view render"
`},
		{verb("shell", "shell", "tab", "new", "sh", "-c",
			"echo told $STUDIO.; exec cat"), `%6
eye: shell
fm: *fm top "in fm"
shell: shell *%6 [1 2 + ×] bottom "told ."
view: source *render [source render] top "in view render"
`},
		{verb("shell", "%6", "panel", "hide"), `eye: view
fm: *fm top bottom "in fm"
shell: shell %6
view: source *render [source render] top bottom "in view render"
`},
		{bound("panel", "view", "render"), `eye: shell
fm: *fm top "in fm"
shell: shell *%6 [1 2 + ×] bottom "told ."
view: source *render [source render] top "in view render"
`},
		{keys("shell", "%6", "C-d"), `eye: shell
fm: *fm top "in fm"
shell: *shell [1 +] bottom
view: source *render [source render] top "in view render"
`},
		{verb("shell", "shell", "tab", "new"), `%7
eye: shell
fm: *fm top "in fm"
shell: shell *%7 [1 2 + ×] bottom
view: source *render [source render] top "in view render"
`},
		{keys("shell", "%7", studio+" tab close", "Enter"), `eye: shell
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
			verb("view", "source", "tab", "new")), `%9
eye: shell
fm: *fm top "in fm"
shell: shell *%9 [1 2 + ×] bottom
view: *source top "in view source"
`},
		{verb("view", "source", "tab", "new", "sh", "-c",
			"echo 'a b'; exec sleep 100"), `%10
eye: shell
fm: *fm top "in fm"
shell: shell %9 *%10 [1 2 3 + ×] bottom "a b"
view: *source top "in view source"
`},
		{bound("tab", "shell", "%10", "1"), `eye: shell
fm: *fm top "in fm"
shell: *shell %9 %10 [1 2 3 + ×] bottom
view: *source top "in view source"
`},
		{verb("shell", "shell", "tab", "join", "2"), `eye: shell
fm: *fm top "in fm"
shell: *shell *%9 %10 [1 2 3 + ×] bottom right
view: *source top "in view source"
`},
		{verb("shell", "%9", "tab", "break"), `eye: shell
fm: *fm top "in fm"
shell: shell *%9 %10 [1 2 3 + ×] bottom
view: *source top "in view source"
`},
		{verb("shell", "%9", "tab", "stack"), `%11
eye: shell
fm: *fm top "in fm"
shell: shell *%9 %10 *%11 [1 2 3 4 + ×] bottom left right
view: *source top "in view source"
`},
		{then(verb("shell", "%11", "panel", "hide"),
			keys("shell", "%9", "exit", "Enter"),
			ended("shell", "%9")), `eye: view
fm: *fm top bottom "in fm"
shell: shell %9 %10 %11
view: *source top bottom "in view source"
`},
		{verb("view", "source", "panel", "show"), `eye: shell
fm: *fm top "in fm"
shell: shell %10 *%11 [1 2 3 + ×] bottom
view: *source top "in view source"
`},
		{verb("shell", "%11", "tab", "split"), `%12
eye: shell
fm: *fm top "in fm"
shell: shell %10 *%11 *%12 [1 2 3 4 + ×] bottom right
view: *source top "in view source"
`},
		{verb("shell", "%11", "tab"), `* fm fm cat
* view source cat
- shell shell bash
- shell %10 sleep
+ shell %11 bash
> shell %12 bash
eye: shell
fm: *fm top "in fm"
shell: shell %10 *%11 *%12 [1 2 3 4 + ×] bottom right
view: *source top "in view source"
`},
		{keys("fm", "fm", "C-d"), `plain
eye: -
-: top bottom "a b"
`},
	})
}

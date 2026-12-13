package test

import "testing"

// TestTabs: a slot's tabs take turns in its place, as fr tab asks.
func TestTabs(t *testing.T) {
	h := hosted(t)
	h.open()
	// said is what fr said last; verb is fr's words as a slot's tab runs
	// them, and bound as a binding asks them, from no pane, naming a tab's
	// with -t
	said := ""
	verb := func(slot, tab string, words ...string) func() {
		return func() { said = h.fr(h.tab(slot, tab), words...) }
	}
	bound := func(verb, slot, tab string, words ...string) func() {
		return func() {
			said = h.fr("", append([]string{verb, "-t",
				h.tab(slot, tab)}, words...)...)
		}
	}
	keys := func(slot, tab string, keys ...string) func() {
		return func() { said = ""; h.keys(h.tab(slot, tab), keys...) }
	}
	ended := func(slot, tab string) func() {
		return func() {
			settle(func() bool {
				return h.tm("display", "-p", "-t",
					h.tab(slot, tab),
					"#{pane_dead}") == "1"
			})
		}
	}
	zoom := func(slot, tab string) func() {
		return func() {
			h.tm("resize-pane", "-Z", "-t", h.tab(slot, tab))
		}
	}
	then := func(dos ...func()) func() {
		return func() {
			for _, do := range dos {
				do()
			}
		}
	}
	const (
		told  = `shell *%6 [1 2 + ×] bottom "told ."`
		alone = `*edit top "in view edit"`
	)
	now := func() string { return said + h.held() }
	// a step for each act tmux carries out, and what only a host has; what
	// the words mean is TestTurn's (`lib/tabs/test/tabs_test.go`)
	walk(t, now, []step{
		{func() {}, laid},
		{verb("view", "edit", "tab", "next"),
			slots("view", shell, render)},
		{verb("view", "render", "tab", "last"),
			slots("view", shell, edit)},
		{verb("view", "edit", "tab", "last"),
			slots("view", shell, render)},
		{then(zoom("view", "render"),
			verb("view", "render", "tab", "last")),
			slots("view zoomed", shell, `*edit render `+
				`[edit render] top bottom "in view edit"`)},
		{verb("view", "edit", "tab", "fm"), text("eye: fm zoomed",
			`fm: *fm top bottom "in fm"`, "shell: "+shell,
			"view: "+edit)},
		{then(zoom("fm", "fm"), verb("fm", "fm", "tab", "render")),
			slots("view", shell, render)},
		{verb("shell", "shell", "tab", "new", "sh", "-c",
			"echo told $FR.; exec cat"),
			lines("%6", slots("shell", told, render))},
		{verb("shell", "%6", "panel", "hide"), text("eye: view",
			`fm: *fm top bottom "in fm"`, "shell: shell %6",
			`view: edit *render [edit render] top bottom `+
				`"in view render"`)},
		{bound("panel", "view", "render"),
			slots("shell", told, render)},
		{keys("shell", "%6", "C-d"), slots("shell", shell, render)},
		{verb("shell", "shell", "tab", "new"), lines("%7",
			slots("shell", "shell *%7 [1 2 + ×] bottom", render))},
		{keys("shell", "%7", fr+" tab close", "Enter"),
			slots("shell", shell, render)},
		{verb("view", "render", "tab", "close"),
			slots("view", shell, alone)},
		{then(verb("shell", "shell", "panel", "hide"),
			verb("view", "edit", "tab", "new")), lines("%9",
			slots("shell", "shell *%9 [1 2 + ×] bottom", alone))},
		{verb("view", "edit", "tab", "new", "sh", "-c",
			"echo 'draw, ask'; exec sleep 100"), lines("%10",
			slots("shell", "shell %9 *%10 [1 2 3 + ×] bottom "+
				`"draw, ask"`, alone))},
		{bound("tab", "shell", "%10", "1"), slots("shell",
			"*shell %9 %10 [1 2 3 + ×] bottom", alone)},
		{verb("shell", "shell", "tab", "join", "2"), slots("shell",
			"*shell *%9 %10 [1 2 3 + ×] bottom right", alone)},
		{verb("shell", "%9", "tab", "break"), slots("shell",
			"shell *%9 %10 [1 2 3 + ×] bottom", alone)},
		{verb("shell", "%9", "tab", "stack"), lines("%11",
			slots("shell", "shell *%9 %10 *%11 [1 2 3 4 + ×] "+
				"bottom left right", alone))},
		{then(verb("shell", "%11", "panel", "hide"),
			keys("shell", "%9", "exit", "Enter"),
			ended("shell", "%9")), text("eye: view",
			`fm: *fm top bottom "in fm"`,
			"shell: shell %9 %10 %11",
			`view: *edit top bottom "in view edit"`)},
		{verb("view", "edit", "panel", "show"), slots("shell",
			"shell %10 *%11 [1 2 3 + ×] bottom", alone)},
		{verb("shell", "%11", "tab", "split"), lines("%12",
			slots("shell", "shell %10 *%11 *%12 [1 2 3 4 + ×] "+
				"bottom right", alone))},
		{verb("shell", "%11", "tab"), lines("* fm fm cat",
			"* view edit cat", "- panel shell bash",
			"- panel %10 sleep", "+ panel %11 bash",
			"> panel %12 bash", slots("shell",
				"shell %10 *%11 *%12 [1 2 3 4 + ×] "+
					"bottom right", alone))},
		{keys("fm", "fm", "C-d"), text("plain", "eye: -",
			`-: top bottom "draw, ask"`)},
	})
}

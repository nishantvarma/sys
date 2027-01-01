package test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	. "sys/lib/char"
)

// TestMouse: a click on a word opens or pastes it, where it belongs, and runs
// nothing.
func TestMouse(t *testing.T) {
	needs(t, "9")
	h := hosted(t, "EDITOR=ed")
	scripts(t, h.bin, "c", "click", "e", "o", "running", "spawn")
	copied(t, h.bin, "zathura")
	copied(t, h.dir, "build")
	plant(t, h.dir, map[string]string{"note": note, "note.pdf": "",
		"view/README": text("view: a program and its view")})
	h.open(work)
	prompt := h.pane("shell/1")
	h.prompt(prompt)
	// press is a button on a word in a pane, as tmux/conf hands it on:
	// click's right, -a its middle, -c its left, which alone selects
	press := func(pane, word string, mode ...string) {
		if slices.Contains(mode, "-c") {
			h.tm("select-pane", "-t", pane)
		}
		h.tm("set-option", "-p", "-t", pane, "@p", word)
		h.tm("run-shell", strings.Join(append([]string{"click", "-t",
			pane}, mode...), " "))
	}
	click := func(name, word string, mode ...string) func() {
		return func() { press(h.pane(name), word, mode...) }
	}
	keys := func(keys ...string) func() {
		return func() { h.keys(prompt, keys...) }
	}
	// did is what the clicks did beside the screen: whether build ran and
	// note.pdf's viewer opened it, whether cur went there, and whether
	// note's path is at the prompt
	built := filepath.Join(h.dir, "built")
	did := func() (s string) {
		if _, err := os.Stat(built); err == nil {
			s += text("build ran")
		}
		if _, err := os.Stat(h.asked); err == nil {
			s += text("note.pdf opened")
		}
		curs, _ := filepath.Glob(filepath.Join(h.home,
			".local/state/sys/cur/*"))
		for _, f := range curs {
			if b, _ := os.ReadFile(f); strings.Contains(string(b),
				"note.pdf") {
				s += text("cur is note.pdf")
			}
		}
		if strings.Contains(h.screen(prompt),
			filepath.Join(h.dir, "note")) {
			s += text("note at the prompt")
		}
		return s
	}
	desk := func() string {
		this, _ := os.ReadFile(filepath.Join(h.home,
			".local/state/sys/cur", h.window))
		return h.held() + "this: " + strings.TrimPrefix(string(this),
			h.dir+"/") + did()
	}
	fm, edit, sh := "* "+fmCard, "* "+view("edit"), "* "+shell
	walk(t, desk, []step{
		{click("shell/1", "note"), text(fm, "> "+view("edit"), sh,
			"this: note")},
		{click("shell/1", "view,"), text("> "+fmCard, edit, sh,
			"this: view")},
		{click("shell/1", "./build:1"), text(fm, "> "+view("edit"), sh,
			"this: build:1")},
		{click("view/edit", "note", "-a"), text(fm, edit, "> "+shell,
			"this: build:1", "note at the prompt")},
		{keys("C-u", "clear", "Enter", "sleep 100", "Enter"), text(fm,
			edit, "> "+shell+" runs sleep", "this: build:1")},
		{click("view/edit", "note", "-a"), text(fm, edit,
			"> "+shell+" runs sleep", "this: build:1")},
		{click("shell/1", "./build"), text(fm, "> "+view("edit"),
			sh+" runs sleep", "this: build")},
		{click("shell/1", "note.pdf"), text(fm, "> "+view("edit"),
			sh+" runs sleep", "this: build", "note.pdf opened")},
	})

	// in a window of no desk, on its shell, what opens opens beside, and a
	// middle click is for the pane that had the eye before
	prompt = h.tm("new-window", "-P", "-F", "#{pane_id}", "-c", h.dir)
	h.prompt(prompt)
	plain := func() string {
		return h.tm("list-panes", "-t", prompt, "-F",
			"#{?pane_active,>,*} #{pane_current_command}") + NL +
			strings.TrimPrefix(did(), text("note.pdf opened"))
	}
	// there is a middle click on note where the eye is
	there := func() {
		press(h.tm("list-panes", "-t", prompt, "-f", "#{pane_active}",
			"-F", "#{pane_id}"), "note", "-a")
	}
	bash := filepath.Base(h.tm("show", "-gv", "default-shell"))
	const put = "note at the prompt"
	walk(t, plain, []step{
		{there, text("> "+bash, put)},
		{func() { keys("C-u")(); press(prompt, "note") }, text(
			"* "+bash, "> cat")},
		{there, text("* "+bash, "> cat", put)},
	})

	// a name of the desk whose text is an address is a click on that
	h.open(`= _ | _
fm
a       cat
  eye   %fm
  none  nosuch
`)
	const tag = " [a eye none – ⛶ ×] "
	name := func(n string) func() {
		return func() { h.from("a", "press", n) }
	}
	walk(t, h.held, []step{
		{func() { h.from("a", "go", "a") }, text(fm, "> a"+tag+`""`)},
		{name("3"), text("> "+fmCard, "* a"+tag+`""`)},
		{name("4"), text(fm, "> a/none"+tag+`"no object" ended`,
			"- a")},
	})
}

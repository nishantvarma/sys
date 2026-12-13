package test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestMouse: a click on a word opens, pastes or runs it, where it belongs.
func TestMouse(t *testing.T) {
	needs(t, "9")
	h := hosted(t, "EDITOR=ed")
	scripts(t, h.bin, "bracket", "c", "click", "e", "o", "pause", "spawn")
	os.Symlink(fr, filepath.Join(h.bin, "fr"))
	copied(t, h.bin, "ed=stand", "zathura")
	copied(t, h.dir, "build")
	plant(t, h.dir, map[string]string{"note": note, "note.pdf": "",
		"view/README": text("view: a program and its view")})
	h.open()
	prompt := h.shown("shell")
	h.prompt(prompt)
	// press is a button on a word in a pane, as tmux/conf hands it on:
	// click's right, -a its middle, -c its left, which alone selects
	press := func(pane, word string, mode ...string) {
		if slices.Contains(mode, "-c") {
			h.tm("select-pane", "-t", pane)
		}
		h.tm("set-option", "-p", "-t", pane, "@p", word)
		h.tm("run-shell", strings.Join(append([]string{"click", pane},
			mode...), " "))
	}
	click := func(slot, word string, mode ...string) func() {
		return func() { press(h.shown(slot), word, mode...) }
	}
	keys := func(keys ...string) func() {
		return func() { h.keys(prompt, keys...) }
	}
	// alone is a middle click on note in a window of no frame, on its one
	// pane, a shell
	alone := func() {
		h.window = h.tm("new-window", "-P", "-F", "#{window_id}", "-c",
			h.dir)
		prompt = h.tm("display", "-p", "-t", h.window, "#{pane_id}")
		press(prompt, "note", "-a")
	}
	// outside is a right click on note there, its prompt cleared
	outside := func() {
		h.keys(prompt, "C-u")
		press(prompt, "note")
	}
	// beside is a middle click on note in the pane ed opened in
	beside := func() {
		press(h.tm("display", "-p", "-t", h.window, "#{pane_id}"),
			"note", "-a")
	}
	// window is a middle click on note in a window beside the terminal, fr
	// -w's, which runs in no pane: click -a alone
	window := func() {
		c := exec.Command(filepath.Join(h.bin, "click"), "-a", "note")
		c.Dir, c.Env = h.dir, append(h.env, "TMUX="+h.server, "FR=")
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("click -a: %v: %s", err, out)
		}
	}
	// seen is what holds: the window, what this is there, whether build
	// ran, whether note.pdf's viewer opened it and whether cur went there,
	// and whether note's path is at the shell's prompt, which is its own
	seen := func() string {
		cur := filepath.Join(h.home, ".local/state/sys/cur")
		this, _ := os.ReadFile(filepath.Join(cur, h.window))
		s := h.held() + text("this: "+strings.TrimPrefix(
			strings.TrimSpace(string(this)), h.dir+"/"))
		built := filepath.Join(h.dir, "built")
		if _, err := os.Stat(built); err == nil {
			s += text("build ran")
		}
		if _, err := os.Stat(h.asked); err == nil {
			s += text("note.pdf opened")
		}
		curs, _ := filepath.Glob(filepath.Join(cur, "*"))
		for _, f := range curs {
			if b, _ := os.ReadFile(f); strings.Contains(string(b),
				"note.pdf") {
				s += text("cur is note.pdf")
			}
		}
		if strings.Contains(h.screen(prompt),
			filepath.Join(h.dir, "note")) {
			s += text("note at the shell")
		}
		return s
	}
	const (
		busy  = shell + " runs sleep"
		build = `%2 *%6 [2 6 + ×] bottom "[continue]"`
	)
	bare := text("plain", "eye: -", "-: top bottom")
	split := text("plain", "eye: -", "-: top", `-: bottom "in"`)
	did := text("build ran", "note.pdf opened")
	at := text("note at the shell")
	walk(t, seen, []step{
		{click("shell", "note"),
			slots("view", shell, edit) + text("this: note")},
		{click("shell", "view,"),
			slots("fm", shell, edit) + text("this: view")},
		{click("shell", "./build:1"),
			slots("view", shell, edit) + text("this: build:1")},
		{click("view", "note", "-a"),
			slots("shell", shell, edit) + text("this: build:1") +
				at},
		{keys("C-u", "clear", "Enter", "sleep 100", "Enter"),
			slots("shell", busy, edit) + text("this: build:1")},
		{click("view", "note", "-a"),
			slots("shell", busy, edit) + text("this: build:1")},
		{click("view", "./build"), slots("shell", build, edit) +
			text("this: build", "build ran")},
		{func() {
			click("view", "./build", "-a")()
			click("view", "./build", "-c")()
		}, slots("view", build, edit) +
			text("this: build", "build ran")},
		{click("shell", "note.pdf"),
			slots("view", build, edit) + text("this: build") +
				did},
		{alone, bare + text("this: ") + did + at},
		{outside, split + text("this: note") + did},
		{beside, split + text("this: note") + did + at},
		{keys("C-u"), split + text("this: note") + did},
		{window, split + text("this: note") + did + at},
	})
}

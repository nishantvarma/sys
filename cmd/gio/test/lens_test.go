package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/key"

	"sys/lib/state"
)

// The lens shows as on the terminal, and Tab turns its tabs as a frame's
// tabs turn: render, diff, then back.
func TestLens(t *testing.T) {
	stand(t, nil)
	dir := folder(t)
	committed(t, dir)
	state.Write(state.Path("cur", "none"),
		filepath.Join(dir, "messages")+":1")
	h := alone(t, dir, "ol -s")
	p := h.s.order[0]
	// drew is the lens as its state names it, and the kind of tree it
	// drew, once the window shows line
	drew := func(line string) func() string {
		return func() string {
			if p.tree == nil || len(p.state) == 0 {
				return ""
			}
			if !holds(p, line) {
				return "no " + line + " in\n" +
					strings.Join(shows(p), "\n")
			}
			return strings.TrimSpace(p.state[0] + " " +
				p.tree.Kind)
		}
	}
	tab := h.hit(key.NameTab, 0)
	render := drew("    ▾ fm")
	unchanged := drew("  ▾ no change since the last commit")
	h.walk([]step{
		{"the lens drawn", nil, render, "render outline"},
		{"tab", tab, unchanged, "diff outline"},
		{"tab", tab, render, "render outline"},
	})
}

// The wheel moves the diff's cursor a row per notch, over rows that name
// no line too.
func TestLensWheel(t *testing.T) {
	stand(t, nil)
	dir := folder(t)
	committed(t, dir)
	a := filepath.Join(dir, "arch.txt")
	os.WriteFile(a, []byte("all "+arch), 0o644)
	state.Write(state.Path("cur", "none"), a) // bare, as fm says it
	h := alone(t, dir, "ol diff -s")
	p := h.s.order[0]
	pos := func() string { // the cursor's place, k/n, the view's last word
		f := strings.Fields(strings.Join(shows(p), "\n"))
		if len(f) == 0 {
			return ""
		}
		return f[len(f)-1]
	}
	// the diff's eight rows: its section; its file, cur, where the
	// cursor starts; the hunk's head; work removed and added; and three
	// lines kept
	for i := 2; i <= 8; i++ {
		if i > 2 { // each at a time of its own, or it is one notch
			when := time.Duration(i) * time.Second
			h.r.Queue(notch(f32.Pt(100, 100), when))
		}
		want := fmt.Sprintf("%d/8", i)
		if !h.until(func() bool { return pos() == want }) {
			t.Fatalf("notch %d: %s, want %s", i-2, pos(), want)
		}
	}
}

// The lens view's bar turns its tabs: tab shows the one shown before, or
// with none the next; a click on a name shows that tab; and the prefix and
// a digit show the tab at that place.
func TestLensBar(t *testing.T) {
	stand(t, nil)
	h := started(t, folder(t))
	log := func() { // a click on history, where the bar has it by then
		h.r.Queue(click(left,
			chip(h.v, "view", "history"))...)
	}
	h.walk([]step{
		{"the lens view's bar", nil, h.lens,
			">edit render diff history inspect"},
		{"the pointer on the view", h.onto(h.pane("view"), 8, 8),
			h.seen, viewHidden},
		{"tab", h.hit(key.NameTab, 0), h.lens,
			"edit >render diff history inspect"},
		{"a click on history", log, h.lens,
			"edit render diff >history inspect"},
		{"` 1", h.types("`1"), h.lens,
			">edit render diff history inspect"},
		{"tab, back", h.hit(key.NameTab, 0), h.lens,
			"edit render diff >history inspect"},
	})
}

// A tab out of sight does no work: as fm moves, only the tab in sight goes
// along, and nothing runs git. Shown, a tab goes to what this is by then.
func TestUnseen(t *testing.T) {
	asked, _ := said(t)
	stand(t, map[string]string{"git": teller(asked) + "; exit 1"})
	dir := folder(t)
	state.Write(state.Path("cur", "none"), filepath.Join(dir, "page"))
	h := started(t, dir)
	// on is what each tab of the lens view is on, then git, if it ran
	// since the last step
	on := func() string {
		var rows []string
		for _, p := range h.s.tabs["view"] {
			rows = append(rows, p.tab+" "+head(&p.app, dir))
		}
		if _, err := os.Stat(asked); err == nil {
			rows = append(rows, "git")
		}
		return strings.Join(rows, ", ")
	}
	then := func(do func()) func() {
		return func() {
			os.Remove(asked)
			do()
		}
	}
	diff := func() { h.s.turn("view", []string{"show", "diff"}) }
	h.walk([]step{
		{"the frame starts", nil, on, "edit , render page, " +
			"diff page, history page, inspect page, git"},
		{"j", then(h.types("j")), on, "edit arch.txt, " +
			"render page, diff page, history page, inspect page"},
		{"j", then(h.types("j")), on, "edit messages, " +
			"render page, diff page, history page, inspect page"},
		{"the diff shown", then(diff), on, "edit messages, " +
			"render page, diff messages, history page, " +
			"inspect page, git"},
		{"k", then(h.types("k")), on, "edit messages, " +
			"render page, diff arch.txt, history page, " +
			"inspect page, git"},
	})
}

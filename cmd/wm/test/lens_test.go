package main

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"

	. "sys/lib/char"
	"sys/lib/state"
)

// The lens shows as on the terminal, and Tab turns its group to the name that
// it showed before.
func TestLens(t *testing.T) {
	stand(t, nil)
	dir := folder(t)
	committed(t, dir)
	state.Write(state.Path("cur", "none"),
		filepath.Join(dir, "messages")+":1")
	h := opened(t, dir, text("lens", "  read  ol read",
		"  diff  ol diff"))
	// drew is the lens as its state names it, and the kind of tree it
	// drew, once the window shows line
	drew := func(line string) func() string {
		return func() string {
			p := h.on("lens")
			if p.tree == nil || len(p.state) == 0 {
				return ""
			}
			if !holds(p, line) {
				return "no " + line + " in" + NL +
					strings.Join(shows(p), NL)
			}
			return strings.TrimSpace(p.state[0] + " " +
				p.tree.Kind)
		}
	}
	tab := h.hit("TAB")
	read := drew("    ▾ fm")
	unchanged := drew("▌ ▾ no change since the last commit")
	h.walk([]step{
		{"the lens drawn", nil, read, "read outline"},
		{"a click on diff", h.clickAt(left, "lens", "diff"), unchanged,
			"diff outline"},
		{"tab", tab, read, "read outline"},
		{"tab", tab, unchanged, "diff outline"},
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
	h := opened(t, dir, alone("ol diff"))
	p := h.on("one")
	pos := func() string { // the cursor's place, k/n, the view's last word
		f := strings.Fields(strings.Join(shows(p), NL))
		if len(f) == 0 {
			return ""
		}
		return f[len(f)-1]
	}
	// the diff's eight rows: its section; its file, cur, where the
	// cursor starts; the hunk's head; work removed and added; and three
	// lines kept
	for i := 2; i <= 8; i++ {
		if i > 2 {
			h.came(click(down, image.Pt(100, 100))...)
		}
		want := fmt.Sprintf("%d/8", i)
		if !h.until(func() bool { return pos() == want }) {
			t.Fatalf("notch %d: %s, want %s", i-2, pos(), want)
		}
	}
}

// A name out of sight does no work: as fm moves, only what is in sight goes
// along, and nothing runs git. Shown, it goes to what this is by then.
func TestUnseen(t *testing.T) {
	asked, _ := said(t)
	stand(t, map[string]string{"git": teller(asked) + "; exit 1"})
	dir := folder(t)
	state.Write(state.Path("cur", "none"), filepath.Join(dir, "page"))
	h := opened(t, dir, away)
	// on is what each program of the view is on, then git, if it ran since
	// the last step
	on := func() string {
		var rows []string
		for _, r := range h.s.desk.Runs() {
			if p := h.s.program(r); p != nil && r.Group == "view" {
				rows = append(rows, r.Name+" "+
					head(&p.app, dir))
			}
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
	show := func(name string) func() {
		return then(h.clickAt(left, "view", name))
	}
	h.walk([]step{
		{"the desk drawn", nil, h.follows, "page"},
		{"diff", show("diff"), on, "edit , diff page, git"},
		{"edit", show("edit"), on, "edit , diff page"},
		{"j on fm", then(h.send(letters("`"), press("LEFT"),
			letters("j"))), on, "edit arch.txt, diff page"},
		{"j", then(h.types("j")), on, "edit messages, diff page"},
		{"diff", show("diff"), on,
			"edit messages, diff messages, git"},
	})
}

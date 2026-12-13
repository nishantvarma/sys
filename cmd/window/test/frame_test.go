package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	. "sys/lib/char"
	"sys/lib/state"
)

// fm's end ends the frame, unless ed holds work; another pane's end moves
// the eye on.
func TestFace(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	unsaved := state.Path("unsaved", "none")
	for _, c := range []struct {
		ends, unsaved string
		eye           string // the pane with the eye, before
		want          string
	}{
		{"ed", "", "ed", "the eye on fm"},
		{"ed", "", "fm", "the eye on fm"},
		{"ed", "arch.txt", "ed", "the eye on fm"},
		{"fm", "arch.txt", "fm", "the eye on ed"},
		{"fm", "", "fm", "the frame ended"},
	} {
		fm, ed := &pane{name: "fm"}, &pane{name: "ed"}
		named := map[string]*pane{"fm": fm, "ed": ed}
		s := &fr{order: []*pane{fm, ed}, face: fm,
			unsaved: unsaved}
		s.eye = slices.Index(s.order, named[c.eye])
		os.Remove(unsaved) // as ed leaves it with nothing unsaved
		if c.unsaved != "" {
			state.Write(unsaved, c.unsaved)
		}
		_, done := s.handle(news{p: named[c.ends], ended: true})
		got := "the eye on " + s.order[s.eye].name
		if done {
			got = "the frame ended"
		}
		if got != c.want {
			t.Errorf("%s ends, %q unsaved: %s, want %s", c.ends,
				c.unsaved, got, c.want)
		}
	}
}

// The eye goes to the pane a key or the pointer gives it: ` o the next,
// ` ; the one before, an arrow the one that way; a move within its pane, or
// a drag out of it, leaves it where it is.
func TestEye(t *testing.T) {
	stand(t, nil)
	h := framed(t, folder(t))
	fm, ed, sh := h.pane("fm"), h.pane("view"), h.pane("shell")
	way := func(arrow string) func() { // the prefix, then an arrow
		return h.send(letters("`"), press(arrow))
	}
	over := func() {
		h.came(mouse(left, h.middle(ed, 8, 8)),
			mouse(left, h.middle(fm, 8, 8)))
	}
	h.walk([]step{
		{"fm drawn", nil, h.row, "page"},
		{"the pointer on fm", h.onto(fm, 8, 8), h.seen, fmEye},
		{"` o", h.types("`o"), h.seen, viewEye},
		{"` ;", h.types("`;"), h.seen, fmEye},
		{"` ;", h.types("`;"), h.seen, viewEye},
		{"` left", way("LEFT"), h.seen, fmEye},
		{"` left, no pane that way", way("LEFT"), h.seen,
			fmEye},
		{"` down", way("DOWN"), h.seen, shellEye},
		{"` up, back to where it came from", way("UP"),
			h.seen, fmEye},
		{"` right", way("RIGHT"), h.seen, viewEye},
		{"` right, no pane that way", way("RIGHT"), h.seen,
			viewEye},
		{"the pointer on the view", h.onto(ed, 8, 8), h.seen, viewEye},
		{"the pointer on fm", h.onto(fm, 8, 8), h.seen, fmEye},
		{"` ;", h.types("`;"), h.seen, viewEye},
		{"the pointer moves within fm", h.onto(fm, 9, 8), h.seen,
			viewEye},
		{"the pointer on the shell", h.onto(sh, 4, 2), h.seen,
			shellEye},
		{"a drag from the view over fm", over, h.seen, viewEye},
	})
}

// ` t, f12 and fr panel hide the panel and show it, the eye leaving
// it for the pane it came from, and coming back.
func TestPanel(t *testing.T) {
	stand(t, nil)
	h := started(t, folder(t))
	f12 := h.hit("F12")
	// fr waits on the window, which answers only as its frames go
	// on, so it runs apart
	panel := func(args ...string) func() {
		return func() {
			c := exec.Command("fr", append([]string{"panel"},
				args...)...)
			c.Env = h.s.env
			go func() {
				if out, err := c.CombinedOutput(); err != nil {
					t.Errorf("fr panel: %v: %s", err,
						out)
				}
			}()
		}
	}
	h.walk([]step{
		{"the frame, as it starts", nil, h.seen, hidden},
		{"` t", h.types("`t"), h.seen, shellEye},
		{"the pointer on the view", h.onto(h.pane("view"), 8, 8),
			h.seen, viewEye},
		{"` t", h.types("`t"), h.seen, viewHidden},
		{"` t", h.types("`t"), h.seen, shellEye},
		{"fr panel hide", panel("hide"), h.seen, viewHidden},
		{"fr panel", panel(), h.seen, shellEye},
		{"f12", f12, h.seen, viewHidden},
		{"f12", f12, h.seen, shellEye},
	})
}

// fm shows a file as it comes into its folder, with no key pressed.
func TestFolder(t *testing.T) {
	stand(t, nil)
	h := started(t, folder(t))
	rows := func() string {
		var names []string
		if fm := h.pane("fm"); fm.tree != nil {
			for _, k := range fm.tree.Kids {
				names = append(names, k.Text)
			}
		}
		return strings.Join(names, " ")
	}
	h.walk([]step{
		{"fm drawn", nil, rows, ". .. page arch.txt messages"},
		{"notes written", func() {
			os.WriteFile(filepath.Join(h.dir, "notes"), nil, 0o644)
		}, rows, ". .. page arch.txt messages notes"},
	})
}

// fm's cursor, moved by a key or a click, takes ed with it.
func TestFollow(t *testing.T) {
	stand(t, nil)
	h := started(t, folder(t))
	h.walk([]step{
		{"the frame drawn", nil, h.follows, "page"},
		{"j", h.types("j"), h.follows, "arch.txt arch.txt"},
		{"j", h.types("j"), h.follows, "messages messages"},
		{"a click on arch.txt", h.clickOn(h.pane("fm"),
			left, 8, 6), h.follows,
			"arch.txt arch.txt"},
	})
}

// A click on ed's mode, on its status line, turns it: normal to insert,
// and back.
func TestMode(t *testing.T) {
	stand(t, nil)
	h := started(t, folder(t))
	ed := h.pane("view")
	h.walk([]step{
		{"the frame drawn", nil, h.follows, "page"},
		{"j", h.types("j"), h.follows, "arch.txt arch.txt"},
	})
	// ed's mode, on its status line, its last row by now
	mode := h.clickOn(ed, left, 1, ed.high-1)
	h.walk([]step{
		{"the pointer on the view", h.onto(ed, 1, ed.high-1),
			h.seen, viewHidden},
		{"i all", h.types("iall "), h.edits,
			"insert all work  on one tree"},
		{"a click on the mode", mode, h.edits,
			"normal all work  on one tree"},
		{"a click on the mode", mode, h.edits,
			"insert all work  on one tree"},
		{"esc", h.hit("ESC"), h.edits,
			"normal all work  on one tree"},
	})
}

// The way in and back, zoomed: right on a file in fm reads it, e edits it, q
// comes back to fm, and v and esc go to the diff and back; left too, on the
// render's top row folded. A click on the folder in the render's head has the
// render show it, and a right one opens it, in fm. The zoom goes with the eye.
func TestInOut(t *testing.T) {
	stand(t, nil)
	h := started(t, folder(t))
	// the pane with the eye, the one in the view's place, and the zoom
	at := func() string {
		p := h.s.order[h.s.eye]
		zoom := ""
		if h.s.zoomed {
			zoom = " zoomed"
		}
		return p.name + " " + h.pane("view").tab + zoom
	}
	// on clicks b on the folder in the view's head, and shown is at, and
	// what the view shows
	name := " " + filepath.Base(h.dir) + " "
	on := func(b int) func() {
		return func() {
			v := h.pane("view")
			before, _, _ := strings.Cut(shows(v)[0], name)
			x := utf8.RuneCountInString(before) + 1
			h.clickOn(v, b, x, 0)()
		}
	}
	shown := func() string {
		return at() + " " + head(&h.pane("view").app, h.dir)
	}
	esc := h.hit("ESC")
	h.walk([]step{
		{"the frame drawn", nil, h.row, "page"},
		{"j", h.types("j"), h.row, "arch.txt"},
		{"f1", h.hit("F1"), at, "fm edit zoomed"},
		{"right", h.hit("RIGHT"), at,
			"view render zoomed"},
		{"e", h.types("e"), at, "view edit zoomed"},
		{"q", h.types("q"), at, "fm edit zoomed"},
		{"d", h.types("d"), at, "view diff zoomed"},
		{"esc", esc, at, "fm diff zoomed"},
		{"esc, once too many", esc, at, "fm diff zoomed"},
		{"right", h.hit("RIGHT"), at,
			"view render zoomed"},
		{"H, left", h.send(letters("gH"),
			press("LEFT")), at,
			"fm render zoomed"},
		{"right", h.hit("RIGHT"), shown,
			"view render zoomed arch.txt"},
		{"a click on the folder", on(left), shown,
			"view render zoomed ."},
		{"a right click on it", on(right), at, "fm render zoomed"},
		{"fm's row", nil, h.row, filepath.Base(h.dir)},
	})
}

// f1 shows the slot with the eye alone, with ⛶ at the end of its line where
// the names leave room. The pointer is a hand over it. A click there is f1
// again, and the eye stays; a middle one is nothing.
func TestAlone(t *testing.T) {
	stand(t, nil)
	h := framed(t, folder(t))
	slot := func() string { return h.s.order[h.s.eye].name }
	// at is the panes in sight, and the line over the one with the eye
	at := func() string { return h.seen() + ": " + bar(h.v, slot()) }
	on := func(b int) func() { // a click of b on ⛶
		return func() {
			h.came(click(b, chip(h.v, slot(), "f1"))...)
		}
	}
	hand := func() string {
		if h.w.hand {
			return "Pointer"
		}
		return "Default"
	}
	f1 := h.hit("F1")
	const names = ">edit render diff history inspect"
	h.walk([]step{
		{"the pointer on fm", h.onto(h.pane("fm"), 8, 8), at,
			fmEye + ": "},
		{"f1", f1, at, ">fm: ⛶"},
		{"a middle click on ⛶", on(middle), at, ">fm: ⛶"},
		{"the pointer there", nil, hand, "Pointer"},
		{"a click on it", on(left), at, fmEye + ": "},
		{"on the shell", h.onto(h.pane("shell"), 4, 4), at,
			shellEye + ": >1 +"},
		{"f1", f1, at, ">%1: >1 + ⛶"},
		{"a click on ⛶", on(left), at, shellEye + ": >1 +"},
		{"on the view", h.onto(h.pane("view"), 8, 8), at,
			viewEye + ": " + names},
		{"f1", f1, at, ">edit: " + names + " ⛶"},
		{"51 columns", h.wide(51), at, ">edit: " + names + " ⛶"},
		{"50, no room", h.wide(50), at, ">edit: " + names},
		{"51 again", h.wide(51), at, ">edit: " + names + " ⛶"},
		{"a click on ⛶", on(left), at, viewEye +
			": >edit render diff history"},
	})
}

// q in fm asks first while ed holds work, which stays on its file as fm
// moves; y ends the frame, the work let go.
func TestQuit(t *testing.T) {
	stand(t, nil)
	h := started(t, folder(t))
	fm, ed := h.pane("fm"), h.pane("view")
	quit := func() string {
		switch {
		case h.v.done:
			return "the frame ended"
		case fm.gone || ed.gone:
			return "a program ended"
		case fm.one:
			return fm.prompt
		}
		return "nothing asked"
	}
	file := func() string {
		b, _ := os.ReadFile(filepath.Join(h.dir, "arch.txt"))
		return string(b)
	}
	h.walk([]step{
		{"the frame drawn", nil, h.follows, "page"},
		{"j", h.types("j"), h.follows, "arch.txt arch.txt"},
		{"the pointer on the view", h.onto(ed, 8, 8), h.seen,
			viewHidden},
		{"i all esc", h.send(letters("iall "),
			press("ESC")), h.edits,
			"normal all work  on one tree"},
		{"the pointer on fm", h.onto(fm, 8, 8), h.seen, hidden},
		{"j", h.types("j"), h.follows, "messages arch.txt"},
		{"q", h.types("q"), quit, "discard unsaved arch.txt? "},
		{"y", h.types("y"), quit, "the frame ended"},
		{"arch.txt, after", nil, file, arch},
	})
}

// ` ? shows the frame's keys over it, and the next key closes them.
func TestFrameHelp(t *testing.T) {
	stand(t, nil)
	h := started(t, folder(t))
	// keys is a row of the frame's keys while they show; the rest are the
	// key table's (`cmd/window/7-window/12-input/09-framekeys.go`)
	keys := func() string {
		rows := strings.Split(textOf(keyRows()), NL)
		row := " ` o              the next pane"
		if !h.v.help || !slices.Contains(rows, row) {
			return ""
		}
		return "` o, the next pane"
	}
	h.walk([]step{
		{"fm drawn", nil, h.row, "page"},
		{"` ?", h.types("`?"), keys, "` o, the next pane"},
		{"esc", h.hit("ESC"), keys, ""},
	})
}

package main

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	. "sys/lib/char"
	"sys/lib/outline"
	"sys/lib/palette"
	"sys/lib/state"
	"sys/lib/tty"
	"sys/lib/vt"
	"sys/lib/win"
)

// double is a double click at a point.
func double(pt image.Point) []win.Event {
	return append(click(left, pt), click(left, pt)...)
}

// dragged is a drag with the left button from one point to another.
func dragged(from, to image.Point) []win.Event {
	return []win.Event{mouse(left, from), mouse(left, to), mouse(0, to)}
}

// held is a right click on a point while the left button, pressed on another,
// is held.
func held(on, pt image.Point) []win.Event {
	return append([]win.Event{mouse(left, on)}, click(left|right, pt)...)
}

// The buttons and the wheel work on a text as on the terminal.
func TestMouseText(t *testing.T) {
	file, told := said(t)
	stand(t, map[string]string{"click": handed(file)})
	h := alone(t, folder(t), "ed -s arch.txt")
	ed := h.s.order[0]
	first := strings.Split(arch, NL)[0]
	on := func(w string, i int) image.Point { // rune i of w, on line 1
		x := gutter + strings.Index(first, w) + i
		return at(image.Point{}, h.v.text.cell, x, 0)
	}
	line := func() string { return cursor(&ed.app) }
	sel := func() string { return outline.Selected(ed.tree) }
	primary := h.primary()
	h.walk([]step{
		{"ed drawn", nil, line, "work  on one tree"},
		{"a notch", h.send(click(down, on("work", 0))...), line,
			"    → tree  typed"},
		{"a drag over work", h.send(dragged(on("work", 0),
			on("work", 3))...), sel, "work"},
		{"work in primary", nil, primary, "work"},
		{"a right click in work", h.send(click(right,
			on("work", 1))...), told, "- work"},
		{"work still selected", nil, sel, "work"},
		{"a middle click in work", h.send(click(middle,
			on("work", 1))...), told,
			lines("- work", "-a - work")},
		{"a right click on tree", h.send(click(right,
			on("tree", 0))...), told,
			lines("- work", "-a - work", "- tree")},
		{"the cursor there too", nil, sel, ""},
		{"a double click on one", h.send(double(on("one", 1))...),
			sel, "one"},
		{"one in primary", nil, primary, "one"},
		{"a third click there", h.send(click(left, on("one", 1))...),
			sel, text(first)},
		{"the line in primary", nil, primary, first},
		{"y", h.types("y"), h.clipped(), text(first)},
		{"click told of none", nil, told,
			lines("- work", "-a - work", "- tree")},
	})
}

// The buttons and the wheel work on a view as on the terminal.
func TestMouseView(t *testing.T) {
	file, told := said(t)
	stand(t, map[string]string{"click": handed(file), "o": teller(file)})
	h := alone(t, folder(t), "fm -s .")
	fm, arch := h.s.order[0], filepath.Join(h.dir, "arch.txt")
	row := func(n int) image.Point { // fm's row n, from 1, three down
		return at(image.Point{}, h.v.text.cell, 6, 2+n)
	}
	where := func() string {
		return head(&fm.app, h.dir) + "/" + cursor(&fm.app)
	}
	these := func() string {
		b, _ := os.ReadFile(state.Path("these", "none"))
		return string(b)
	}
	h.walk([]step{
		{"fm drawn", nil, where, "./page"},
		{"a notch", h.send(click(down, row(3))...), where,
			"./arch.txt"},
		{"a click on messages", h.send(click(left, row(5))...), where,
			"./messages"},
		{"a double click on arch.txt", h.send(double(row(4))...), told,
			arch},
		{"a middle click on it", h.send(click(middle, row(4))...),
			told, lines(arch, "-a - "+arch)},
		{"a right click on page", h.send(click(right, row(3))...),
			where, "page/.."},
		{"a double click on ..", h.send(double(row(2))...), where,
			"./page"},
		{"a third click there", h.send(click(left, row(2))...), where,
			"./.."},
		{"a right click on page, left held", h.send(held(row(4),
			row(3))...), where, "page/.."},
		{"a double click on .. there", h.send(double(row(2))...),
			where, "./page"},
		{"a drag from page to arch.txt", h.send(dragged(row(3),
			row(4))...), these,
			text(arch, filepath.Join(h.dir, "page"))},
	})
}

// In the frame what opens a file takes the eye to ed, fm's enter and a
// right click in ed's text alike, and no window opens beside. The head says
// where that click was, and a click on it goes back to the line.
func TestLook(t *testing.T) {
	if _, err := exec.LookPath("9"); err != nil {
		t.Skip("no 9, for sys's rc scripts")
	}
	beside, _ := said(t)
	stand(t, map[string]string{"st": teller(beside)})
	h := framed(t, folder(t))
	h.walk([]step{{"the frame drawn", nil, h.follows, "page"}})
	n := strings.Count(arch, NL) // its lines, the last see messages
	messages := h.middle(h.pane("view"), gutter+len("see "), n-1)
	seen := func() string {
		at := h.follows() + ", the eye on " + h.s.order[h.s.eye].name
		if _, err := os.Stat(beside); err == nil {
			at += ", a window beside"
		}
		return at
	}
	inHead := func() { // a click on arch.txt's place there
		fm := h.pane("fm")
		x := strings.Index(shows(fm)[0], "- arch.txt")
		h.came(click(left, h.middle(fm, x, 0))...)
	}
	line := func() string { return cursor(&h.s.tabs["view"][0].app) }
	h.walk([]step{
		{"j", h.types("j"), seen, "arch.txt arch.txt, the eye on fm"},
		{"return", h.hit("ENTER"), seen,
			"arch.txt arch.txt, the eye on view"},
		{"a right click on messages",
			h.send(click(right, messages)...), seen,
			"messages messages, the eye on view"},
		{"a click on where that was, in fm's head", inHead, seen,
			"arch.txt arch.txt, the eye on fm"},
		{"its line", nil, line, "see messages"},
	})
}

// A left click on a terminal underlines the word it took, once c has made it
// cur, wherever output moves it, until a key or a press, and no other word
// that names cur, nor any on the terminal beside.
func TestTook(t *testing.T) {
	stand(t, nil)
	p := onPanel(t)
	// under is each row that has an underline, and below it _ where it is,
	// those gone off the terminal's top too, where none belongs
	under := func() string {
		p.draw()
		foot, out := corner(p.v, p.term()), []string{}
		foot.Y -= p.term().term.Kept()*cellH + 1
		cols, _ := p.term().term.Size()
		for _, row := range strings.Split(p.shown(), NL) {
			foot.Y += cellH
			line := []byte(strings.Repeat(" ", cols))
			for x := range line {
				at := p.v.pic.RGBAAt(foot.X+x*p.v.text.cell,
					foot.Y)
				if at == color.RGBA(hex(palette.Accent)) {
					line[x] = '_'
				}
			}
			if strings.Contains(string(line), "_") {
				under := strings.TrimRight(string(line), " ")
				out = append(out, row, under)
			}
		}
		return lines(out...)
	}
	messages := lines(
		"arch.txt  messages  page",
		"          ________")
	const place = "arch.txt:/tree/"
	word, prompt := p.cell(12, 1), p.cell(0, 0)
	_, rows := p.term().term.Size()
	shell := p.term()
	beside := func() {
		p.came(mouse(0, p.middle(p.s.paneOf("%2"), 4, 4)))
	}
	p.walk([]step{
		{"ls", p.entered("ls"), p.shown, listed},
		{"a place by its text", p.entered("echo " + place),
			p.shown, lines("$ ls", both+"  page",
				"$ echo "+place, place, "$")},
		{"a click on it", p.send(click(left, p.cell(3, 3))...), under,
			lines(place, strings.Repeat("_", len(place)))},
		{"a click on messages", p.send(click(left, word)...), under,
			messages},
		{"a click on $, no name", p.send(click(left, prompt)...),
			under, ""},
		{"messages said by a word", p.entered("c messages >/dev/null"),
			under, ""},
		{"a click again", p.send(click(left, p.cell(11, 1))...), under,
			messages},
		{"return", p.hit("ENTER"), under, ""},
		{"a click on its end", p.send(click(left, p.cell(17, 1))...),
			under, messages},
		{"lines printed, the screen one up", p.prints(rows - 6), under,
			messages},
		{"a letter", p.types("l"), under, ""},
		{"a click on it there", p.send(click(left, p.cell(12, 0))...),
			under, messages},
		{"` %", p.types("`%"), p.seen,
			"fm edit / %1 >%2"},
		{"a click on the left one's", p.clickOn(shell, left, 13, 0),
			under, messages},
		{"the pointer on the right one", beside, under, ""},
		{"and back", p.onto(shell, 4, 4), under, messages},
	})
}

// The word a click took is found where output moved it, while cur is what c
// made of it, and is none once its cell is gone, its row cleared, its column
// cut or another word written there.
func TestLit(t *testing.T) {
	prints := func(s string) func(*vt.Term) {
		return func(tm *vt.Term) { tm.Write([]byte(s)) }
	}
	for _, c := range []struct {
		what      string
		then      func(*vt.Term)
		cur, want string
	}{
		{"a line under it", prints(CRLF + "a line"), "messages",
			"messages"},
		{"cur another", prints(CRLF + "a line"), "page", ""},
		{"the rows off the top cleared", prints("\x1b[3J"),
			"messages", ""},
		{"narrower", func(tm *vt.Term) { tm.Resize(12, 2) },
			"messages", ""},
		{"page written there", prints(CR + "arch.txt  page    "),
			"messages", ""},
	} {
		tm := vt.New(20, 2, nil)
		prints(strings.Repeat("a line"+CRLF, 3) + both)(tm)
		at := image.Pt(12, 1+tm.Kept())
		w := &selected{&pane{term: tm}, at, "messages", "messages"}
		c.then(tm)
		if got := marks(tm, w.lit(c.cur)); got != c.want {
			t.Errorf("%s: %q, want %q", c.what, got, c.want)
		}
	}
}

// A drag over a terminal's cells makes them X's primary selection and its
// clipboard, but blank cells leave the clipboard, and so does a click;
// ctrl-shift-c copies them again, and cur is a click's. Shift and a middle
// click pastes primary where typing goes, and a right or a middle click in the
// cells takes them all.
func TestDrag(t *testing.T) {
	file, told := said(t)
	stand(t, map[string]string{"click": handed(file)})
	p := onPanel(t)
	primary := p.primary()
	kept := func(kind string) func() string { // the name of the place
		return func() string {
			return filepath.Base(state.Read(state.Path(kind,
				"none")))
		}
	}
	var clips []string
	looked := 0
	clipped := func() string { // a new copy at each look, a line each
		if c := p.w.copied[tty.Clipboard]; len(c) > looked {
			clips, looked = append(clips, c[len(c)-1]), len(c)
		}
		return lines(clips...)
	}
	// drag is a step that drags from cell x0, y0 of the panel's terminal
	// to cell x1, y1
	drag := func(x0, y0, x1, y1 int) func() {
		return func() {
			p.came(dragged(p.cell(x0, y0), p.cell(x1, y1))...)
		}
	}
	// on is a step that clicks button b at cell x of ls's line, click told
	// nothing before it
	on := func(b int, x int) func() {
		return func() {
			os.Remove(file)
			p.came(click(b, p.cell(x, 1))...)
		}
	}
	shifted := func() {
		e := click(middle, p.cell(12, 1))
		e[0].Mouse.Shift = true
		p.came(e...)
	}
	from, to := p.cell(20, 1), p.cell(23, 1)
	wheeled := p.send(mouse(left, from), mouse(left|down, from),
		mouse(left, to), mouse(0, to))
	p.walk([]step{
		{"ls", p.entered("ls"), p.shown, listed},
		{"a click on page", on(left, 21), kept("cur"), "page"},
		{"a drag over page, the wheel turned", wheeled, primary,
			"page"},
		{"a drag over messages", drag(10, 1, 17, 1), primary,
			"messages"},
		{"the clipboard too", nil, clipped, "messages"},
		{"a drag over blank lines", drag(4, 5, 8, 6), primary, ""},
		{"a click on arch.txt, the hand not still", drag(2, 1, 2, 1),
			kept("cur"), "arch.txt"},
		{"cur before it, the drags none", nil, kept("prev"), "page"},
		{"the clipboard, as it was", nil, clipped, "messages"},
		{"a drag back from arch.txt to ls", drag(7, 1, 2, 0),
			primary, lines("ls", "arch.txt")},
		{"a drag over both", drag(0, 1, 17, 1), primary, both},
		{"the clipboard again", nil, clipped, lines("messages", both)},
		{"ctrl-shift-c", p.hit("C-S-C"), clipped,
			lines("messages", both, both)},
		{"shift and a middle click", shifted, p.last, "$ " + both},
		{"a middle click in it", on(middle, 12), told, "-a - " + both},
		{"a middle click, it gone", on(middle, 12), told,
			"-a - messages"},
		{"a drag back over both", drag(17, 1, 0, 1), primary, both},
		{"a right click in it", on(right, 12), told, "- " + both},
		{"a right click, it gone", on(right, 21), told, "- page"},
		{"the clipboard, by no click", nil, clipped,
			lines("messages", both, both, both)},
	})
}

// What a drag marked goes up with its text as a program prints, the hand still
// on it, so letting go takes that text.
func TestMark(t *testing.T) {
	stand(t, nil)
	p := onPanel(t)
	primary := p.primary()
	drag := dragged(p.cell(10, 1), p.cell(17, 1))
	p.walk([]step{
		{"ls", p.entered("ls"), p.shown, listed},
		{"a drag over messages, held", p.send(drag[:2]...), p.marked,
			"messages"},
		{"lines printed, past a screen", p.prints(20), p.marked,
			"messages"},
		{"let go", p.send(drag[2]), primary, "messages"},
	})
}

// A drag held past the top or the foot of a terminal goes on, though the hand
// is still, to its first row or its last, and a key, which clears the mark,
// ends it.
func TestPull(t *testing.T) {
	stand(t, nil)
	p := onPanel(t)
	primary := p.primary()
	_, rows := p.term().term.Size()
	up := dragged(p.cell(1, 2), p.cell(0, -2))       // from 20
	down := dragged(p.cell(0, 2), p.cell(1, rows+1)) // and from 2
	p.walk([]step{
		{"seq 30", p.entered("seq 30"), p.last, "$"},
		{"a drag from 20 to over the top, held", p.send(up[:2]...),
			p.marked, lines("$ seq 30", seq(1, 20))},
		{"let go", p.send(up[2]), primary,
			lines("$ seq 30", seq(1, 20))},
		{"shift and home", p.hit("S-HOME"),
			p.rowsBack, "18"},
		{"a drag from 2 to under the foot, held", p.send(down[:2]...),
			p.marked, lines(seq(2, 30), "$")},
		{"a letter", p.types("l"), p.marked, ""},
	})
}

// The mark of a terminal's view comes up under the pointer on its last column
// (wide). A press there takes the view along, and the eye, till it is let go,
// and what was selected stays.
func TestSlide(t *testing.T) {
	stand(t, nil)
	p := onPanel(t)
	cols, _ := p.term().term.Size()
	edge := p.cell(cols-1, 7) // half way down
	slide := dragged(edge, p.cell(4, -2))
	wide := func() string {
		return fmt.Sprint(p.v.wide(p.term()))
	}
	p.walk([]step{
		{"seq 30", p.entered("seq 30"), p.last, "$"},
		{"a drag over 20", p.send(dragged(p.cell(0, 2),
			p.cell(1, 2))...), p.marked, "20"},
		{"` o, the eye on fm", p.types("`o"), p.seen, fmEye},
		{"the pointer on the edge", p.send(mouse(0, edge)), wide,
			fmt.Sprint(p.v.text.cell)},
		{"a press there", p.send(slide[0]), p.rowsBack, "9"},
		{"the eye there", nil, p.seen, shellEye},
		{"a drag past the top, off it", p.send(slide[1]), p.rowsBack,
			"18"},
		{"let go, and the hand gone on", p.send(slide[2],
			mouse(0, p.cell(4, 13))), p.rowsBack, "18"},
		{"20 still selected", nil, p.marked, "20"},
	})
}

// A double click on a terminal selects the word and a triple one the line,
// over the rows it wraps on, and copies it as a drag does, though the hand is
// not still. On a blank it selects nothing.
func TestSelects(t *testing.T) {
	stand(t, nil)
	p := onPanel(t)
	primary := p.primary()
	clipped := p.clipped()
	cols, _ := p.term().term.Size()
	place := strings.Repeat("arch.txt/", 2*cols/9+1) // over three rows
	line := place + " messages"
	word, long := p.cell(12, 1), p.cell(1, 1)
	unsteady := append(click(left, p.cell(2, 1)),
		dragged(p.cell(2, 1), p.cell(5, 1))...)
	p.walk([]step{
		{"ls", p.entered("ls"), p.shown, listed},
		{"a double click on messages", p.send(double(word)...),
			primary, "messages"},
		{"the clipboard too", nil, clipped, "messages"},
		{"a third click there", p.send(click(left, word)...),
			primary, both + "  page"},
		{"the clipboard too", nil, clipped, both + "  page"},
		{"a double click between two", p.send(double(p.cell(9, 1))...),
			primary, both + "  page"},
		{"an unsteady one on arch.txt", p.send(unsteady...), primary,
			"arch.txt"},
		{"a line that wraps", p.entered("clear; echo " + line),
			p.last, "$"},
		{"a double click on its place", p.send(double(long)...),
			primary, place},
		{"a third click there", p.send(click(left, long)...),
			primary, line},
		{"the clipboard too", nil, clipped, line},
	})
}

// A left click takes marks, these and gone for plain words, as tmux's does
// (`doc/design/language.md:/A click takes marks/`).
func TestPlainWords(t *testing.T) {
	stand(t, nil)
	p := onPanel(t)
	// two cells, for twice in one is a double click
	name, plain := p.cell(1, 0), p.cell(3, 0)
	cur := func() string {
		return filepath.Base(state.Read(state.Path("cur", "none")))
	}
	later := func() string { // past the wait for a second click
		time.Sleep(600 * time.Millisecond)
		return p.shown()
	}
	p.walk([]step{
		{"a name", p.entered("clear; echo arch.txt"), p.shown,
			lines("arch.txt", "$")},
		{"a click on it", p.send(click(left, name)...), cur,
			"arch.txt"},
		{"a word", p.entered("clear; echo marks"), p.shown,
			lines("marks", "$")},
		{"a click on it, and a wait", p.send(click(left, plain)...),
			later, lines("marks", "$")},
		{"this stays", nil, cur, "arch.txt"},
	})
}

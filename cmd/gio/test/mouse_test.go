package main

import (
	"image"
	"image/color"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"

	"sys/lib/outline"
	"sys/lib/palette"
	"sys/lib/state"
	"sys/lib/vt"
)

const (
	left   = pointer.ButtonPrimary
	middle = pointer.ButtonTertiary
	right  = pointer.ButtonSecondary
)

// double is a double click, and turned a notch of the wheel, as X reports it,
// at a point.
func double(pt f32.Point) []event.Event {
	return append(click(left, pt), click(left, pt)...)
}

func turned(pt f32.Point) []event.Event {
	e := notch(pt, time.Second)
	return []event.Event{e, e}
}

// dragged is a drag with the left button from one point to another.
func dragged(from, to f32.Point) []event.Event {
	return []event.Event{
		pointer.Event{Kind: pointer.Press, Source: pointer.Mouse,
			Buttons: left, Position: from},
		pointer.Event{Kind: pointer.Move, Source: pointer.Mouse,
			Buttons: left, Position: to},
		pointer.Event{Kind: pointer.Release, Source: pointer.Mouse,
			Position: to},
	}
}

// The buttons and the wheel work on a text as on the terminal.
func TestMouseText(t *testing.T) {
	file, told := said(t)
	kept, primary := said(t)
	t.Setenv("DISPLAY", ":none")
	stand(t, map[string]string{"click": handed(file),
		"xclip": xclip(kept)})
	h := alone(t, folder(t), "ed -s arch.txt")
	ed := h.s.order[0]
	first := strings.Split(arch, "\n")[0]
	on := func(w string, i int) f32.Point { // rune i of w, on line 1
		x := gutter + strings.Index(first, w) + i
		return at(image.Point{}, h.v.text.cell, x, 0)
	}
	line := func() string { return cursor(&ed.app) }
	sel := func() string { return outline.Selected(ed.tree) }
	h.walk([]step{
		{"ed drawn", nil, line, "work  on one tree"},
		{"a notch", h.send(turned(on("work", 0))...), line,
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
			told, lines("- work", "-a - work", "- tree", "- one")},
	})
}

// The buttons and the wheel work on a view as on the terminal.
func TestMouseView(t *testing.T) {
	file, told := said(t)
	stand(t, map[string]string{"click": handed(file), "o": teller(file)})
	h := alone(t, folder(t), "fm -s .")
	fm, arch := h.s.order[0], filepath.Join(h.dir, "arch.txt")
	row := func(n int) f32.Point { // fm's row n, from 1, three lines down
		return at(image.Point{}, h.v.text.cell, 6, 2+n)
	}
	where := func() string {
		return head(&fm.app, h.dir) + "/" + cursor(&fm.app)
	}
	h.walk([]step{
		{"fm drawn", nil, where, "./page"},
		{"a notch", h.send(turned(row(3))...), where, "./arch.txt"},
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
		{"a drag from page to arch.txt", h.send(dragged(row(3),
			row(4))...), func() string {
			b, _ := os.ReadFile(state.Path("these", "none"))
			return string(b)
		}, text(arch, filepath.Join(h.dir, "page"))},
	})
}

// A second press on a cell soon after the first is a double click, and a third
// is a first.
func TestAgain(t *testing.T) {
	here, beside := image.Pt(1, 1), image.Pt(2, 1)
	v, now := &window{}, time.Second
	for _, c := range []struct {
		what  string
		at    image.Point
		after time.Duration // the press before, in milliseconds
		want  bool
	}{
		{"a first", here, 0, false},
		{"a second", here, 399, true},
		{"a third", here, 1, false},
		{"one late", here, 400, false},
		{"one beside it", beside, 1, false},
	} {
		now += c.after * time.Millisecond
		if got := v.again(c.at, now); got != c.want {
			t.Errorf("%s: %v, want %v", c.what, got, c.want)
		}
	}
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
	n := strings.Count(arch, "\n") // its lines, the last see messages
	messages := h.middle(h.pane("view"), gutter+len("see "), n-1)
	seen := func() string {
		at := h.follows() + ", the eye on " + h.s.order[h.s.eye].name
		if _, err := os.Stat(beside); err == nil {
			at += ", a window beside"
		}
		return at
	}
	h.walk([]step{
		{"j", h.types("j"), seen, "arch.txt arch.txt, the eye on fm"},
		{"return", h.hit(key.NameReturn, 0), seen,
			"arch.txt arch.txt, the eye on view"},
		{"a right click on messages",
			h.send(click(right, messages)...), seen,
			"messages messages, the eye on view"},
		{"a click on where that was, in fm's head", func() {
			fm := h.pane("fm")
			x := strings.Index(shows(fm)[0], "- arch.txt")
			h.r.Queue(click(left, h.middle(fm, x, 0))...)
		}, seen, "arch.txt arch.txt, the eye on fm"},
		{"its line", nil, func() string {
			return cursor(&h.s.tabs["view"][0].app)
		}, "see messages"},
	})
}

// A left click on a terminal underlines the word it took, once c has made it
// cur, wherever output moves it, until a key or a press, and no other word
// that names cur, nor any on the terminal beside. A double click looks, as a
// right one does.
func TestTook(t *testing.T) {
	file, told := said(t)
	stand(t, map[string]string{"click": handed(file)})
	p := onPanel(t)
	// under is each row that has an underline, and below it _ where it is,
	// those gone off the terminal's top too, where none belongs
	under := func() string {
		screen := pixels(t, p.size,
			func(gtx layout.Context) { p.v.draw(gtx) })
		foot, out := corner(p.v, p.term()), []string{}
		foot.Y -= p.term().term.Kept()*cellH + 1
		cols, _ := p.term().term.Size()
		for _, row := range strings.Split(p.shown(), "\n") {
			foot.Y += cellH
			line := []byte(strings.Repeat(" ", cols))
			for x := range line {
				at := screen.RGBAAt(foot.X+x*p.v.text.cell,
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
	// prints is a step in which a program prints n lines, no key pressed
	prints := func(n int) func() {
		return func() {
			out := []byte(strings.Repeat("a line\r\n", n))
			p.s.events <- news{p: p.term(), out: out}
		}
	}
	const place = "arch.txt:/tree/"
	word, prompt := p.cell(12, 1), p.cell(0, 0)
	_, rows := p.term().term.Size()
	shell := p.term()
	beside := func() {
		p.r.Queue(move(p.middle(p.s.paneOf("%2"), 4, 4)))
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
		{"a double click", p.send(double(word)...), told,
			"- messages"},
		{"the press since", nil, under, ""},
		{"messages said by a word", p.entered("c messages >/dev/null"),
			under, ""},
		{"a click again", p.send(click(left, word)...), under,
			messages},
		{"return", p.hit(key.NameReturn, 0), under, ""},
		{"a click on its end", p.send(click(left, p.cell(17, 1))...),
			under, messages},
		{"lines printed, the screen one up", prints(rows - 6), under,
			messages},
		{"a letter", p.types("l"), under, ""},
		{"a click on it there", p.send(click(left, p.cell(12, 0))...),
			under, messages},
		{"` %", p.types("`%"), p.seen, onRight},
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
		{"a line under it", prints("\r\na line"), "messages",
			"messages"},
		{"cur another", prints("\r\na line"), "page", ""},
		{"the rows off the top cleared", prints("\x1b[3J"),
			"messages", ""},
		{"narrower", func(tm *vt.Term) { tm.Resize(12, 2) },
			"messages", ""},
		{"page written there", prints("\rarch.txt  page    "),
			"messages", ""},
	} {
		tm := vt.New(20, 2, nil)
		prints("a line\r\na line\r\na line\r\n" + both)(tm)
		at := image.Pt(12, 1+tm.Kept())
		w := &taken{&pane{term: tm}, at, "messages", "messages"}
		c.then(tm)
		if got := marks(tm, w.lit(c.cur)); got != c.want {
			t.Errorf("%s: %q, want %q", c.what, got, c.want)
		}
	}
}

// A drag over a terminal's cells makes them X's primary selection and no more:
// the clipboard is ctrl-shift-c's, and cur a click's. Shift and a middle click
// pastes primary where typing goes, and a right or a middle click in the
// cells takes them all.
func TestDrag(t *testing.T) {
	file, told := said(t)
	taken, primary := said(t)
	t.Setenv("DISPLAY", ":none")
	stand(t, map[string]string{"click": handed(file),
		"xclip": xclip(taken)})
	p := onPanel(t)
	kept := func(kind string) func() string { // the name of the place
		return func() string {
			return filepath.Base(state.Read(state.Path(kind,
				"none")))
		}
	}
	var clips []string
	clipped := func() string { // each write to the clipboard, a line each
		if _, b, ok := p.r.WriteClipboard(); ok {
			clips = append(clips, string(b))
		}
		return lines(clips...)
	}
	// drag is a step that drags from cell x0, y0 of the panel's terminal
	// to cell x1, y1
	drag := func(x0, y0, x1, y1 int) func() {
		return func() {
			p.r.Queue(dragged(p.cell(x0, y0), p.cell(x1, y1))...)
		}
	}
	// on is a step that clicks button b at cell x of ls's line, click told
	// nothing before it
	on := func(b pointer.Buttons, x int) func() {
		return func() {
			os.Remove(file)
			p.r.Queue(click(b, p.cell(x, 1))...)
		}
	}
	shifted := func() {
		e := click(middle, p.cell(12, 1))
		for i := range e {
			m := e[i].(pointer.Event)
			m.Modifiers = key.ModShift
			e[i] = m
		}
		p.r.Queue(e...)
	}
	p.walk([]step{
		{"ls", p.entered("ls"), p.shown, listed},
		{"a click on page", on(left, 21), kept("cur"), "page"},
		{"a drag over messages", drag(10, 1, 17, 1), primary,
			"messages"},
		{"the clipboard", nil, clipped, ""},
		{"a click on arch.txt", on(left, 2), kept("cur"), "arch.txt"},
		{"cur before it, the drag none", nil, kept("prev"), "page"},
		{"a drag back from arch.txt to ls", drag(7, 1, 2, 0),
			primary, lines("ls", "arch.txt")},
		{"a drag over both", drag(0, 1, 17, 1), primary, both},
		{"ctrl-shift-c", p.send(press(key.NameCtrl, 0),
			press(key.NameShift, key.ModCtrl),
			press("C", key.ModCtrl|key.ModShift)), clipped, both},
		{"shift and a middle click", shifted, p.last, "$ " + both},
		{"a middle click in it", on(middle, 12), told, "-a - " + both},
		{"a middle click, it gone", on(middle, 12), told,
			"-a - messages"},
		{"a drag back over both", drag(17, 1, 0, 1), primary, both},
		{"a right click in it", on(right, 12), told, "- " + both},
		{"a right click, it gone", on(right, 21), told, "- page"},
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
	p.walk([]step{
		{"a name", p.entered("clear; echo arch.txt"), p.shown,
			lines("arch.txt", "$")},
		{"a click on it", p.send(click(left, name)...), cur,
			"arch.txt"},
		{"a word", p.entered("clear; echo marks"), p.shown,
			lines("marks", "$")},
		{"a click on it, and a wait", p.send(click(left, plain)...),
			func() string {
				time.Sleep(600 * time.Millisecond)
				return p.shown()
			}, lines("marks", "$")},
		{"this stays", nil, cur, "arch.txt"},
	})
}

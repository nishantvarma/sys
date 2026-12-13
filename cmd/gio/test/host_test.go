package main

import (
	"bytes"
	"fmt"
	"image"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// stand gives a test's programs a home of their own, sh with a $ prompt,
// and stand-ins, each a script by its name, on the path before sys's bin.
func stand(t *testing.T, ins map[string]string) {
	dir := t.TempDir()
	for name, body := range ins {
		os.WriteFile(filepath.Join(dir, name),
			[]byte(text("#!/bin/sh", body)), 0o755)
	}
	bin, err := filepath.Abs("../../../bin")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", t.TempDir())
	t.Setenv("SHELL", "/bin/sh")
	t.Setenv("PS1", "$ ")
	t.Setenv("PATH", dir+":"+bin+":"+os.Getenv("PATH"))
}

// said is a new file for a stand-in to write down what it is asked, and that
// file as a step reads it, without a last newline.
func said(t *testing.T) (file string, read func() string) {
	file = filepath.Join(t.TempDir(), "said")
	return file, func() string {
		b, _ := os.ReadFile(file)
		return strings.TrimSuffix(string(b), "\n")
	}
}

// xclip is an xclip that keeps X's primary selection in file.
func xclip(file string) string {
	return `case $1 in -o) cat ` + file + `;; *) cat >` + file + `;; esac`
}

// teller is a program that adds each call to file as a line, how it was
// called.
func teller(file string) string { return `echo "$*" >>` + file }

// handed is teller, and what the program was given: - messages.
func handed(file string) string { return `echo "$* $(cat)" >>` + file }

// host is a window the test draws, as gio would, and drives.
type host struct {
	t     *testing.T
	dir   string // the frame's folder
	s     *fr
	v     *window
	r     *input.Router // its queue comes in with each frame
	size  image.Point
	ops   op.Ops
	ended bool // a frame ended the window
}

// The window's size for a frame of panes, and for one text.
var frame, page = image.Pt(1500, 800), image.Pt(760, 560)

// hosted is a window on frame s, which runs on dir, and ends its programs with
// the test.
func hosted(t *testing.T, dir string, s *fr, size image.Point) *host {
	t.Helper()
	t.Cleanup(func() {
		for _, tabs := range s.tabs {
			for _, p := range tabs {
				if p.cmd != nil && p.cmd.Process != nil {
					p.cmd.Process.Kill()
				}
			}
		}
	})
	v, err := newWindow(s)
	if err != nil {
		t.Fatal(err)
	}
	return &host{t: t, dir: dir, s: s, v: v, r: new(input.Router),
		size: size}
}

// started is fr's frame on dir as it starts, its panel out of sight, handed
// its slots as fr -w hands them.
func started(t *testing.T, dir string) *host {
	t.Helper()
	slots, err := exec.Command("fr", "slots").Output()
	if err != nil {
		t.Fatal(err)
	}
	s, err := start(dir, bytes.NewReader(slots))
	if err != nil {
		t.Fatal(err)
	}
	return hosted(t, dir, s, frame)
}

// framed is started with its panel shown as ` t shows it, for most steps are
// on its terminals.
func framed(t *testing.T, dir string) *host {
	t.Helper()
	h := started(t, dir)
	h.s.hidden = false
	return h
}

// alone is a frame of one slot, which runs line on dir.
func alone(t *testing.T, dir, line string) *host {
	t.Helper()
	one := filepath.Join(t.TempDir(), "one")
	os.WriteFile(one, []byte(text("#!/bin/sh", "exec "+line)), 0o755)
	frame := fmt.Sprintf(`[{"name":"one","weight":100,"run":%q}]`, one)
	s, err := start(dir, strings.NewReader(frame))
	if err != nil {
		t.Fatal(err)
	}
	return hosted(t, dir, s, page)
}

// draw draws a frame.
func (h *host) draw() {
	h.ops.Reset()
	gtx := layout.Context{Ops: &h.ops, Source: h.r.Source(),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(h.size)}
	h.ended = h.v.draw(gtx) || h.ended
	h.r.Frame(&h.ops)
}

// until draws till ok holds, then till the programs are quiet, and says
// whether ok holds.
func (h *host) until(ok func() bool) bool {
	for end := time.Now().Add(5 * time.Second); !ok() &&
		time.Now().Before(end); {
		h.draw()
		time.Sleep(20 * time.Millisecond)
	}
	for quiet, end := 0, time.Now().Add(time.Second); quiet < 10 &&
		time.Now().Before(end); quiet++ {
		if len(h.v.news) > 0 {
			quiet = 0
		}
		h.draw()
		time.Sleep(20 * time.Millisecond)
	}
	return ok()
}

// step is a thing done, by name, and what must hold after it: got says
// what holds, and it must come to be want.
type step struct {
	what string
	do   func()
	got  func() string
	want string
}

// walk does each step in turn, the window drawn till its want holds, and stops
// at one whose want never comes.
func (h *host) walk(steps []step) {
	h.t.Helper()
	for _, s := range steps {
		if s.do != nil {
			s.do()
		}
		if !h.until(func() bool { return s.got() == s.want }) {
			h.t.Fatalf("%s: %q, want %q", s.what, s.got(), s.want)
		}
	}
}

// The steps a person does: events as they come, text typed, and a line of it
// with return after, a key pressed, and the pointer moved onto cell x, y of
// pane p, where the window drew it last, or a button clicked there.
func (h *host) send(evs ...event.Event) func() {
	return func() { h.r.Queue(evs...) }
}

func (h *host) types(text string) func() {
	return h.send(key.EditEvent{Text: text})
}

func (h *host) entered(text string) func() {
	return h.send(key.EditEvent{Text: text}, press(key.NameReturn, 0))
}

func (h *host) hit(name key.Name, m key.Modifiers) func() {
	return h.send(press(name, m))
}

func (h *host) onto(p *pane, x, y int) func() {
	return func() { h.r.Queue(move(h.middle(p, x, y))) }
}

func (h *host) clickOn(p *pane, b pointer.Buttons, x, y int) func() {
	return func() { h.r.Queue(click(b, h.middle(p, x, y))...) }
}

// middle is the middle of cell x, y of pane p.
func (h *host) middle(p *pane, x, y int) f32.Point {
	return at(corner(h.v, p), h.v.text.cell, x, y)
}

// pane is the one a slot shows.
func (h *host) pane(slot string) *pane { return h.s.panes[slot] }

// row is the row of fm its cursor is on.
func (h *host) row() string { return cursor(&h.pane("fm").app) }

// follows is fm's row and ed's file, ed being the lens view's first tab.
func (h *host) follows() string {
	return strings.TrimSpace(h.row() + " " +
		head(&h.s.tabs["view"][0].app, h.dir))
}

// edits is ed's mode, and its first line.
func (h *host) edits() string {
	ed := h.s.tabs["view"][0]
	if len(ed.state) == 0 || len(ed.rows) == 0 {
		return ""
	}
	return ed.state[0] + " " + ed.rows[0].Text
}

// seen is each pane the frame draws, by name, in the order drawn, the one with
// the eye marked >, and a / where a row of them starts.
func (h *host) seen() string {
	s := ""
	for i, x := range h.v.hits {
		switch {
		case i == 0:
		case x.area.Min.Y != h.v.hits[i-1].area.Min.Y:
			s += " / "
		default:
			s += " "
		}
		if x.p == h.s.order[h.s.eye] {
			s += ">"
		}
		s += x.p.name
	}
	return s
}

// The frame as seen gives it: its panel hidden, the eye on fm or on the view;
// and its panel shown, the eye on fm, on the view or on the panel.
const (
	hidden     = ">fm view"
	viewHidden = "fm >view"
	fmEye      = ">fm view / shell"
	viewEye    = "fm >view / shell"
	shellEye   = "fm view / >shell"
)

// places is the panes in cells, each where it stands, as X gives a window's
// geometry: wide x high + left + top.
func (h *host) places() string {
	var each []string
	for _, x := range h.v.hits {
		name := x.p.name
		if x.p == h.s.order[h.s.eye] {
			name = ">" + name
		}
		a, cw := x.area, h.v.text.cell
		each = append(each, fmt.Sprintf("%s %dx%d+%d+%d", name,
			a.Dx()/cw, a.Dy()/cellH, a.Min.X/cw, a.Min.Y/cellH))
	}
	return strings.Join(each, " ")
}

// lens is the lens view's bar.
func (h *host) lens() string { return bar(h.v, "view") }

func press(name key.Name, m key.Modifiers) key.Event {
	return key.Event{Name: name, Modifiers: m, State: key.Press}
}

func click(b pointer.Buttons, pt f32.Point) []event.Event {
	return []event.Event{
		pointer.Event{Kind: pointer.Press, Source: pointer.Mouse,
			Buttons: b, Position: pt},
		pointer.Event{Kind: pointer.Release, Source: pointer.Mouse,
			Position: pt},
	}
}

func move(pt f32.Point) pointer.Event {
	return pointer.Event{Kind: pointer.Move, Source: pointer.Mouse,
		Position: pt}
}

func notch(pt f32.Point, when time.Duration) pointer.Event {
	return pointer.Event{Kind: pointer.Scroll, Source: pointer.Mouse,
		Position: pt, Scroll: f32.Pt(0, 1), Time: when}
}

// at is the middle of cell x, y of a pane at corner c, where cw is a
// column's width.
func at(c image.Point, cw, x, y int) f32.Point {
	return f32.Pt(float32(c.X+x*cw+cw/2), float32(c.Y+y*cellH+cellH/2))
}

// corner is the top left of where the window drew pane p last.
func corner(v *window, p *pane) image.Point {
	for _, h := range v.hits {
		if h.p == p {
			return h.area.Min
		}
	}
	return image.Point{}
}

// chip is where a tab's name stands on a slot's bar, as last drawn.
func chip(v *window, slot, name string) f32.Point {
	for _, b := range v.bars {
		for _, c := range b.chips {
			if b.slot == slot && c.Name == name {
				return at(b.area.Min, v.text.cell, c.From+1, 0)
			}
		}
	}
	return f32.Point{}
}

// bar is a slot's tab line as the window drew it, a word per name, the
// tab shown marked >.
func bar(v *window, slot string) string {
	var names []string
	for _, b := range v.bars {
		if b.slot != slot {
			continue
		}
		k, _ := v.s.tabBar(slot, b.area.Dx()/v.text.cell)
		for _, r := range k.runs {
			for _, w := range strings.Fields(r.text) {
				if r.bold { // the tab shown
					w = ">" + w
				}
				names = append(names, w)
			}
		}
	}
	return strings.Join(names, " ")
}

// cursor is the row of fm's, or the line of ed's, the cursor is on.
func cursor(a *app) string {
	if a.tree == nil {
		return ""
	}
	for _, k := range a.tree.Kids {
		if k.Cur {
			return k.Text
		}
	}
	if a.isText() && a.cur < len(a.rows) {
		return a.rows[a.cur].Text
	}
	return ""
}

// head is the file a text is, or the folder fm is in, from dir.
func head(a *app, dir string) string {
	if a.tree == nil {
		return ""
	}
	p := a.tree.ID
	if a.isText() {
		p = a.tree.Text
	}
	rel, err := filepath.Rel(dir, p)
	if err != nil {
		return p
	}
	return rel
}

// shows is a pane as the window draws it, one line per row, without the
// blanks at their ends.
func shows(p *pane) []string {
	return strings.Split(textOf(p.strips()), "\n")
}

// holds is whether a pane, as the window draws it, holds each line whole.
func holds(p *pane, lines ...string) bool {
	drawn := shows(p)
	for _, l := range lines {
		if !slices.Contains(drawn, l) {
			return false
		}
	}
	return true
}

// lines is a text of these rows, one a line, without a last newline.
func lines(rows ...string) string { return strings.Join(rows, "\n") }

// text is these rows as a file holds them, each ended by a newline.
func text(rows ...string) string { return strings.Join(rows, "\n") + "\n" }

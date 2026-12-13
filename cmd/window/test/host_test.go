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

	. "sys/lib/char"
	"sys/lib/tty"
	"sys/lib/win"
)

// TestMain keeps every test, and what it starts, off the user's display, tmux,
// window and home.
func TestMain(m *testing.M) {
	home, err := os.MkdirTemp("", "window")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(home)
	for _, name := range []string{"DISPLAY", "TMUX", "TMUX_PANE", "FR",
		"FR_WINDOW", "FR_TAB"} {
		os.Setenv(name, "")
	}
	os.Setenv("TMUX_TMPDIR", home)
	os.Setenv("HOME", home)
	m.Run()
}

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
		return strings.TrimSuffix(string(b), NL)
	}
}

// clipped is a way to read what the clipboard holds, and primary what X's
// primary selection does, without a last newline.
func (h *host) clipped() func() string {
	return func() string { return h.w.last(tty.Clipboard) }
}

func (h *host) primary() func() string {
	return func() string {
		return strings.TrimSuffix(h.w.last(tty.Primary), NL)
	}
}

// teller is a program that adds each call to file as a line, how it was
// called.
func teller(file string) string { return `echo "$*" >>` + file }

// handed is teller, and what the program was given: - messages.
func handed(file string) string { return `echo "$* $(cat)" >>` + file }

// memory is a window in memory: what comes to it, and what was asked of the
// desktop.
type memory struct {
	events chan win.Event
	drawn  chan bool // each picture, if a test asks for it
	hand   bool
	copied map[string][]string // to each selection
	asked  []string            // the rest, a line each
}

func (m *memory) Events() <-chan win.Event { return m.events }
func (m *memory) Draw(*image.RGBA) {
	select {
	case m.drawn <- true:
	default:
	}
}
func (m *memory) Hand(on bool) { m.hand = on }
func (m *memory) Point(at image.Point) {
	m.asked = append(m.asked, fmt.Sprint("point ", at))
}
func (m *memory) Copy(sel, text string) {
	m.copied[sel] = append(m.copied[sel], text)
}
func (m *memory) Paste(sel string) {
	m.events <- win.Event{Key: &win.Key{Name: tty.KPaste,
		Text: m.last(sel)}}
}
func (m *memory) Full()  { m.asked = append(m.asked, "full") }
func (m *memory) Alert() { m.asked = append(m.asked, "alert") }

// last is what a selection holds.
func (m *memory) last(sel string) string {
	if c := m.copied[sel]; len(c) > 0 {
		return c[len(c)-1]
	}
	return ""
}

// host is a frame in a window in memory, which the test draws and drives.
type host struct {
	t    *testing.T
	dir  string // the frame's folder
	s    *fr
	v    *window
	w    *memory
	size image.Point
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
	w := &memory{events: make(chan win.Event, 64),
		copied: map[string][]string{}}
	v, err := newWindow(s, w)
	if err != nil {
		t.Fatal(err)
	}
	return &host{t: t, dir: dir, s: s, v: v, w: w, size: size}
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

// draw draws a frame, of the host's size.
func (h *host) draw() {
	if h.v.pic == nil || h.v.pic.Rect.Max != h.size {
		h.v.take(win.Event{Size: &h.size})
	}
	h.v.draw()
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
		if len(h.s.events) > 0 {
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

// came has events come to the window.
func (h *host) came(evs ...win.Event) {
	for _, e := range evs {
		h.w.events <- e
	}
}

// The steps a person does: events as they come, text typed, and a line of it
// with return after, a key pressed, the pointer moved onto cell x, y of pane
// p, where the window drew it last, or a button clicked there, and the window
// made cols wide.
func (h *host) send(evs ...win.Event) func() {
	return func() { h.came(evs...) }
}

func (h *host) types(text string) func() {
	return h.send(letters(text))
}

func (h *host) entered(text string) func() {
	return h.send(letters(text), press("ENTER"))
}

// stroke is what is typed, a line's end as return and a tab as tab, and the
// frame it makes (seen).
type stroke struct{ keys, frame string }

func (h *host) strokes(rows []stroke) {
	h.t.Helper()
	keys := map[string]win.Event{NL: press("ENTER"), TAB: press("TAB")}
	for _, r := range rows {
		var evs []win.Event
		for _, k := range r.keys {
			e, named := keys[string(k)]
			if !named {
				e = letters(string(k))
			}
			evs = append(evs, e)
		}
		h.walk([]step{{r.keys, h.send(evs...), h.seen, r.frame}})
	}
}

func (h *host) hit(name string) func() { return h.send(press(name)) }

func (h *host) onto(p *pane, x, y int) func() {
	return func() { h.came(mouse(0, h.middle(p, x, y))) }
}

func (h *host) clickOn(p *pane, b int, x, y int) func() {
	return func() { h.came(click(b, h.middle(p, x, y))...) }
}

func (h *host) wide(cols int) func() {
	return func() { h.size.X = cols * h.v.text.cell }
}

// middle is the middle of cell x, y of pane p.
func (h *host) middle(p *pane, x, y int) image.Point {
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

// seen is the tabs the frame draws, each by its name, in the order drawn: the
// one with the eye is marked >, and a / parts the rows they stand in.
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
		s += x.p.tab
	}
	return s
}

// The frame as seen gives it: its panel hidden, the eye on fm or on the view;
// and its panel shown, the eye on fm, on the view or on the panel.
const (
	hidden     = ">fm edit"
	viewHidden = "fm >edit"
	fmEye      = ">fm edit / %1"
	viewEye    = "fm >edit / %1"
	shellEye   = "fm edit / >%1"
)

// lens is the lens view's bar.
func (h *host) lens() string { return bar(h.v, "view") }

// letters is a key that types text, and press one as tty names it, C-S-LEFT,
// or a letter with ctrl held, C-c.
func letters(text string) win.Event {
	return win.Event{Key: &win.Key{Text: text}}
}

func press(name string) win.Event {
	var k win.Key
	name, k.Ctrl = strings.CutPrefix(name, "C-")
	k.Name, k.Shift = strings.CutPrefix(name, "S-")
	if len(k.Name) == 1 {
		k.Name, k.Text = "", k.Name
	}
	return win.Event{Key: &k}
}

// The mouse's buttons, the wheel's two last: a notch of it is a click of one.
const left, middle, right, up, down = 1, 2, 4, 8, 16

func mouse(buttons int, at image.Point) win.Event {
	return win.Event{Mouse: &win.Mouse{At: at, Buttons: buttons}}
}

func click(b int, at image.Point) []win.Event {
	return []win.Event{mouse(b, at), mouse(0, at)}
}

// at is the middle of cell x, y of a pane at corner c, where cw is a
// column's width.
func at(c image.Point, cw, x, y int) image.Point {
	return image.Pt(c.X+x*cw+cw/2, c.Y+y*cellH+cellH/2)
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
func chip(v *window, slot, name string) image.Point {
	for _, b := range v.bars {
		for _, c := range b.chips {
			if b.slot == slot && c.Name == name {
				return at(b.area.Min, v.text.cell, c.From+1, 0)
			}
		}
	}
	return image.Point{}
}

// bar is a slot's tab line as the window drew it, a word per name, the
// tab shown marked >.
func bar(v *window, slot string) string {
	var names []string
	for _, b := range v.bars {
		if b.slot != slot {
			continue
		}
		drawn, _ := v.s.tabBar(slot, b.area.Dx()/v.text.cell)
		for _, r := range drawn {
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
	return strings.Split(textOf(p.strips()), NL)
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
func lines(rows ...string) string { return strings.Join(rows, NL) }

// seq is the numbers from one to another, as seq prints them.
func seq(from, to int) string {
	var rows []string
	for i := from; i <= to; i++ {
		rows = append(rows, fmt.Sprint(i))
	}
	return lines(rows...)
}

// text is these rows as a file holds them, each ended by a newline.
func text(rows ...string) string { return strings.Join(rows, NL) + NL }

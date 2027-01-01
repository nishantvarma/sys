package main

import (
	"cmp"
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
	"sys/lib/desk"
	"sys/lib/state"
	"sys/lib/tty"
	"sys/lib/win"
)

// TestMain keeps every test, and what it starts, off the user's display, tmux,
// window and home. The names that all desks share are those of this tree,
// which is found once, for a window goes to the folder of its desk.
func TestMain(m *testing.M) {
	home, err := os.MkdirTemp("", "window")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(home)
	for _, name := range []string{"DISPLAY", "TMUX", "TMUX_PANE", "FR",
		"FR_WINDOW", "card"} {
		os.Setenv(name, "")
	}
	os.Setenv("TMUX_TMPDIR", home)
	os.Setenv("HOME", home)
	desk.Tree, _ = filepath.Abs("../../..")
	m.Run()
}

// stand gives a test's programs a home of their own, sh with a $ prompt,
// and stand-ins, each a script by its name, on the path before sys's bin.
func stand(t *testing.T, ins map[string]string) {
	for _, need := range []string{"9", "rc"} {
		if _, err := exec.LookPath(need); err != nil {
			t.Skip("no ", need, ", for what a name runs")
		}
	}
	dir := t.TempDir()
	for name, body := range ins {
		os.WriteFile(filepath.Join(dir, name),
			[]byte(text("#!/bin/sh", body)), 0o755)
	}
	bin := filepath.Join(desk.Tree, "bin")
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
func (h *rig) clipped() func() string {
	return func() string { return h.w.last(tty.Clipboard) }
}

func (h *rig) primary() func() string {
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
	shape  win.Shape
	copied map[string][]string // to each selection
	asked  []string            // the rest, a line each
	made   []image.Point       // the size of each slot, as it was made
	slots  map[int]win.Slot    // as they were drawn last
	keys   string              // who has the keys, all of them or ` alone
	heard  []string            // the times said of keys and presses
}

func (m *memory) Events() <-chan win.Event { return m.events }
func (m *memory) Draw(_ *image.RGBA, slots map[int]win.Slot) {
	m.slots = slots
	select {
	case m.drawn <- true:
	default:
	}
}
func (m *memory) Shape(s win.Shape) { m.shape = s }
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
func (m *memory) Slot(size image.Point) int {
	m.made = append(m.made, size)
	return len(m.made)
}

func (m *memory) Keys(slot int, all bool) {
	m.keys = fmt.Sprint(slot, map[bool]string{true: " all"}[all])
}

// Heard keeps each time once, and says which was passed on.
func (m *memory) Heard(at time.Duration, pass bool) {
	is := fmt.Sprint(int(at))
	if slices.Contains(m.heard, is) || slices.Contains(m.heard, is+"+") {
		return
	}
	if pass {
		is += "+"
	}
	m.heard = append(m.heard, is)
}

func (m *memory) Close(slot int) {
	m.asked = append(m.asked, fmt.Sprint("close ", slot))
}

// last is what a selection holds.
func (m *memory) last(sel string) string {
	if c := m.copied[sel]; len(c) > 0 {
		return c[len(c)-1]
	}
	return ""
}

// rig is a desk in a window in memory, which the test draws and drives.
type rig struct {
	t    *testing.T
	dir  string // the desk's folder
	s    *host
	v    *window
	w    *memory
	size image.Point

	answers chan string // what fr says, run apart (asks)
	told    string      // what it said last
}

// work is the desk that most tests are on: fm, what looks at this, ed first,
// and a terminal of 14 rows; and away the same, its terminal put away.
const work = `= _:25 | (_ / _:15)
fm
view  = edit
  edit  ed
  read  ol read
  diff  ol diff
  hist  ol hist
  info  ol info
shell
  1  $SHELL
`

var away = strings.Replace(work, "shell", "shell  -", 1)

// alone is a desk of one group, which runs a sentence.
func alone(sentence string) string { return text("one  " + sentence) }

// opened is a window of 166 by 40 letters on the desk of this text, in folder
// dir. Its programs end with the test.
func opened(t *testing.T, dir, text string) *rig {
	t.Helper()
	h := made(t, dir, text)
	h.draw()
	return h
}

// made is one that has read nothing yet.
func made(t *testing.T, dir, text string) *rig {
	t.Helper()
	at := state.Path("desk", "none")
	os.MkdirAll(filepath.Dir(at), 0o755)
	os.WriteFile(at, []byte(text), 0o644)
	s, err := newHost(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for _, p := range s.programs {
			if p.cmd != nil && p.cmd.Process != nil {
				p.cmd.Process.Kill()
			}
		}
		s.lock.Close()
	})
	w := &memory{events: make(chan win.Event, 64),
		copied: map[string][]string{}}
	v, err := newWindow(s, w)
	if err != nil {
		t.Fatal(err)
	}
	return &rig{t: t, dir: dir, s: s, v: v, w: w,
		size: image.Pt(1500, 800), answers: make(chan string, 4)}
}

// draw draws the window, of the rig's size.
func (h *rig) draw() {
	if h.v.pic == nil || h.v.pic.Rect.Max != h.size {
		h.v.take(win.Event{Size: &h.size})
	}
	h.v.draw()
}

// until draws till ok holds, then till the programs are quiet, and says
// whether ok holds.
func (h *rig) until(ok func() bool) bool {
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
func (h *rig) walk(steps []step) {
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
func (h *rig) came(evs ...win.Event) {
	for _, e := range evs {
		h.w.events <- e
	}
}

// The steps a person does: events as they come, text typed, and a line of it
// with return after, a key pressed, the pointer moved onto cell x, y of
// program p, or a button clicked there, and the window made cols wide.
func (h *rig) send(evs ...win.Event) func() {
	return func() { h.came(evs...) }
}

func (h *rig) types(text string) func() {
	return h.send(letters(text))
}

func (h *rig) entered(text string) func() {
	return h.send(letters(text), press("ENTER"))
}

// stroke is what is typed, a line's end as return and a tab as tab, and what
// shows then (seen).
type stroke struct{ keys, seen string }

func (h *rig) strokes(rows []stroke) {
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
		h.walk([]step{{r.keys, h.send(evs...), h.seen, r.seen}})
	}
}

func (h *rig) hit(name string) func() { return h.send(press(name)) }

func (h *rig) onto(p *program, x, y int) func() {
	return func() { h.came(mouse(0, h.middle(p, x, y))) }
}

func (h *rig) clickOn(p *program, b int, x, y int) func() {
	return func() { h.came(click(b, h.middle(p, x, y))...) }
}

func (h *rig) wide(cols int) func() {
	return func() { h.size.X = cols * h.v.text.cell }
}

// text is what the desk's text says now.
func (h *rig) text() string {
	now, _ := os.ReadFile(state.Path("desk", "none"))
	return string(now)
}

// writes is a step that writes the desk's text, of which run has the news.
func (h *rig) writes(text string) func() {
	return func() {
		state.Put(state.Path("desk", "none"), []byte(text))
		h.s.events <- news{}
	}
}

// asks is a step that runs fr with words, as a program in the window does, and
// asksIn the same with env added at the end of its environment. fr waits on
// the window, which answers only as it draws on, so it runs apart, and what it
// says is kept (answered).
func (h *rig) asks(words ...string) func() { return h.asksIn(nil, words...) }

func (h *rig) asksIn(env []string, words ...string) func() {
	return func() {
		go func() {
			c := exec.Command("fr", words...)
			c.Env = append(slices.Clip(h.s.env), env...)
			out, _ := c.CombinedOutput()
			h.answers <- strings.TrimRight(string(out), NL)
		}()
	}
}

func (h *rig) answered() string {
	select {
	case h.told = <-h.answers:
	default:
	}
	return h.told
}

// middle is the middle of cell x, y of program p.
func (h *rig) middle(p *program, x, y int) image.Point {
	return at(h.v.bodyOf(p).Min, h.v.text.cell, x, y)
}

// on is the program of a name, or for a group the one that shows there.
func (h *rig) on(name string) *program {
	p, _ := h.s.named(name, desk.Run{})
	return p
}

// row is the row of fm its cursor is on.
func (h *rig) row() string { return cursor(&h.on("fm").app) }

// follows is fm's row and ed's file.
func (h *rig) follows() string {
	ed := &h.on("edit").app
	return strings.TrimSpace(h.row() + " " + head(ed, h.dir))
}

// edits is ed's mode, and its first line.
func (h *rig) edits() string {
	ed := h.on("edit")
	if len(ed.state) == 0 || len(ed.rows) == 0 {
		return ""
	}
	return ed.state[0] + " " + ed.rows[0].Text
}

// seen is the names in sight, from the top and from the left: the one with the
// eye is marked >, and a / parts the rows they stand in.
func (h *rig) seen() string {
	s, spots := "", h.s.screen.Shown()
	slices.SortFunc(spots, func(a, b *desk.Spot) int {
		return cmp.Or(a.At.Y-b.At.Y, a.At.X-b.At.X)
	})
	for i, x := range spots {
		switch {
		case i == 0:
		case x.At.Y != spots[i-1].At.Y:
			s += " / "
		default:
			s += " "
		}
		if h.s.program(x.Run) == h.s.eye {
			s += ">"
		}
		s += cmp.Or(x.Run.Name, x.Run.Group)
	}
	return s
}

// The desk as seen gives it: its terminal away, the eye on fm or on the view;
// and with it, the eye on fm, on the view or on the terminal.
const (
	fmAlone   = ">fm edit"
	viewAlone = "fm >edit"
	fmEye     = ">fm edit / 1"
	viewEye   = "fm >edit / 1"
	shellEye  = "fm edit / >1"
)

// group is the one that has a name, and shows, or else the desk.
func (h *rig) group(name string) *desk.Spot {
	for _, g := range h.s.screen.All() {
		if g.In != nil && g.Kids != nil && g.Shows() &&
			g.Run.Group == name {
			return g
		}
	}
	return h.s.screen
}

// tag is the row of names of a group, or of the desk, a > before each that
// shows.
func (h *rig) tag(group string) string {
	var out []string
	on := h.group(group)
	for _, w := range h.v.tag(on) {
		if w.Shows() {
			w.Text = ">" + w.Text
		}
		out = append(out, w.Text)
	}
	return strings.Join(out, " ")
}

// clickAt is a click with button b on a name of a group's tag, or the desk's.
func (h *rig) clickAt(b int, group, name string) func() {
	return func() { h.came(click(b, h.named(group, name))...) }
}

// named is where a name stands, on a group's tag or else the desk's.
func (h *rig) named(group, name string) image.Point {
	g, cell := h.group(group), h.v.text.cell
	for _, w := range h.v.tag(g) {
		if w.Text == name {
			return at(image.Pt(g.At.X*cell, g.At.Y*cellH), cell,
				w.X, 0)
		}
	}
	h.t.Fatalf("%s has no %s", group, name)
	return image.Point{}
}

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

// at is the middle of cell x, y of a program at corner c, where cw is a
// column's width.
func at(c image.Point, cw, x, y int) image.Point {
	return image.Pt(c.X+x*cw+cw/2, c.Y+y*cellH+cellH/2)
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

// shows is a program as the window draws it, one line per row, without the
// blanks at their ends.
func shows(p *program) []string { return strings.Split(p.read(), NL) }

// holds is whether a program, as the window draws it, holds each line whole.
func holds(p *program, lines ...string) bool {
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

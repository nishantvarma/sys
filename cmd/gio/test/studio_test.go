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

// arch is arch.txt, a text and not a note: a line, a part under it, what
// it says and to what, and a line naming messages.
const arch = "work  on one tree\n" +
	"  programs  fm moves, ed types, the lens sees\n" +
	"    → cur  its row\n" +
	"    → tree  typed\n" +
	"  tree  files, down to a note's parts\n" +
	"see messages\n"

// figure is messages, a note: doc/design/view's messages as a picture, with
// fm in the program's lane saying draw to term, in the view's lane.
const figure = "messages\n\nprogram\n  fm\n    → term  draw\nview\n  term\n"

// folder is the case the tests carry, sys's design in small: page, an
// empty folder, and arch.txt and messages.
func folder(t *testing.T) string {
	dir := t.TempDir()
	os.Mkdir(filepath.Join(dir, "page"), 0o755)
	os.WriteFile(filepath.Join(dir, "arch.txt"), []byte(arch), 0o644)
	os.WriteFile(filepath.Join(dir, "messages"), []byte(figure), 0o644)
	return dir
}

// stand gives a test's programs a home of their own, sh with a $ prompt,
// and stand-ins, each a script by its name, on the path before sys's bin.
func stand(t *testing.T, ins map[string]string) {
	dir := t.TempDir()
	for name, body := range ins {
		os.WriteFile(filepath.Join(dir, name),
			[]byte("#!/bin/sh\n"+body+"\n"), 0o755)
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

// framed is studio's frame on dir as started, its panel shown as ` t
// shows it, for most steps are on its terminals.
func framed(t *testing.T, dir string) (*studio, *window) {
	s, v := started(t, dir)
	s.hidden = false
	return s, v
}

// started is studio's frame on dir as it starts, its panel out of sight,
// in a window the test draws (drive), handed its slots as studio -w hands
// them.
func started(t *testing.T, dir string) (*studio, *window) {
	slots, err := exec.Command("studio", "slots").Output()
	if err != nil {
		t.Fatal(err)
	}
	s, err := start(dir, bytes.NewReader(slots))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for _, tabs := range s.tabs {
			for _, p := range tabs {
				if p.cmd != nil && p.cmd.Process != nil {
					p.cmd.Process.Kill()
				}
			}
		}
	})
	v, err := newWindow(s, true)
	if err != nil {
		t.Fatal(err)
	}
	return s, v
}

// alone is a window on one program at the other end of its pipe, the
// program given only a home and a path, outside tmux.
func alone(t *testing.T, args ...string) *window {
	c := exec.Command(args[0], args[1:]...)
	c.Env = []string{"HOME=" + os.Getenv("HOME"),
		"PATH=" + os.Getenv("PATH"), "DISPLAY=" + os.Getenv("DISPLAY")}
	to, _ := c.StdinPipe()
	from, _ := c.StdoutPipe()
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Process.Kill(); c.Wait() })
	v, err := newWindow(piped(from, to), false)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// drive draws v at size as gio would, r's queue coming in with each
// frame. until draws till ok holds, then till the programs are quiet, and
// says whether ok holds; ended says whether a frame ended the window.
func drive(v *window, size image.Point) (r *input.Router,
	until func(ok func() bool) bool, ended func() bool) {
	r = new(input.Router)
	var ops op.Ops
	done := false
	frame := func() {
		ops.Reset()
		gtx := layout.Context{Ops: &ops, Source: r.Source(),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(size)}
		done = v.draw(gtx) || done
		r.Frame(&ops)
		time.Sleep(20 * time.Millisecond)
	}
	until = func(ok func() bool) bool {
		for end := time.Now().Add(5 * time.Second); !ok() &&
			time.Now().Before(end); {
			frame()
		}
		for quiet, end := 0, time.Now().Add(time.Second); quiet < 10 &&
			time.Now().Before(end); quiet++ {
			if len(v.news) > 0 {
				quiet = 0
			}
			frame()
		}
		return ok()
	}
	return r, until, func() bool { return done }
}

func send(r *input.Router, evs ...event.Event) func() {
	return func() { r.Queue(evs...) }
}

func types(r *input.Router, text string) func() {
	return send(r, key.EditEvent{Text: text})
}

func press(name key.Name, m key.Modifiers) key.Event {
	return key.Event{Name: name, Modifiers: m, State: key.Press}
}

func entered(r *input.Router, text string) func() {
	return send(r, key.EditEvent{Text: text}, press(key.NameReturn, 0))
}

// step is a thing done, by name, and what must hold after it: got says
// what holds, and it must come to be want.
type step struct {
	what string
	do   func()
	got  func() string
	want string
}

// walk does each step in turn, the window drawn till its want holds, and
// stops at one whose want never comes.
func walk(t *testing.T, until func(ok func() bool) bool, steps []step) {
	t.Helper()
	for _, s := range steps {
		if s.do != nil {
			s.do()
		}
		if !until(func() bool { return s.got() == s.want }) {
			t.Fatalf("%s: %q, want %q", s.what, s.got(), s.want)
		}
	}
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

// onto is a step that moves the pointer onto cell x, y of pane p, where
// the window drew it last.
func onto(r *input.Router, v *window, p *pane, x, y int) func() {
	return func() { r.Queue(move(at(corner(v, p), v.text.cell, x, y))) }
}

// clickOn is a step that clicks button b on cell x, y of pane p, where
// the window drew it last.
func clickOn(r *input.Router, v *window, p *pane, b pointer.Buttons,
	x, y int) func() {
	return func() {
		r.Queue(click(b, at(corner(v, p), v.text.cell, x, y))...)
	}
}

// The frame as panes gives it: its panel hidden, the eye on fm or on the
// view; and its panel shown, the eye on fm, on the view or on the panel.
const (
	hidden     = ">fm view"
	viewHidden = "fm >view"
	fmEye      = ">fm view / shell"
	viewEye    = "fm >view / shell"
	shellEye   = "fm view / >shell"
)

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

// follows is fm's row and ed's file, ed being the lens view's first tab.
func follows(s *studio, dir string) string {
	return strings.TrimSpace(cursor(&s.panes["fm"].app) + " " +
		head(&s.tabs["view"][0].app, dir))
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

// panes is each pane the frame draws, by name, in the order drawn, the one
// with the eye marked >, and a / where a row of them starts.
func panes(v *window) string {
	s := ""
	for i, h := range v.hits {
		switch {
		case i == 0:
		case h.area.Min.Y != v.hits[i-1].area.Min.Y:
			s += " / "
		default:
			s += " "
		}
		if h.p == v.s.order[v.s.eye] {
			s += ">"
		}
		s += h.p.name
	}
	return s
}

// places is the panes in cells, each where it stands, as X gives a
// window's geometry: wide x high + left + top.
func places(v *window) string {
	var each []string
	for _, h := range v.hits {
		name := h.p.name
		if h.p == v.s.order[v.s.eye] {
			name = ">" + name
		}
		a, cw := h.area, v.text.cell
		each = append(each, fmt.Sprintf("%s %dx%d+%d+%d", name,
			a.Dx()/cw, a.Dy()/cellH, a.Min.X/cw, a.Min.Y/cellH))
	}
	return strings.Join(each, " ")
}

// The window lays out the frame on its input, with no studio to read it
// from: a frame of one shell is a terminal of the window's own.
func TestFrameIn(t *testing.T) {
	stand(t, nil)
	t.Setenv("PATH", "/usr/bin:/bin") // no sys's bin, so no studio
	frame := `[{"name":"shell","weight":100,"panel":true}]`
	s, err := start(t.TempDir(), strings.NewReader(frame))
	if err != nil {
		t.Fatal(err)
	}
	got := ""
	for _, p := range s.order {
		if p.cmd != nil && p.cmd.Process != nil {
			defer p.cmd.Process.Kill()
		}
		got += fmt.Sprintf("%s terminal %t\n", p.name, p.term != nil)
	}
	if want := "shell terminal true\n"; got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}
}

// The eye goes to the pane a key or the pointer gives it: ` o the next,
// ` ; the one before, an arrow the one that way; a move within its pane
// leaves it where it is.
func TestEye(t *testing.T) {
	stand(t, nil)
	s, v := framed(t, folder(t))
	r, until, _ := drive(v, image.Pt(1500, 800))
	fm, ed, sh := s.panes["fm"], s.panes["view"], s.panes["shell"]
	seen := func() string { return panes(v) }
	way := func(arrow key.Name) func() { // the prefix, then an arrow
		return send(r, key.EditEvent{Text: "`"}, press(arrow, 0))
	}
	walk(t, until, []step{
		{"fm drawn", nil, func() string { return cursor(&fm.app) },
			"page"},
		{"the pointer on fm", onto(r, v, fm, 8, 8), seen, fmEye},
		{"` o", types(r, "`o"), seen, viewEye},
		{"` ;", types(r, "`;"), seen, fmEye},
		{"` ;", types(r, "`;"), seen, viewEye},
		{"` left", way(key.NameLeftArrow), seen, fmEye},
		{"` left, no pane that way", way(key.NameLeftArrow), seen,
			fmEye},
		{"` down", way(key.NameDownArrow), seen, shellEye},
		{"` up, back to where it came from", way(key.NameUpArrow),
			seen, fmEye},
		{"` right", way(key.NameRightArrow), seen, viewEye},
		{"` right, no pane that way", way(key.NameRightArrow), seen,
			viewEye},
		{"the pointer on the view", onto(r, v, ed, 8, 8), seen,
			viewEye},
		{"the pointer on fm", onto(r, v, fm, 8, 8), seen, fmEye},
		{"` ;", types(r, "`;"), seen, viewEye},
		{"the pointer moves within fm", onto(r, v, fm, 9, 8), seen,
			viewEye},
		{"the pointer on the shell", onto(r, v, sh, 4, 2), seen,
			shellEye},
	})
}

// ` t, f12 and studio panel hide the panel and show it, the eye leaving
// it for the pane it came from, and coming back.
func TestPanel(t *testing.T) {
	stand(t, nil)
	s, v := started(t, folder(t))
	r, until, _ := drive(v, image.Pt(1500, 800))
	seen := func() string { return panes(v) }
	f12 := send(r, press(key.NameF12, 0))
	// studio waits on the window, which answers only as its frames go
	// on, so it runs apart
	panel := func(args ...string) func() {
		return func() {
			c := exec.Command("studio", append([]string{"panel"},
				args...)...)
			c.Env = s.env
			go func() {
				if out, err := c.CombinedOutput(); err != nil {
					t.Errorf("studio panel: %v: %s", err,
						out)
				}
			}()
		}
	}
	walk(t, until, []step{
		{"the frame, as it starts", nil, seen, hidden},
		{"` t", types(r, "`t"), seen, shellEye},
		{"the pointer on the view", onto(r, v, s.panes["view"], 8, 8),
			seen, viewEye},
		{"` t", types(r, "`t"), seen, viewHidden},
		{"` t", types(r, "`t"), seen, shellEye},
		{"studio panel hide", panel("hide"), seen, viewHidden},
		{"studio panel", panel(), seen, shellEye},
		{"f12", f12, seen, viewHidden},
		{"f12", f12, seen, shellEye},
	})
}

// fm's cursor, moved by a key or a click, takes ed with it.
func TestFollow(t *testing.T) {
	dir := folder(t)
	stand(t, nil)
	s, v := started(t, dir)
	r, until, _ := drive(v, image.Pt(1500, 800))
	shown := func() string { return follows(s, dir) }
	walk(t, until, []step{
		{"the frame drawn", nil, shown, "page"},
		{"j", types(r, "j"), shown, "arch.txt arch.txt"},
		{"j", types(r, "j"), shown, "messages messages"},
		{"a click on arch.txt", clickOn(r, v, s.panes["fm"],
			pointer.ButtonPrimary, 8, 6), shown,
			"arch.txt arch.txt"},
	})
}

// A click on ed's mode, on its status line, turns it: normal to insert,
// and back.
func TestMode(t *testing.T) {
	dir := folder(t)
	stand(t, nil)
	s, v := started(t, dir)
	r, until, _ := drive(v, image.Pt(1500, 800))
	ed := s.panes["view"]
	shown := func() string { return follows(s, dir) }
	text := func() string { // ed's mode, and its first line
		if len(ed.state) == 0 || len(ed.rows) == 0 {
			return ""
		}
		return ed.state[0] + " " + ed.rows[0].Text
	}
	walk(t, until, []step{
		{"the frame drawn", nil, shown, "page"},
		{"j", types(r, "j"), shown, "arch.txt arch.txt"},
	})
	// ed's mode, on its status line, its last row by now
	mode := clickOn(r, v, ed, pointer.ButtonPrimary, 1, ed.high-1)
	walk(t, until, []step{
		{"the pointer on the view", onto(r, v, ed, 1, ed.high-1),
			func() string { return panes(v) }, viewHidden},
		{"i Z", types(r, "iZ"), text, "insert Zwork  on one tree"},
		{"a click on the mode", mode, text,
			"normal Zwork  on one tree"},
		{"a click on the mode", mode, text,
			"insert Zwork  on one tree"},
		{"esc", send(r, press(key.NameEscape, 0)), text,
			"normal Zwork  on one tree"},
	})
}

// The lens view's bar turns its tabs: tab shows the one shown before, or
// with none the next; a click on a name shows that tab; and the prefix and
// a digit show the tab at that place.
func TestLensBar(t *testing.T) {
	stand(t, nil)
	s, v := started(t, folder(t))
	r, until, _ := drive(v, image.Pt(1500, 800))
	lens := func() string { return bar(v, "view") }
	log := func() { // a click on log, where the bar has it by then
		r.Queue(click(pointer.ButtonPrimary,
			chip(v, "view", "log"))...)
	}
	walk(t, until, []step{
		{"the lens view's bar", nil, lens,
			">source render diff log object"},
		{"the pointer on the view", onto(r, v, s.panes["view"], 8, 8),
			func() string { return panes(v) }, viewHidden},
		{"tab", send(r, press(key.NameTab, 0)), lens,
			"source >render diff log object"},
		{"a click on log", log, lens,
			"source render diff >log object"},
		{"` 1", types(r, "`1"), lens,
			">source render diff log object"},
		{"tab, back", send(r, press(key.NameTab, 0)), lens,
			"source render diff >log object"},
	})
}

// The way in and back, zoomed: right on a file in fm reads it, e edits it, q
// comes back to fm, and v and esc go to the diff and back; left too, on the
// render's top row folded. The zoom goes with the eye.
func TestInOut(t *testing.T) {
	stand(t, nil)
	s, v := started(t, folder(t))
	r, until, _ := drive(v, image.Pt(1500, 800))
	// the pane with the eye, the one in the view's place, and the zoom
	at := func() string {
		p := s.order[s.eye]
		zoom := ""
		if s.zoomed {
			zoom = " zoomed"
		}
		return p.name + " " + s.panes["view"].tab + zoom
	}
	esc := send(r, press(key.NameEscape, 0))
	left := send(r, press(key.NameLeftArrow, 0))
	walk(t, until, []step{
		{"the frame drawn", nil, func() string {
			return cursor(&s.panes["fm"].app)
		}, "page"},
		{"j", types(r, "j"), func() string {
			return cursor(&s.panes["fm"].app)
		}, "arch.txt"},
		{"f1", send(r, press(key.NameF1, 0)), at, "fm source zoomed"},
		{"right", send(r, press(key.NameRightArrow, 0)), at,
			"view render zoomed"},
		{"e", types(r, "e"), at, "view source zoomed"},
		{"q", types(r, "q"), at, "fm source zoomed"},
		{"v", types(r, "v"), at, "view diff zoomed"},
		{"esc", esc, at, "fm diff zoomed"},
		{"esc, once too many", esc, at, "fm diff zoomed"},
		{"right", send(r, press(key.NameRightArrow, 0)), at,
			"view render zoomed"},
		{"H, left", func() { types(r, "gH")(); left() }, at,
			"fm render zoomed"},
	})
}

// q in fm asks first while ed holds work, which stays on its file as fm
// moves; a second q ends the frame, the work let go.
func TestQuit(t *testing.T) {
	dir := folder(t)
	stand(t, nil)
	s, v := started(t, dir)
	r, until, ended := drive(v, image.Pt(1500, 800))
	fm, ed := s.panes["fm"], s.panes["view"]
	shown := func() string { return follows(s, dir) }
	seen := func() string { return panes(v) }
	text := func() string { // ed's mode, and its first line
		if len(ed.state) == 0 || len(ed.rows) == 0 {
			return ""
		}
		return ed.state[0] + " " + ed.rows[0].Text
	}
	quit := func() string {
		switch {
		case ended():
			return "the frame ended"
		case fm.gone || ed.gone:
			return "a program ended"
		}
		return fm.status
	}
	file := func() string {
		b, _ := os.ReadFile(filepath.Join(dir, "arch.txt"))
		return string(b)
	}
	walk(t, until, []step{
		{"the frame drawn", nil, shown, "page"},
		{"j", types(r, "j"), shown, "arch.txt arch.txt"},
		{"the pointer on the view", onto(r, v, ed, 8, 8), seen,
			viewHidden},
		{"i Z esc", send(r, key.EditEvent{Text: "iZ"},
			press(key.NameEscape, 0)), text,
			"normal Zwork  on one tree"},
		{"the pointer on fm", onto(r, v, fm, 8, 8), seen, hidden},
		{"j", types(r, "j"), shown, "messages arch.txt"},
		{"q", types(r, "q"), quit,
			"unsaved in ed: arch.txt — q again to discard"},
		{"q", types(r, "q"), quit, "the frame ended"},
		{"arch.txt, after", nil, file, arch},
	})
}

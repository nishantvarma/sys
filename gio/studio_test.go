package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/gpu/headless"
	"gioui.org/io/event"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"sys/vt"
)

// arch is arch.txt, design/arch's work in a text, not a note: a line, a
// part under it, what it says and to what, and a line naming messages
const arch = "work  on one tree\n" +
	"  programs  fm moves, ed types, the lens sees\n" +
	"    → cur  its row\n" +
	"    → tree  typed\n" +
	"  tree  files, down to a note's parts\n" +
	"see messages\n"

// figure is messages, a note: design/view's messages as a picture, fm, in
// the program's lane, saying draw to term, in the view's
const figure = "messages\n\nprogram\n  fm\n    → term  draw\nview\n  term\n"

// folder is the case the tests carry, sys's design in small: page, a
// folder of nothing yet, arch.txt and messages
func folder(t *testing.T) string {
	dir := t.TempDir()
	os.Mkdir(filepath.Join(dir, "page"), 0o755)
	os.WriteFile(filepath.Join(dir, "arch.txt"), []byte(arch), 0o644)
	os.WriteFile(filepath.Join(dir, "messages"), []byte(figure), 0o644)
	return dir
}

// stand gives a test's programs a home of their own, sh at a $ prompt,
// and stand-ins, a script by its name, on the path before sys's bin
func stand(t *testing.T, ins map[string]string) {
	dir := t.TempDir()
	for name, body := range ins {
		os.WriteFile(filepath.Join(dir, name),
			[]byte("#!/bin/sh\n"+body+"\n"), 0o755)
	}
	bin, err := filepath.Abs("../bin")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", t.TempDir())
	t.Setenv("SHELL", "/bin/sh")
	t.Setenv("PS1", "$ ")
	t.Setenv("PATH", dir+":"+bin+":"+os.Getenv("PATH"))
}

// framed is studio's frame on dir, in a window the test draws (drive)
func framed(t *testing.T, dir string) (*studio, *window) {
	s, err := start(dir)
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

// alone is a window on one program at the other end of its pipe, given a
// home and a path alone, outside tmux
func alone(t *testing.T, args ...string) *window {
	c := exec.Command(args[0], args[1:]...)
	c.Env = []string{"HOME=" + os.Getenv("HOME"),
		"PATH=" + os.Getenv("PATH")}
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

// drive draws v at size as gio would, r's queue coming in with a frame:
// until draws till ok holds, then till the programs are quiet, and says
// if ok holds; ended, whether a frame ended the window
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

// send is a step that queues events to r
func send(r *input.Router, evs ...event.Event) func() {
	return func() { r.Queue(evs...) }
}

// types is a step that types text
func types(r *input.Router, text string) func() {
	return send(r, key.EditEvent{Text: text})
}

// press is key name pressed, the modifiers m held
func press(name key.Name, m key.Modifiers) key.Event {
	return key.Event{Name: name, Modifiers: m, State: key.Press}
}

// entered is a step that types a line, Return ending it
func entered(r *input.Router, text string) func() {
	return send(r, key.EditEvent{Text: text}, press(key.NameReturn, 0))
}

// click is button b pressed at point pt, and let go
func click(b pointer.Buttons, pt f32.Point) []event.Event {
	return []event.Event{
		pointer.Event{Kind: pointer.Press, Source: pointer.Mouse,
			Buttons: b, Position: pt},
		pointer.Event{Kind: pointer.Release, Source: pointer.Mouse,
			Position: pt},
	}
}

// move is the pointer moved to point pt, no button held
func move(pt f32.Point) pointer.Event {
	return pointer.Event{Kind: pointer.Move, Source: pointer.Mouse,
		Position: pt}
}

// notch is the wheel turned a notch down at point pt, at time when
func notch(pt f32.Point, when time.Duration) pointer.Event {
	return pointer.Event{Kind: pointer.Scroll, Source: pointer.Mouse,
		Position: pt, Scroll: f32.Pt(0, 1), Time: when}
}

// at is the middle of cell x, y of a pane at corner c, cw a column
func at(c image.Point, cw, x, y int) f32.Point {
	return f32.Pt(float32(c.X+x*cw+cw/2), float32(c.Y+y*cellH+cellH/2))
}

// corner is the top left of where the window drew pane p last
func corner(v *window, p *pane) image.Point {
	for _, h := range v.hits {
		if h.p == p {
			return h.area.Min
		}
	}
	return image.Point{}
}

// chip is where a tab's name stands on a slot's bar, as last drawn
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

// cursor is the row of fm's, or the line of ed's, the cursor is on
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

// head is the file a text is, or the folder fm is in, from dir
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

// follows is fm's row and ed's file, the lens view's first tab
func follows(s *studio, dir string) string {
	return strings.TrimSpace(cursor(&s.panes["fm"].app) + " " +
		head(&s.tabs["view"][0].app, dir))
}

// stripText is a strip's text, its runs joined
func stripText(k *strip) string {
	var b strings.Builder
	for _, r := range k.runs {
		b.WriteString(r.text)
	}
	return b.String()
}

// shows is a pane as the window draws it, a line a row, its blanks after
func shows(p *pane) []string {
	if p.tree == nil {
		return nil
	}
	ls := p.list()
	if p.isText() {
		ls = p.source()
	}
	var lines []string
	for _, l := range ls {
		lines = append(lines, strings.TrimRight(stripText(l), " "))
	}
	return lines
}

// holds is whether a pane, as the window draws it, holds each line whole
func holds(p *pane, lines ...string) bool {
	drawn := shows(p)
	for _, l := range lines {
		if !slices.Contains(drawn, l) {
			return false
		}
	}
	return true
}

// screen is a terminal as the window draws it, the blanks after cut
func screen(t *vt.Term) string {
	_, rows := t.Size()
	var lines []string
	for y := range rows {
		k := row(t.Line(y), false)
		lines = append(lines, strings.TrimRight(stripText(k), " "))
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

// bar is a slot's tab line as the window drew it, the tab shown marked >
func bar(v *window, slot string) string {
	var line strings.Builder
	for _, b := range v.bars {
		if b.slot != slot {
			continue
		}
		k, _ := v.s.tabBar(slot, b.area.Dx()/v.text.cell)
		for _, r := range k.runs {
			if r.bg != "" { // the tab shown, lit
				r.text = ">" + r.text[1:]
			}
			line.WriteString(r.text)
		}
	}
	return strings.TrimSpace(line.String())
}

// panes is each pane the frame draws, in cells, as X says a window's
// place, wide x high + left + top, the one with the eye marked >
func panes(v *window) string {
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

// out is where a test's pictures go: $OUT, to keep them
func out(t *testing.T) string {
	if d := os.Getenv("OUT"); d != "" {
		return d
	}
	return t.TempDir()
}

// The frame, driven as a person drives it: a step, and what it shows.
func TestStudio(t *testing.T) {
	dir := folder(t)
	stand(t, nil)
	s, v := framed(t, dir)
	r, until, ended := drive(v, image.Pt(1500, 800))
	fm, ed := s.panes["fm"], s.panes["view"]
	if !until(func() bool { return cursor(&fm.app) == "page" }) {
		t.Fatalf("fm drew %q, want page", cursor(&fm.app))
	}
	cw := v.text.cell
	onArch := at(corner(v, fm), cw, 8, 8)       // under . and .. and page/
	mode := at(corner(v, ed), cw, 1, ed.high-1) // on ed's status line
	render := chip(v, "view", "render")
	panel := func(args ...string) func() {
		return func() {
			c := exec.Command("studio", append([]string{"panel"},
				args...)...)
			c.Env = s.env
			if out, err := c.CombinedOutput(); err != nil {
				t.Fatalf("studio panel: %v: %s", err, out)
			}
		}
	}
	shown := func() string { return follows(s, dir) }
	seen := func() string { return panes(v) }
	lens := func() string { return bar(v, "view") }
	text := func() string { // ed's mode, and its first line
		if len(ed.state) == 0 || len(ed.rows) == 0 {
			return ""
		}
		return ed.state[0] + " " + ed.rows[0].Text
	}
	words := func(l string) string {
		return strings.Join(strings.Fields(l), " ")
	}
	page := func() string { // the line naming page/, and the one under
		ls := shows(fm)
		for i := 0; i+1 < len(ls); i++ {
			if strings.Contains(ls[i], "page/") {
				return words(ls[i]) + "\n" + words(ls[i+1])
			}
		}
		return ""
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
	left := pointer.ButtonPrimary
	j, q, lay := types(r, "j"), types(r, "q"), types(r, "t")
	ctrlW := send(r, press("W", key.ModCtrl))
	altT := send(r, press("T", key.ModAlt))
	f1 := send(r, press(key.NameF1, 0))
	onMode := send(r, click(left, mode)...)
	toView, toFm := send(r, move(mode)), send(r, move(onArch))
	// the frame as drawn, the eye on fm, on the view, on the panel
	fmEye := ">fm 56x24+0+0 view 92x23+57+1 shell 150x15+0+25"
	viewEye := "fm 56x24+0+0 >view 92x23+57+1 shell 150x15+0+25"
	shellEye := "fm 56x24+0+0 view 92x23+57+1 >shell 150x15+0+25"
	for _, c := range []struct {
		what string
		do   func()
		got  func() string
		want string
	}{
		{"j", j, shown, "arch.txt arch.txt"},
		{"j", j, shown, "messages messages"},
		{"t", lay, page, "page/ arch.txt\nfolder file 156 now"},
		{"t", lay, page, "3 page/\n4 arch.txt 156 now"},
		{"a click on arch.txt", send(r, click(left, onArch)...), shown,
			"arch.txt arch.txt"},
		{"ctrl-w", ctrlW, seen, viewEye},
		{"f1", f1, seen, ">view 150x39+0+1"},
		{"f1", f1, seen, viewEye},
		{"i Z", types(r, "iZ"), text, "insert Zwork  on one tree"},
		{"a click on the mode", onMode, text,
			"normal Zwork  on one tree"},
		{"a click on the mode", onMode, text,
			"insert Zwork  on one tree"},
		{"esc", send(r, press(key.NameEscape, 0)), text,
			"normal Zwork  on one tree"},
		{"the lens view's bar", nil, lens,
			">source  outline  render  diff"},
		{"tab", send(r, press(key.NameTab, 0)), lens,
			"source >outline  render  diff"},
		{"a click on render", send(r, click(left, render)...), lens,
			"source  outline >render  diff"},
		{"alt-t", altT, seen, "fm 56x40+0+0 >view 92x39+57+1"},
		{"alt-t", altT, seen, shellEye},
		{"studio panel hide", panel("hide"), seen,
			">fm 56x40+0+0 view 92x39+57+1"},
		{"studio panel", panel(), seen, shellEye},
		{"ctrl-w", ctrlW, seen, fmEye},
		{"the pointer on the view", toView, seen, viewEye},
		{"the pointer on fm", toFm, seen, fmEye},
		{"j", j, shown, "messages arch.txt"},
		{"q", q, quit, "unsaved in ed: arch.txt — q again to discard"},
		{"q", q, quit, "the frame ended"},
		{"arch.txt, after", nil, file, arch},
	} {
		if c.do != nil {
			c.do()
		}
		if !until(func() bool { return c.got() == c.want }) {
			t.Fatalf("%s: %q, want %q", c.what, c.got(), c.want)
		}
	}
}

// The frame as the gpu draws it, kept in $OUT, on the folder or on $SHOT.
func TestShot(t *testing.T) {
	dir, file := folder(t), "arch.txt"
	if d := os.Getenv("SHOT"); d != "" {
		dir, file = d, "README.md"
	}
	stand(t, nil)
	s, v := framed(t, dir)
	size := image.Pt(1500, 800)
	r, until, _ := drive(v, size)
	fm := &s.panes["fm"].app
	until(func() bool { return cursor(fm) != "" })
	for cursor(fm) != file {
		was := cursor(fm)
		r.Queue(key.EditEvent{Text: "j"})
		if !until(func() bool { return cursor(fm) != was }) {
			t.Fatalf("fm stopped on %s, before %s", was, file)
		}
	}
	want := file + " " + file
	if !until(func() bool { return follows(s, dir) == want }) {
		t.Fatalf("ed follows fm: %q, want %q", follows(s, dir), want)
	}
	gpu, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Fatal(err)
	}
	defer gpu.Release()
	var ops op.Ops
	v.draw(layout.Context{Ops: &ops,
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(size)})
	if err := gpu.Frame(&ops); err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rectangle{Max: size})
	if err := gpu.Screenshot(img); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(out(t), "studio.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	png.Encode(f, img)
}

package main

import (
	"image"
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

	"sys/lib/outline"
)

// The buttons and the wheel work on a text and a view as on the terminal.
func TestMouse(t *testing.T) {
	dir := folder(t)
	said := filepath.Join(t.TempDir(), "said")
	primary := filepath.Join(t.TempDir(), "primary")
	t.Setenv("DISPLAY", ":none")
	stand(t, map[string]string{ // a p that writes down what it is handed
		"p":     `{ echo "$*"; cat; echo; } >>` + said,
		"xclip": xclip(primary),
	})
	held := func() string {
		b, _ := os.ReadFile(primary)
		return string(b)
	}
	handed := func() string { b, _ := os.ReadFile(said); return string(b) }
	left, middle, right := pointer.ButtonPrimary, pointer.ButtonTertiary,
		pointer.ButtonSecondary
	twice := func(pt f32.Point) []event.Event { // a notch, as X reports it
		e := notch(pt, time.Second)
		return []event.Event{e, e}
	}

	v := alone(t, "ed", "-s", filepath.Join(dir, "arch.txt"))
	r, until, _ := drive(v, image.Pt(760, 560))
	ed, cw := v.s.order[0], v.text.cell
	first := strings.Split(arch, "\n")[0]
	on := func(w string, i int) f32.Point { // rune i of w, on line 1
		x := gutter + strings.Index(first, w) + i
		return at(image.Point{}, cw, x, 0)
	}
	drag := []event.Event{
		pointer.Event{Kind: pointer.Press, Source: pointer.Mouse,
			Buttons: left, Position: on("work", 0)},
		pointer.Event{Kind: pointer.Move, Source: pointer.Mouse,
			Buttons: left, Position: on("work", 3)},
		pointer.Event{Kind: pointer.Release, Source: pointer.Mouse,
			Position: on("work", 3)},
	}
	line := func() string { return cursor(&ed.app) }
	sel := func() string { return outline.Selected(ed.tree) }
	byEd := "-\ntree\n-a -\nwork\n"
	walk(t, until, []step{
		{"ed drawn", nil, line, "work  on one tree"},
		{"a notch", send(r, twice(on("work", 0))...), line,
			"    → tree  typed"},
		{"a drag over work", send(r, drag...), sel, "work"},
		{"work in primary", nil, held, "work"},
		{"a right click on tree", send(r, click(right,
			on("tree", 0))...), handed, "-\ntree\n"},
		{"a middle click in work", send(r, click(middle,
			on("work", 1))...), handed, byEd},
	})

	v = alone(t, "fm", "-s", dir)
	r, until, _ = drive(v, image.Pt(760, 560))
	fm := v.s.order[0]
	row := func(n int) f32.Point { // fm's row n, from 1, three lines down
		return at(image.Point{}, cw, 6, 2+n)
	}
	where := func() string {
		return head(&fm.app, dir) + "/" + cursor(&fm.app)
	}
	a := filepath.Join(dir, "arch.txt")
	walk(t, until, []step{
		{"fm drawn", nil, where, "./page"},
		{"a notch", send(r, twice(row(3))...), where, "./arch.txt"},
		{"a click on messages", send(r, click(left, row(5))...), where,
			"./messages"},
		{"a middle click on arch.txt", send(r, click(middle,
			row(4))...), handed, byEd + "-a -\n" + a + "\n"},
		{"a right click on page", send(r, click(right, row(3))...),
			where, "page/.."},
	})
}

// In the frame what opens a file takes the eye to ed, fm's enter and a
// right click in ed's text alike, and no window opens beside.
func TestLook(t *testing.T) {
	if _, err := exec.LookPath("9"); err != nil {
		t.Skip("no 9, for sys's rc scripts")
	}
	dir := folder(t)
	beside := filepath.Join(t.TempDir(), "st")
	stand(t, map[string]string{"st": "touch " + beside})
	s, v := framed(t, dir)
	r, until, _ := drive(v, image.Pt(1500, 800))
	shown := func() string { return follows(s, dir) }
	walk(t, until, []step{{"the frame drawn", nil, shown, "page"}})
	n := strings.Count(arch, "\n") // its lines, the last see messages
	m := at(corner(v, s.panes["view"]), v.text.cell,
		gutter+len("see "), n-1)
	seen := func() string {
		at := follows(s, dir) + ", the eye on " + s.order[s.eye].name
		if _, err := os.Stat(beside); err == nil {
			at += ", a window beside"
		}
		return at
	}
	walk(t, until, []step{
		{"j", types(r, "j"), seen, "arch.txt arch.txt, the eye on fm"},
		{"return", send(r, press(key.NameReturn, 0)), seen,
			"arch.txt arch.txt, the eye on view"},
		{"a right click on messages",
			send(r, click(pointer.ButtonSecondary, m)...), seen,
			"messages messages, the eye on view"},
	})
}

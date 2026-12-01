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
	"gioui.org/io/pointer"

	"sys/outline"
)

// The buttons and the wheel do on a text and on a view as on the terminal.
func TestMouse(t *testing.T) {
	dir := folder(t)
	said := filepath.Join(t.TempDir(), "said")
	stand(t, map[string]string{ // a p that writes down what it is handed
		"p": `{ echo "$*"; cat; echo; } >>` + said,
	})
	handed := func() string { b, _ := os.ReadFile(said); return string(b) }
	left, middle, right := pointer.ButtonPrimary, pointer.ButtonTertiary,
		pointer.ButtonSecondary
	twice := func(pt f32.Point) []event.Event { // a notch, as X says it
		e := notch(pt, time.Second)
		return []event.Event{e, e}
	}
	type step struct {
		what string
		evs  []event.Event
		got  func() string
		want string
	}

	v := alone(t, "ed", "-s", filepath.Join(dir, "arch.txt"))
	r, until, _ := drive(v, image.Pt(760, 560))
	ed, cw := v.s.order[0], v.text.cell
	first := strings.Split(arch, "\n")[0]
	on := func(w string, i int) f32.Point { // rune i of w, on line 1
		g := gutter(strings.Count(arch, "\n"))
		return at(image.Point{}, cw, g+strings.Index(first, w)+i, 0)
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
	for _, c := range []step{
		{"ed drawn", nil, line, "work  on one tree"},
		{"a notch", twice(on("work", 0)), line, "    → tree  typed"},
		{"a drag over work", drag, sel, "work"},
		{"a right click on tree", click(right, on("tree", 0)), handed,
			"-\ntree\n"},
		{"a middle click in work", click(middle, on("work", 1)),
			handed, byEd},
	} {
		r.Queue(c.evs...)
		if !until(func() bool { return c.got() == c.want }) {
			t.Fatalf("ed, %s: %q, want %q", c.what, c.got(),
				c.want)
		}
	}

	v = alone(t, "fm", "-s", dir)
	r, until, _ = drive(v, image.Pt(760, 560))
	fm := v.s.order[0]
	row := func(n int) f32.Point { // fm's row n, from 1, five lines down
		return at(image.Point{}, cw, 6, 4+n)
	}
	where := func() string {
		return head(&fm.app, dir) + "/" + cursor(&fm.app)
	}
	a := filepath.Join(dir, "arch.txt")
	for _, c := range []step{
		{"fm drawn", nil, where, "./page"},
		{"a notch", twice(row(3)), where, "./arch.txt"},
		{"a click on messages", click(left, row(5)), where,
			"./messages"},
		{"a middle click on arch.txt", click(middle, row(4)), handed,
			byEd + "-a -\n" + a + "\n"},
		{"a right click on page", click(right, row(3)), where,
			"page/.."},
	} {
		r.Queue(c.evs...)
		if !until(func() bool { return c.got() == c.want }) {
			t.Fatalf("fm, %s: %q, want %q", c.what, c.got(),
				c.want)
		}
	}
}

// In the frame a right click on a file in ed's text takes the eye there.
func TestLook(t *testing.T) {
	if _, err := exec.LookPath("9"); err != nil {
		t.Skip("no 9, for sys's rc scripts")
	}
	dir := folder(t)
	stand(t, nil)
	s, v := framed(t, dir)
	r, until, _ := drive(v, image.Pt(1500, 800))
	if !until(func() bool { return follows(s, dir) == "page" }) {
		t.Fatalf("the frame shows %q, want page", follows(s, dir))
	}
	n := strings.Count(arch, "\n") // its lines, the last see messages
	m := at(corner(v, s.panes["view"]), v.text.cell,
		gutter(n)+len("see "), n-1)
	look := send(r, click(pointer.ButtonSecondary, m)...)
	seen := func() string {
		return follows(s, dir) + ", the eye on " + s.order[s.eye].name
	}
	for _, c := range []struct {
		what string
		do   func()
		want string
	}{
		{"j", types(r, "j"), "arch.txt arch.txt, the eye on fm"},
		{"a right click on messages", look,
			"messages messages, the eye on view"},
	} {
		c.do()
		if !until(func() bool { return seen() == c.want }) {
			t.Fatalf("%s: %q, want %q", c.what, seen(), c.want)
		}
	}
}

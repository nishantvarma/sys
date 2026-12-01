package main

import (
	"image"
	"testing"

	"gioui.org/io/event"
	"gioui.org/io/key"
)

// fm, at the other end of the window's pipe, takes its keys from gio.
func TestPiped(t *testing.T) {
	dir := folder(t)
	stand(t, nil)
	v := alone(t, "fm", "-s", dir)
	r, until, _ := drive(v, image.Pt(760, 560))
	p := v.s.order[0]
	where := func() string { // fm's folder and its row, and a prompt
		s := head(&p.app, dir) + "/" + cursor(&p.app)
		if p.asking {
			s += " asks " + p.prompt
		}
		return s
	}
	for _, c := range []struct {
		what string
		key  event.Event
		want string
	}{
		{"fm drawn", nil, "./page"},
		{"j", key.EditEvent{Text: "j"}, "./arch.txt"},
		{"up", press(key.NameUpArrow, 0), "./page"},
		{"return", press(key.NameReturn, 0), "page/.."},
		{"/", key.EditEvent{Text: "/"}, "page/.. asks /"},
		{"esc", press(key.NameEscape, 0), "page/.."},
	} {
		if c.key != nil {
			r.Queue(c.key)
		}
		if !until(func() bool { return where() == c.want }) {
			t.Fatalf("%s: %q, want %q", c.what, where(), c.want)
		}
	}
}

package main

import (
	"image"
	"testing"

	"gioui.org/io/key"
)

// fm, at the other end of the window's pipe, takes its keys from gio:
// the view's, a move and a search, whose line the window asks, and fm's
// own, enter.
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
	walk(t, until, []step{
		{"fm drawn", nil, where, "./page"},
		{"j", types(r, "j"), where, "./arch.txt"},
		{"up", send(r, press(key.NameUpArrow, 0)), where, "./page"},
		{"/", types(r, "/"), where, "./page asks /"},
		{"mess, return", entered(r, "mess"), where, "./messages"},
		{"/", types(r, "/"), where, "./messages asks /"},
		{"esc", send(r, press(key.NameEscape, 0)), where,
			"./messages"},
		{"up, up", send(r, press(key.NameUpArrow, 0),
			press(key.NameUpArrow, 0)), where, "./page"},
		{"return", send(r, press(key.NameReturn, 0)), where,
			"page/.."},
	})
}

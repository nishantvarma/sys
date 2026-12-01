package main

import (
	"image"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// Where a key's time goes, on a folder of LAG's: go test -run Lag -v.
func TestLag(t *testing.T) {
	dir := os.Getenv("LAG")
	if dir == "" {
		t.Skip("set LAG to a folder")
	}
	stand(t, nil)
	s, v := framed(t, dir)
	size := image.Pt(1360, 800)
	gpu, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Fatal(err)
	}
	defer gpu.Release()
	var r input.Router
	var ops op.Ops
	var build, render []time.Duration
	frame := func(timed bool) {
		a := time.Now()
		ops.Reset()
		v.draw(layout.Context{Ops: &ops, Source: r.Source(),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(size)})
		r.Frame(&ops)
		b := time.Now()
		gpu.Frame(&ops)
		if timed {
			build = append(build, b.Sub(a))
			render = append(render, time.Since(b))
		}
	}
	take := func(quiet time.Duration, each func(news)) { // news, till none
		for {
			select {
			case e := <-s.events:
				s.handle(e)
				each(e)
			case <-time.After(quiet):
				return
			}
		}
	}
	frame(false)
	take(500*time.Millisecond, func(news) {})
	frame(false)
	fm, ed := s.panes["fm"], s.panes["view"]
	file := func() string { // ed's, while it is one of dir's
		if ed.isText() && strings.HasPrefix(ed.tree.Text, dir) {
			return ed.tree.Text
		}
		return ""
	}
	var fmT, edT []time.Duration
	for i := 0; fm.tree != nil && i < len(fm.tree.Kids)-1; i++ {
		was, t0 := file(), time.Now()
		var gotFm, gotEd time.Duration
		fm.pressed("j")
		take(300*time.Millisecond, func(e news) {
			if e.m == nil || e.m.Draw == nil {
				return
			}
			if e.p == fm && gotFm == 0 {
				gotFm = time.Since(t0)
			}
			if e.p == ed && gotEd == 0 && file() != was {
				gotEd = time.Since(t0)
			}
		})
		fmT = append(fmT, gotFm)
		if gotEd > 0 && file() != "" {
			edT = append(edT, gotEd)
		}
		frame(true)
	}
	for _, c := range []struct {
		what string
		d    []time.Duration
	}{
		{"j to fm's redraw arriving", fmT},
		{"j to ed showing the new file", edT},
		{"gio: build a frame (cpu)", build},
		{"gio: render it, offscreen", render},
	} {
		slices.Sort(c.d)
		if n := len(c.d); n > 0 {
			t.Logf("%-34s median %8v  worst %8v  (%d)", c.what,
				c.d[n/2].Round(100*time.Microsecond),
				c.d[n-1].Round(100*time.Microsecond), n)
		}
	}
}

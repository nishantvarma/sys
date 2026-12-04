package main

import (
	"image"
	"testing"
	"time"

	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// Each reply from a program wakes the window, which draws only when woken.
func TestWake(t *testing.T) {
	dir := folder(t)
	stand(t, nil)
	s, v := framed(t, dir)
	woken := make(chan struct{}, 1)
	v.listen(func() {
		select {
		case woken <- struct{}{}:
		default:
		}
	})
	var r input.Router
	var ops op.Ops
	frame := func() {
		ops.Reset()
		v.draw(layout.Context{Ops: &ops, Source: r.Source(),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(image.Pt(1500, 800))})
		r.Frame(&ops)
	}
	idle := func() { // a frame a wake, till none comes for a while
		for {
			select {
			case <-woken:
				frame()
			case <-time.After(500 * time.Millisecond):
				return
			}
		}
	}
	frame()
	frame()
	idle()
	for _, c := range []struct{ key, want string }{
		{"j", "arch.txt arch.txt"},
		{"j", "messages messages"},
		{"k", "arch.txt arch.txt"},
	} {
		r.Queue(key.EditEvent{Text: c.key})
		frame() // the key's own
		idle()
		if got := follows(s, dir); got != c.want {
			t.Errorf("%s: %q, want %q", c.key, got, c.want)
		}
	}
}

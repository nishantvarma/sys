//go:build linux

package main

import (
	"image"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	gioapp "gioui.org/app"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// TestFullscreen: f11 asks the window manager to turn the window's full
// screen, the window named by its id, and the second f11 asks the same,
// for the window keeps nothing of it. A wmctrl on $PATH that writes down
// what it is asked stands in for the real one; what it gets wrong is that
// nothing turns, so whether the window comes back at its size is the
// window manager's to show
func TestFullscreen(t *testing.T) {
	bin := t.TempDir()
	asked := filepath.Join(bin, "asked")
	wmctrl := []byte("#!/bin/sh\necho \"$@\" >>" + asked + "\n")
	if err := os.WriteFile(bin+"/wmctrl", wmctrl, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	r, w := io.Pipe()
	defer w.Close()
	v, err := newWindow(piped(r, io.Discard), false)
	if err != nil {
		t.Fatal(err)
	}
	v.view = gioapp.X11ViewEvent{Window: 0x2a00003}
	var router input.Router
	var ops op.Ops
	frame := func() {
		ops.Reset()
		v.draw(layout.Context{Ops: &ops, Source: router.Source(),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(image.Pt(760, 560))})
		router.Frame(&ops)
	}
	// f11 presses it and waits, five seconds at most, for wmctrl to have
	// been asked n times: what it was asked, a line an ask
	f11 := func(n int) string {
		router.Queue(key.Event{Name: key.NameF11, State: key.Press})
		frame()
		for end := time.Now().Add(5 * time.Second); ; {
			b, _ := os.ReadFile(asked)
			if strings.Count(string(b), "\n") >= n ||
				time.Now().After(end) {
				return string(b)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	frame()
	const want = "-i -r 0x2a00003 -b toggle,fullscreen\n"
	if got := f11(1); got != want {
		t.Fatalf("f11: asked %q, want %q", got, want)
	}
	if got := f11(2); got != want+want {
		t.Fatalf("f11 again: asked %q, want %q twice", got, want)
	}
}

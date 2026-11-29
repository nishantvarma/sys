//go:build linux

// the window on X11: its icon (icon.go), which it puts on itself, and
// full screen, which is the window manager's. The window manager keeps
// whether the window is full screen, and the size it goes back to, so
// f11 asks it to turn and the window keeps nothing. gio's own full screen
// is wrong here: leaving it, gio resizes the window to the size it had
// in it, the screen's, so it never comes back: Configure in
// https://git.sr.ht/~eliasnaur/gio/blob/v0.10.3/app/os_x11.go
package main

/*
#cgo pkg-config: x11
#include <X11/Xlib.h>
#include <X11/Xatom.h>

// seticon puts an icon, n cardinals as _NET_WM_ICON holds them, on
// window w, by the window's own connection, which gio made safe to share
// among threads (XInitThreads)
static void seticon(Display *d, Window w, long *icon, int n) {
	Atom a = XInternAtom(d, "_NET_WM_ICON", False);
	XChangeProperty(d, w, a, XA_CARDINAL, 32, PropModeReplace,
		(unsigned char *)icon, n);
	XFlush(d);
}
*/
import "C"

import (
	"fmt"
	"image/color"
	"os/exec"

	gioapp "gioui.org/app"
)

// netwmicon is the icon as EWMH's _NET_WM_ICON holds it, drawn at 16, 32
// and 64 pixels a side: each size's width and height, then its pixels a
// row at a time
func netwmicon() []uint32 {
	var out []uint32
	for _, side := range []int{16, 32, 64} {
		out = append(out, uint32(side), uint32(side))
		m := drawn(side)
		for y := range side {
			for x := range side {
				out = append(out, argb(m.NRGBAAt(x, y)))
			}
		}
	}
	return out
}

// argb is a pixel as _NET_WM_ICON holds one, 0xAARRGGBB
func argb(c color.NRGBA) uint32 {
	return uint32(c.A)<<24 | uint32(c.R)<<16 | uint32(c.G)<<8 |
		uint32(c.B)
}

// viewed is the window given its view: kept, for its id, and its icon
// put on it (seticon)
func (v *window) viewed(e gioapp.ViewEvent) {
	v.view = e
	x, ok := e.(gioapp.X11ViewEvent)
	if !ok || !x.Valid() {
		return
	}
	icon := netwmicon()
	cards := make([]C.long, len(icon)) // a format of 32 is C's long
	for i, c := range icon {
		cards[i] = C.long(c)
	}
	C.seticon((*C.Display)(x.Display), C.Window(x.Window), &cards[0],
		C.int(len(cards)))
}

// fullscreen asks the window manager to turn the window's full screen, on
// or off, EWMH's _NET_WM_STATE_TOGGLE, naming the window by its id; by
// wmctrl, as spawn asks it of a window (`sh/spawn:/wmctrl -ir/`). An
// error has no line to be said on here
func (v *window) fullscreen() {
	x, ok := v.view.(gioapp.X11ViewEvent)
	if !ok || !x.Valid() {
		return
	}
	id := fmt.Sprintf("%#x", x.Window)
	go exec.Command("wmctrl", "-i", "-r", id,
		"-b", "toggle,fullscreen").Run()
}

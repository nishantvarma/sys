//go:build linux

// the window on X11: its icon, which it puts on itself, and full screen,
// which is the window manager's. The window manager keeps whether the
// window is full screen, and the size it goes back to, so f11 asks it to
// turn and the window keeps nothing. gio's own full screen is wrong here:
// leaving it, gio resizes the window to the size it had in it, the
// screen's, so it never comes back: Configure in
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
	"os/exec"

	gioapp "gioui.org/app"

	"sys/tty"
)

// icon is the window's icon, sys's own look: rows of a list, the
// cursor's lit with its edge, a rune a pixel in its colour (inks)
var icon = []string{
	"................",
	"................",
	"..::::::::......",
	"................",
	"..::::::::::::..",
	"................",
	"||==============",
	"||==##########==",
	"||==============",
	"................",
	"..::::::::::....",
	"................",
	"..::::::........",
	"................",
	"................",
	"................",
}

// inks are the icon's colours: the window's ground, a row's words, and
// the cursor's edge, its row and its name, as the views draw them
var inks = map[rune]string{
	'.': groundHex, ':': tty.Soft,
	'|': tty.Accent, '=': tty.Bar, '#': tty.Fore,
}

// netwmicon is the icon as EWMH's _NET_WM_ICON holds it: at 16, 32 and
// 64 pixels a side, each a pixel of the icon's grown square, so that none
// is blurred, its width and height, then its pixels a row at a time, each
// 0xAARRGGBB
func netwmicon() []uint32 {
	var out []uint32
	for _, side := range []int{16, 32, 64} {
		out = append(out, uint32(side), uint32(side))
		grown := side / len(icon)
		for y := range side {
			row := []rune(icon[y/grown])
			for x := range side {
				out = append(out, argb(inks[row[x/grown]]))
			}
		}
	}
	return out
}

// argb is a colour as the palette writes one, #rrggbb, as the icon holds
// it, opaque
func argb(c string) uint32 {
	k := hex(c)
	return 0xff<<24 | uint32(k.R)<<16 | uint32(k.G)<<8 | uint32(k.B)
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

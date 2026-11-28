//go:build linux

// the window on X11, where full screen is the window manager's: it keeps
// whether the window is, and the size it goes back to, so f11 asks it to
// turn and the window keeps nothing. gio's own full screen is wrong here:
// leaving it, gio resizes the window to the size it had in it, the
// screen's, so it never comes back: Configure in
// https://git.sr.ht/~eliasnaur/gio/blob/v0.10.3/app/os_x11.go
package main

import (
	"fmt"
	"os/exec"

	gioapp "gioui.org/app"
)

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

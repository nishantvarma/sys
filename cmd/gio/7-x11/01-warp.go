// On X11 the window moves the pointer, and asks the window manager for full
// screen. The window manager keeps whether the window is full screen and the
// size it goes back to, so f11 only asks it to turn. gio's own full screen is
// wrong here: on leaving it, gio resizes the window to the size it had in it,
// the screen's, so the window never comes back (see Configure in
// https://git.sr.ht/~eliasnaur/gio/blob/v0.10.3/app/os_x11.go).

// warp puts the pointer in pane p, a cell and a half in from its corner, once
// the eye has gone there, as sh/warp does for tmux's pane. It does not when
// the pointer is in p already, as a press or a crossing put it there, nor
// while a button is held. xdotool moves it; an error has nowhere to be said
// here.
func (v *window) warp(p *pane, cw, h int) {
	x, ok := v.view.(gioapp.X11ViewEvent)
	in, _, _, _ := v.under(v.at)
	if !ok || !x.Valid() || p == in || v.buttons != 0 {
		return
	}
	for _, hit := range v.hits {
		if hit.p == p {
			at := hit.area.Min.Add(image.Pt(cw*3/2, h*3/2))
			id := fmt.Sprintf("%#x", x.Window)
			go exec.Command("xdotool", "mousemove", "--window", id,
				strconv.Itoa(at.X), strconv.Itoa(at.Y)).Run()
		}
	}
}

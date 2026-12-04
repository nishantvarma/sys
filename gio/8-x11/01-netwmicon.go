// the window on X11: its icon (7-icon), which it puts on itself, and
// full screen, which is the window manager's. The window manager keeps
// whether the window is full screen, and the size it goes back to, so
// f11 asks it to turn and the window keeps nothing. gio's own full screen
// is wrong here: leaving it, gio resizes the window to the size it had
// in it, the screen's, so it never comes back: Configure in
// https://git.sr.ht/~eliasnaur/gio/blob/v0.10.3/app/os_x11.go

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

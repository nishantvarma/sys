// A terminal in the window is a pty and a screen, st's, as sys/vt keeps it. A
// frame's shell slot runs a shell on one, and each program has one behind its
// view, its console (`doc/design/view:/console/`). 9-window draws its rows as
// strips and hands it the keys and the mouse, as st does.

// ansi is the palette's first 16 colours (`lib/palette/2-roles/03-roles.go`)
// in red, green and blue.
var ansi = func() (p [16][3]uint8) {
	for i, c := range palette.ANSI {
		p[i] = parts(c)
	}
	return p
}()

// a terminal in the window: a frame's shell slot runs a shell on a pty,
// and each program has one behind its view, its console, where what it
// runs runs (`design/view:/console/`); its screen st's, as sys/vt keeps
// it, a row a strip; 9-window draws it and hands it the keys and the
// mouse, as st hands them

// ansi is the first 16 colours, the palette's (`palette/palette.go`), in
// red, green and blue, read once
var ansi = func() (p [16][3]uint8) {
	for i, c := range palette.ANSI {
		p[i] = parts(c)
	}
	return p
}()

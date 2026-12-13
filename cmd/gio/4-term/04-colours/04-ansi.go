// ansi is the palette's first 16 colours (`lib/palette/2-roles/03-roles.go`)
// in red, green and blue.
var ansi = func() (p [16][3]uint8) {
	for i, c := range palette.ANSI {
		p[i] = parts(c)
	}
	return p
}()

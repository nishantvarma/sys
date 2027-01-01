// ansi is the first 16 colours, by parts (`lib/look/2-roles/03-roles.go`).
var ansi = func() (p [16][3]uint8) {
	for i, c := range look.ANSI {
		p[i] = parts(c)
	}
	return p
}()

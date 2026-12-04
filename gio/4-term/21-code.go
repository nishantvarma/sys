// code is a colour as a strip names it, #rrggbb
func code(c [3]uint8) string {
	s, ok := codes[c]
	if !ok {
		if len(codes) > 4096 {
			clear(codes)
		}
		s = fmt.Sprintf("#%02x%02x%02x", c[0], c[1], c[2])
		codes[c] = s
	}
	return s
}

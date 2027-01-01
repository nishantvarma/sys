// readLine reads a line's fields. One that a list of sys has is all text.
func readLine(raw string) *Line {
	line := strings.TrimRight(raw, " "+TAB)
	f := fields.FindStringSubmatch(line)
	if a := listed.FindStringSubmatch(line); a != nil {
		f = []string{line, a[1], a[2] + a[3], "", "", "", "",
			line[len(a[1]):]}
	}
	l := &Line{in: f[1], Name: f[2], Mark: f[3] + f[5], Shape: f[6],
		Text: f[7], raw: raw}
	if f[4] != "" {
		l.At = &Place{}
		fmt.Sscanf(f[4], "%d,%d %dx%d", &l.At.X, &l.At.Y, &l.At.W,
			&l.At.H)
	}
	l.was = l.written()
	return l
}

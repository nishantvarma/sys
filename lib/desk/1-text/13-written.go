// written is the line as its fields are written, two blanks between them.
func (l *Line) written() string {
	at, shape := l.Mark, ""
	if l.At != nil {
		at = strings.TrimSpace(at + " " + l.At.String())
	}
	if l.Shape != "" {
		shape = "= " + l.Shape
	}
	return l.in + strings.Join(slices.DeleteFunc(
		[]string{l.Name, at, shape, l.Text},
		func(s string) bool { return s == "" }), "  ")
}

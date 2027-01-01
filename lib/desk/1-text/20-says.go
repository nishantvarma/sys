// says is what a line stands for: its text, or, with no names, its name.
func (l *Line) says() string {
	if l.Text == "" && len(l.List()) == 0 {
		return l.Name
	}
	return l.Text
}

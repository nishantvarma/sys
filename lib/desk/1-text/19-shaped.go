// shaped is the line that says the shape of l's list, one of no name, or l.
func (l *Line) shaped() *Line {
	if in := named(l.Kids, ""); in != nil {
		return in
	}
	return l
}

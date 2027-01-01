// String is the line as it was read, or as written where a field changed.
func (l *Line) String() string {
	if s := l.written(); s != l.was {
		return s
	}
	return l.raw
}

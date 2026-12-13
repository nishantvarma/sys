// bare is the caret, with nothing selected.
func (s sel) bare() bool { return s.anchor == s.head && !s.took }

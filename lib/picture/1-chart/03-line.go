// line is whether b is an arrow's line passing a rank, and no word.
func (b *box) line() bool { return b.bare && b.text == nil }

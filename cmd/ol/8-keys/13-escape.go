// escape is esc: out to fm, as left is (out). But while a key waits for its
// second press, the diff's d or an object's enter, esc only takes the first
// back, as any other key does (run).
func (l *lensing) escape(ev outline.Key) string {
	if l.armed != nil {
		return ""
	}
	return l.out(ev)
}

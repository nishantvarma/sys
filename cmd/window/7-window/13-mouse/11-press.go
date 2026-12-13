// press names a left press on cell at, at time now, by those before it
// (tty.Clicks), and that is what the button selects by till it is let go: the
// word, the line, or none yet.
func (v *window) press(at image.Point, now time.Duration) string {
	v.from = at
	v.selects = v.clicks.Press(at.X, at.Y, time.Time{}.Add(now))
	return v.selects
}

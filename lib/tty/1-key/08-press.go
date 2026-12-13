// Press names a left press on cell x, y at time now: none for a first, KDouble
// for a second on that cell within 400 ms, and KTriple for a third. A fourth
// is a first.
func (c *Clicks) Press(x, y int, now time.Time) string {
	soon := now.Sub(c.at) < 400*time.Millisecond
	if x != c.x || y != c.y || !soon {
		c.n = 0
	}
	c.x, c.y, c.at, c.n = x, y, now, c.n%3+1
	return []string{"", KDouble, KTriple}[c.n-1]
}

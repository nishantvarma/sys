// said takes a line of the chart, a box or some joined, a --> b --> c, and is
// whether it knows all of it.
func (c *chart) said(l string, names map[string]*box) bool {
	from, rest := c.boxed(l, names)
	for from != nil && rest != "" {
		m := joint.FindStringSubmatch(rest)
		if m == nil {
			return false
		}
		var to *box
		to, rest = c.boxed(rest[len(m[0]):], names)
		if to == nil || to == from {
			return false
		}
		c.arrows = append(c.arrows, &arrow{from: from, to: to,
			word:  strings.Trim(m[1]+m[4], ` "`),
			plain: m[2]+m[3] == "-"})
		from = to
	}
	return from != nil
}

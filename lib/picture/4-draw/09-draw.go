// Draw is the flowchart that src writes, a row a line, or why it is none.
func Draw(src string) (string, error) {
	c, err := read(src)
	if err != nil {
		return "", err
	}
	c.turned()
	c.rank()
	c.thread()
	c.order()
	c.measure()
	c.across()
	c.along()
	p := &page{right: c.right, lines: map[[2]int]int{},
		runes: map[[2]int]rune{}}
	for _, r := range c.ranks {
		for _, b := range r {
			p.box(b)
			for _, l := range b.out {
				p.link(l)
			}
		}
	}
	return strings.Join(p.rows(), "\n"), nil
}

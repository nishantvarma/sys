// read is the chart that src writes. A line it does not know is an error, for
// half a chart would say something else.
func read(src string) (*chart, error) {
	var c *chart
	names := map[string]*box{}
	for _, l := range strings.Split(src, "\n") {
		l = strings.TrimRight(strings.TrimSpace(l), "; ")
		switch m := first.FindStringSubmatch(l); {
		case l == "" || looks.MatchString(l):
		case c == nil && m != nil:
			c = &chart{right: m[1] == "LR"}
		case c == nil || !c.said(l, names):
			return nil, fmt.Errorf("no line of a flowchart: %s", l)
		}
	}
	if len(names) == 0 {
		return nil, errors.New("no chart")
	}
	return c, nil
}

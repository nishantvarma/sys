func (d *Names) String() string {
	var out []string
	for _, l := range d.all {
		out = append(out, l.String())
	}
	return strings.Join(out, NL)
}

// String is the shape as it is written, parts of one size in brackets.
func (p *Part) String() string {
	var in []string
	for _, k := range p.Kids {
		in = append(in, k.String())
	}
	s := p.Word + strings.Join(in, " "+p.Op+" ")
	if len(in) == 1 || in != nil && p.Mark != "" {
		s = "(" + s + ")"
	}
	return s + p.Mark
}

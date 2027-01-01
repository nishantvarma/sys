// many is whether p has a +.
func (p *Part) many() bool { return strings.HasSuffix(p.Mark, "+") }

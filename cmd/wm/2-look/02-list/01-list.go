// list is a program that holds no text, such as fm's folder, as lib/view lays
// it out: the head, the rows and the bottom line.
func (p *program) list() []*strip {
	var lines []*strip
	for _, rs := range p.v.Lines() {
		lines = append(lines, stripOf(rs))
	}
	return lines
}

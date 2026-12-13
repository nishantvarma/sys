// list is a pane that holds no text, such as fm's folder, as sys/view lays it
// out: the head, the rows and the bottom line.
func (p *pane) list() []*strip {
	var lines []*strip
	for _, rs := range p.v.Lines() {
		lines = append(lines, stripOf(rs))
	}
	return lines
}

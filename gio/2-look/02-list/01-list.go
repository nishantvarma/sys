// -- what is no text: sys/view's lines, drawn here

// list is the pane as sys/view lays it out, in the region the pane is,
// as on the terminal: the head, the rows, the bottom line
func (p *pane) list() []*strip {
	var lines []*strip
	for _, rs := range p.v.Lines() {
		lines = append(lines, stripOf(rs))
	}
	return lines
}

// hang is the column a part's text starts at, where its row's later lines hang
// (paint).
func (v *Term) hang(n *outline.Node) int {
	s, _ := sign(n)
	at := margin + 2*v.depth(n) + 2 + tty.Width(s)
	if n.Kind == "row" {
		at += column(v.up[n].Kids) + 2
	}
	return at
}

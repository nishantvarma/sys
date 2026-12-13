// do is a middle press at cell x, y of p: it hands a text's word or selection,
// or a row's address, to the shell at its prompt (handon).
func (v *window) do(p *pane, x, y int) {
	text := ""
	if p.isText() {
		text = p.clicked(x, y)
	} else if id := p.v.At(x, y); y > 0 && outline.Placed(id) {
		text = id
	}
	if v.frame {
		v.s.handon(text, v.s.dir)
	} else {
		plumb(text, "-a")
	}
}

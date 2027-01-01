// rename has the shape of a list say another name for one that it has.
func (l *Line) rename(was, is string) {
	by := l.shaped()
	p, err := readShape(by.Shape)
	if err != nil {
		return // it has none
	}
	for _, w := range p.words() {
		if w.Word == was {
			w.Word = is
			by.Shape = p.String()
		}
	}
}

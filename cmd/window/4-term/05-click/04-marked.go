// marked is what a left press on cell at of terminal t marks, by its name
// (tty.Clicks): a double click the word, a triple one the line, and a first
// the cell alone, from which a drag marks more.
func marked(t *vt.Term, name string, at image.Point) []image.Point {
	switch name {
	case tty.KDouble:
		return wordAt(t, at)
	case tty.KTriple:
		return lineAt(t, at)
	}
	return []image.Point{at}
}

// lit is where the word stands, its first cell and its last, while cur is what
// the word made it, and else none. So c alone knows what a word names. A cell
// that is gone since, its rows cleared or the terminal cut narrower, holds no
// word, and one written over holds another.
func (w *selected) lit(cur string) []image.Point {
	t, at := w.p.term, w.at
	at.Y -= t.Kept()
	cols, rows := t.Size()
	if w.cur == "" || w.cur != cur || at.X >= cols || at.Y >= rows {
		return nil
	}
	cells := wordAt(t, at)
	if marks(t, cells) != w.word {
		return nil
	}
	return cells
}

// toLast is ctrl-end, the text's end: on its last rune in normal, past it
// in insert. G is the last line's start, as vi's is.
func (e *editor) toLast() { e.toLine(lineEnd(e.b, pos{e.b.last(), 0})) }

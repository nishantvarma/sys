// plain brings drew up to the text. A line keeps its node while its row
// stands, where it was or shifted by the lines put in or taken out above it.
// So a key makes only the lines it changes, however long the text, and a
// stream says only those (outline.Stand).
func (e *editor) plain() {
	was, more := e.drew, e.b.rows()-len(e.drew)
	e.drew = make([]drawn, e.b.rows())
	for i := range e.drew {
		row := e.b.line(i)
		switch {
		case i < len(was) && was[i].of(row):
			e.drew[i] = was[i]
		case i >= more && was[i-more].of(row):
			e.drew[i] = was[i-more]
		default:
			e.drew[i] = drawn{row, &outline.Node{Kind: "line",
				Text: string(row)}}
		}
	}
}

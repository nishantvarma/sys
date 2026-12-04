// app is one program as the window holds it: what it drew last, a
// prompt it asked, and how it is laid out. What is no text, fm's folder,
// sys/view lays out, as on the terminal, moving the cursor
// itself and handing the program the rest; a text, ed's, is drawn here,
// a line a row (source).
type app struct {
	out    *json.Encoder
	tree   *outline.Node
	status string
	state  []string
	// acting: sent a key it has not drawn since, so that what writes on
	// its console meanwhile is what it runs (handle)
	acting bool

	asking         bool
	prompt, answer string
	at             int // the caret in the answer, a rune's index

	v         *view.Term
	rows      []*outline.Node // a text's lines
	cur       int             // the line a text's cursor is in
	clicked   string
	clickedAt time.Time
}

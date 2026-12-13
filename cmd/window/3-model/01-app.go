// app is one program as the window holds it: what it drew last, how that is
// laid out, and the prompt on its last row, asking a line (ask) or, with one,
// a key, whichever the program hears next (key). lib/view lays out what is no
// text, such as fm's folder, and moves the cursor itself; a text, ed's, is
// drawn here (source).
type app struct {
	out    *json.Encoder
	tree   *outline.Node
	status string
	state  []string
	// acting: sent a key it has not drawn or asked since, so what writes
	// on its console meanwhile is what the key ran (printed)
	acting bool

	asking, one    bool
	prompt, answer string
	at             int // the caret in the answer, a rune's index
	told           func(text string, ok bool)

	v    *view.Term
	rows []*outline.Node // a text's lines
	cur  int             // the line a text's cursor is in
}

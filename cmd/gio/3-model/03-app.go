// app is one program as the window holds it: what it drew last, how that is
// laid out, and the prompt it asks, or that its view asks (pressed). sys/view
// lays out what is no text, such as fm's folder, and moves the cursor itself;
// a text, ed's, is drawn here (source).
type app struct {
	out    *json.Encoder
	tree   *outline.Node
	status string
	state  []string
	// acting: sent a key it has not drawn since, so what writes on its
	// console meanwhile is what the key ran (handle)
	acting bool

	asking         bool
	asks           string // the key whose line the view asks, if it does
	prompt, answer string
	at             int // the caret in the answer, a rune's index

	v         *view.Term
	rows      []*outline.Node // a text's lines
	cur       int             // the line a text's cursor is in
	clicked   string
	clickedAt time.Time
}

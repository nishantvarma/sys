// Term is the view, on a terminal, or, with none, w by h for a host that
// draws it itself (In, Lines).
type Term struct {
	t      *tty.Term
	home   string        // the folder the top line says as ~
	last   *outline.Node // the tree drawn last
	cur    string        // the row a move went to, till a Draw reaches it
	moved  []string      // the rows the view's own moves went through
	status string
	state  []string
	w, h   int
	pat    string // what / searched for, which n and N find again
	drew   []line // the lines drawn last, all but the bottom one
	asked  bool   // a key is asked for, and the next answers (AskKey)
	// folded and whole are by part id; leaves are set for leavesW;
	// up is the part each part is under
	folded  map[string]bool
	whole   map[string]bool
	leaves  map[*outline.Node][]line
	leavesW int
	up      map[*outline.Node]*outline.Node
	// the left presses, the row of the last, or of a drag since, and what
	// a double click there says (mouse)
	clicks tty.Clicks
	row    int
	open   outline.Key
}

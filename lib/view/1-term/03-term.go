// Term is the view, on the whole terminal or on a region of it.
type Term struct {
	t      *tty.Term
	home   string        // the folder the top line says as ~
	last   *outline.Node // the tree drawn last
	cur    string        // the row a move went to, till a Draw reaches it
	moved  []string      // the rows the view's own moves went through
	status string
	state  []string
	region bool // in x, y, w, h, not the whole terminal
	x, y   int
	w, h   int
	top    int    // a picture's first line shown
	pat    string // what / searched for, which n and N find again
	drew   []line // the lines drawn last, all but the bottom one
	// folded and whole are by part id; leaves are set for leavesW;
	// up is the part each part is under
	folded  map[string]bool
	whole   map[string]bool
	leaves  map[*outline.Node][]line
	leavesW int
	up      map[*outline.Node]*outline.Node
	// the last left press, for a second soon after on its cell (mouse)
	press  time.Time
	px, py int
}

// made is the tree a lens made last, and the thing it made it of. While the
// lens, the path, the note and its text stay the same, a typed lens's tree is
// the same, and a draw reads nothing again. at is when it was made, for stale.
type made struct {
	lens    int
	of      thing
	tree    *outline.Node
	word    string
	follows []string
	at      time.Time
}

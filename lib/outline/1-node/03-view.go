// View draws a tree and a line of status, and hands back what the person
// does: each key, and a line typed at a prompt. When Key or Ask returns
// false, the view is gone, or the line was cancelled. The status line
// holds the program's word, what just happened or what it asks, and its
// state, a few short words about itself ([2], cut:3); the view adds its
// own, its layout and where the cursor is. A program may draw the tree it
// drew last again only when it changes nothing in it but its cursor, which
// a Stream says alone, as Cursor and Place take it.
type View interface {
	Draw(n *Node, status string, state []string)
	Key() (Key, bool)
	Ask(prompt, def string) (string, bool) // def: the line it starts from
	Size() (w, h int)
	Copy(text string) error
}

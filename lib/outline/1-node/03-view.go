// View draws a tree and a line of status, and hands back what the person
// does: each key, and a line typed at a prompt. When Key or Ask returns
// false, the view is gone, or the line was cancelled. AskKey prompts for one
// key, the next that Key hands back, though it be the view's own (Sure). The
// status line holds the program's word, what just happened or what it asks,
// and its state, a few short words about itself ([2], cut:3); the view adds
// its own, its layout and where the cursor is. A program may draw the tree it
// drew last again only when it changes nothing in it but its cursor, which
// a Stream says alone, as Cursor and Place take it. Of a text drawn again it
// says the lines that changed, as Stand and Keep take them, so a line that
// changes is a new node.
type View interface {
	Draw(n *Node, status string, state []string)
	Key() (Key, bool)
	Ask(prompt, def string) (string, bool) // def: the line it starts from
	AskKey(prompt string)
	Size() (w, h int)
	Copy(text string) error
}

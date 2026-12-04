// lensing is the lens's own state: the window's files it follows, cur and
// what ed holds unsaved, its name and its text; the lens shown, of lenses,
// the one shown before it, -1 for none, and whether it is fixed, a tab of
// the frame's lens view, whose Tab turns the frame's tabs; the address it
// is on, cur as it last read it, and the row a move put its cursor on,
// which may name no place; whether its pane has the eye, so that it may
// say a move of its own to cur, in a note and not a folder, a word to say once in place of the lens's
// own, and the frame's slot it runs in, if any, where q is fm's; the tree
// it made last, and what it drew last, so that it makes and draws only
// what changed.
type lensing struct {
	curf, unsavedf, textf string
	lens, last            int
	fixed                 bool
	at, said, row         string
	on                    bool
	msg                   string
	slot                  string
	framed                bool
	made                  made
	drew                  string
}

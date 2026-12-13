// behind keeps the view's own moves that a draw is behind. A program down a
// pipe draws each move as it hears it, so a draw on a row the moves went
// through, but not the last, was made before it heard the rest: the cursor
// stays where they went. Any other draw is the program's, c's row.
func (v *Term) behind(c *outline.Node) {
	at := ""
	if c != nil {
		at = v.rowOf(c).ID
	}
	if i := slices.Index(v.moved, at); i >= 0 && i < len(v.moved)-1 {
		v.moved = v.moved[i+1:]
		return
	}
	v.cur, v.moved = "", nil
}

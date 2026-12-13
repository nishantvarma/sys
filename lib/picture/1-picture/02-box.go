// box is a part, drawn at x, y, w by h cells. A box no box holds is a
// lane, a band across the picture with its label in the column at its
// left.
type box struct {
	label, note string
	at          string // its item's address, path:line
	kids        []*box
	lines       []string // the note, wrapped as it is drawn
	x, y, w, h  int
}

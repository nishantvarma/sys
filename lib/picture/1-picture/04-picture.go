// Picture is a note drawn: its title and lead, its lanes from the top,
// the messages between their boxes, and its size in cells. left is the
// column the lanes' boxes start at, right of their labels.
type Picture struct {
	Title, Lead string
	lanes       []*box
	arrows      []*arrow
	left, w, h  int
}

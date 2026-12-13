// chart is the boxes and the arrows as written, and then the ranks they stand
// in. It runs down the page, or to the right.
type chart struct {
	right  bool
	boxes  []*box
	arrows []*arrow
	ranks  [][]*box
}

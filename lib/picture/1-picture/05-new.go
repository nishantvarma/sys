// New is the picture a note's items make (read), laid out, with its
// messages routed, what they say placed clear of the rest (say), and room
// made for it (fit). An error in an item starts with its path and line.
func New(items []*outline.Node) (*Picture, error) {
	f, err := read(items)
	if err != nil {
		return nil, err
	}
	f.lay()
	if err := f.route(); err != nil {
		return nil, err
	}
	f.say()
	f.fit()
	return f, nil
}

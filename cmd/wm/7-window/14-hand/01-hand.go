// hand is a button held on the desk, and on none of its programs.
type hand struct {
	from image.Point // where it went down
	by   image.Point // how far it is now, in letters and rows
	run  desk.Run    // the group it went down on
	// shape is how the pointer looks while the hand has it
	shape win.Shape
	// does is what a drag does to the desk, click what a press does that
	// stays where it is, and twice what the second of two does; each may
	// be nil
	does         act
	click, twice func(*window)
	slip         image.Rectangle // where it is a click still
	moved        bool            // it is a drag
	was          *desk.Spot      // the desk, as it took an edge (tag)
	// lifts is a group that it carries, which is drawn off its place by so
	// many pixels as the pointer is off a whole letter; and into the one
	// that takes a tab from it
	lifts, into desk.Run
	off         image.Point
}

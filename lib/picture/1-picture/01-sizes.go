// A picture is laid out in cells: a cell is a rune wide and a line high,
// so the layout that draws an SVG draws runes too. A box's border runs
// through the middle of its outer cells.
const (
	cellW = 8  // a cell's width on the page, in px: a rune of 13px mono
	cellH = 18 // a line's height, in px
	noteW = 18 // the runes a box's note wraps at
	laneW = 16 // the runes a lane's note wraps at, in the column at left
	gapW  = 2  // the cells between boxes side by side
	gapH  = 3  // the lines between lanes: room for a message's label
)

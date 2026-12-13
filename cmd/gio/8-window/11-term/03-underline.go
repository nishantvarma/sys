// underline is a line wide long, along the foot of the word whose lower left
// corner is at: one that names cur (lit), so in the colour of where you are,
// the cursor's edge's. It is thicker than a program's own.
func underline(gtx layout.Context, at image.Point, wide int) {
	const thick = 2
	fill(gtx, image.Rect(at.X, at.Y-thick, at.X+wide, at.Y),
		hex(palette.Accent))
}

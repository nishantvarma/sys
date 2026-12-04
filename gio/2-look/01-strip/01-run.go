// -- a line, as the window draws it: runs of text, a rune a column

// run is text in one look
type run struct {
	text            string
	fg, bg          string // #rrggbb; no bg is the ground's
	bold, underline bool
	beam            bool // a bar at its left, insert's cursor
}

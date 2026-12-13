// run is text in one look.
type run struct {
	text            string
	fg, bg          string // #rrggbb; an empty bg is the ground's
	bold, underline bool
	beam            bool // insert's cursor, a bar at its left
}

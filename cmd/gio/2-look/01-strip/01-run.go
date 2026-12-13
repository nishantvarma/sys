// run is text in one look.
type run struct {
	text            string
	fg, bg          string // #rrggbb; an empty bg is the ground's
	bold, underline bool
	cur             shape // the cursor's, when it is on the first rune
}

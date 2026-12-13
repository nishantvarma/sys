// Event is one thing that came to the window, and has one part set, as
// outline.Msg has.
type Event struct {
	Key   *Key
	Mouse *Mouse
	Size  *image.Point // the window's, to draw anew: first, and when lost
}

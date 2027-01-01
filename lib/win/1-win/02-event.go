// Event is one thing that came to the window, and has one part set, as
// tree.Msg has.
type Event struct {
	Key    *Key
	Mouse  *Mouse
	Size   *image.Point // the window's, first and when it changes
	Filled *Filled
	Asked  *Asked
}

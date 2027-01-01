// The windows of other programs are part of what runs for the desk's names,
// under wm -m. A tab is what a line runs, whichever way that draws, so a
// window of it lies over its terminal. One that no line started has a line
// that wm writes, whose text is its number, and its tab lacks only the
// terminal (bare).

// other is a window that came by itself, as it was told of last, and the tab
// that it is in, which is nil till it is seated. It fills that, or lies over
// it as a dialog or a splash does; and a splash whose program has no tab is
// over none.
type other struct {
	win.Filled
	of   *program
	over bool
}

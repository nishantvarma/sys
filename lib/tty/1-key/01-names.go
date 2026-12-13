// Special keys go by these names; a key that is a plain rune has Name "".
const (
	KEsc   = "ESC"
	KEnter = "ENTER"
	KTab   = "TAB"
	KBack  = "BACKSPACE"
	KInt   = "INT"
	KUp    = "UP"
	KDown  = "DOWN"
	KLeft  = "LEFT"
	KRight = "RIGHT"
	KPgUp  = "PGUP"
	KPgDn  = "PGDN"
	KHome  = "HOME"
	KEnd   = "END"
	KDel   = "DELETE"
	// A key with ctrl or shift held is its name after C- or S-, ctrl
	// first: C-S-LEFT (Held).
	KShiftUp    = "S-UP"
	KShiftDown  = "S-DOWN"
	KShiftLeft  = "S-LEFT"
	KShiftRight = "S-RIGHT"
	// KResize is the key ReadKey returns when the terminal resizes.
	KResize = "RESIZE"
	// KPaste is a bracketed paste, its text in Key.Text. It needs the
	// mode Paste.
	KPaste = "PASTE"
	// KFocus and KBlur say the pane gained or lost the eye. They need
	// the mode Focus.
	KFocus = "FOCUS"
	KBlur  = "BLUR"
	// KMouse is a button pressed, or moved while held, and KMouseUp a
	// button released, at Key.X, Key.Y. They need the mode Mouse. A
	// view names a second left press on a cell KDouble and a third
	// KTriple (Clicks), a move with the button held KDrag, and the end
	// of each KMouseUp. A first press is a click, and has no name.
	KMouse   = "MOUSE"
	KMouseUp = "MOUSEUP"
	KDouble  = "DOUBLE"
	KTriple  = "TRIPLE"
	KDrag    = "DRAG"
)

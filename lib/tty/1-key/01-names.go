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
	// KPaste is a bracketed paste, its text in Key.Text. It needs
	// Term.Paste.
	KPaste = "PASTE"
	// KFocus and KBlur say the pane gained or lost the eye. They need
	// Term.Focus.
	KFocus = "FOCUS"
	KBlur  = "BLUR"
	// KMouse is a button pressed, or moved while held, and KMouseUp a
	// button released, at Key.X, Key.Y. They need Term.Mouse. A view
	// names a move with the left button held KDrag, and that drag's end
	// KMouseUp.
	KMouse   = "MOUSE"
	KMouseUp = "MOUSEUP"
	KDrag    = "DRAG"
)

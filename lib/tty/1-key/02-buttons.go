// These are a mouse key's Button, as the terminal's SGR report gives it:
// the low bits are the button, with 32 added for a move and 64 for the
// wheel.
const (
	MLeft      = 0
	MMiddle    = 1
	MRight     = 2
	MDrag      = 32 // moving, the left button held
	MWheelUp   = 64
	MWheelDown = 65
)

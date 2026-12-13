// X's two selections, shared by every program on the display: Primary, set
// by selecting text and pasted by shift and a middle click, and Clipboard,
// set by a copy and read by a paste. A program reaches them through xclip,
// as st takes no OSC 52 unless built to and tmux drops an application's
// unless told.
const (
	Primary   = "primary"
	Clipboard = "clipboard"
)

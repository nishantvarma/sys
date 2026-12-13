// Attr is how a cell is drawn, as SGR sets it, and two marks st keeps:
// Wide on a rune two cells wide, and Wdummy on the cell it covers. st's
// third mark, for a selection, is the host's.
type Attr uint16

// Attr is how a cell is drawn, as SGR sets it, and three marks st keeps: Wrap
// on a row's last cell where its text goes on in the next row, Wide on a rune
// two cells wide, and Wdummy on the cell it covers. st's fourth mark, for a
// selection, is the host's.
type Attr uint16

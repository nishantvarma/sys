// Package char names the characters that a string shows only by an escape. It
// is imported by a dot, so that a name stands where the escape would:
// strings.Split(out, NL). A single character keeps its escape, r == '\n', for
// in Go a name is a string or a character, not both.
package char

const (
	CR   = "\r"
	CRLF = "\r\n" // a line's end, as a terminal is sent it
	NL   = "\n"
	TAB  = "\t"
)

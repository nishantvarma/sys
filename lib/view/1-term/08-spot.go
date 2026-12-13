// spot marks where node id starts on a line, up to the next spot, or, beside
// the head, a word whose key a click there is.
type spot struct {
	x       int
	id, key string
}

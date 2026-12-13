// spot marks where node id starts on a line, up to the next spot, and key is
// what a click there says of it: c on the head's path, and none on a row. A
// word beside the head is no node, and its key is the click.
type spot struct {
	x       int
	id, key string
}

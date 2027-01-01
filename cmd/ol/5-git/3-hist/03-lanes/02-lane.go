// lane is a lane of the graph: the commit it waits for, "" for none, and its
// mark in the row of the commit at hand, 0 where that row leaves it as it was.
// The zero lane is a free one.
type lane struct {
	waits string
	mark  rune
}

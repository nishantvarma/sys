// Word is a name on a tag: whose it is, what is seen of it, and from where.
type Word struct {
	*Spot
	Text string
	X    int
}

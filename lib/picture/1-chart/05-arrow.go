// arrow goes from a box to another. plain is a line with no head, and back is
// one that goes against the way the chart runs, for it closes a round.
type arrow struct {
	from, to    *box
	word        string
	plain, back bool
}

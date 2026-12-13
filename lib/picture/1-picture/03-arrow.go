// arrow is a message from one box to another. Its line runs from tail to
// head, and said is where its label goes, in cells, with anchor the end
// of the label that is there (start, middle or end).
type arrow struct {
	from, to *box
	label    string
	at       string // its item's address, path:line
	tail     [2]float64
	head     [2]float64
	said     [2]float64
	anchor   string
}

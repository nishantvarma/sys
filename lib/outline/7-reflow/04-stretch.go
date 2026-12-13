// stretch is a run of a note's lines that its reader reads as one text, of
// a part of kind kind: from line first to end, end not among them, each
// counted from 1.
type stretch struct {
	kind       string
	first, end int
}

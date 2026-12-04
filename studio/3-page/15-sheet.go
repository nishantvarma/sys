// sheet is a doc's page as it is set: its html so far, and the ids its
// nodes have taken, each with how many times, so that none is given twice.
type sheet struct {
	b   strings.Builder
	ids map[string]int
}

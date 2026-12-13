// page is the cells a chart is drawn on, by column and row: which ways a line
// leaves each, and the runes written over them.
type page struct {
	right bool // the chart runs along the columns, and not down the rows
	w, h  int
	lines map[[2]int]int
	runes map[[2]int]rune
}

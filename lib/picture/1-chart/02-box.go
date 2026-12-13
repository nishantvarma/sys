// box is a thing of the chart; or, bare of a border, what stands where an
// arrow passes a rank: the arrow's word, or with no text its line. Its place
// and its size are in cells, first along the way the chart runs, then across
// it, so one layout serves both ways.
type box struct {
	text     []string
	bare     bool
	rank     int
	at, size [2]int
	in, out  []*link
}

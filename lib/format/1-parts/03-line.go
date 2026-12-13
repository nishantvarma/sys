// line is a line of a note: its number from 1, the column its text starts
// at, and its text, "" when it is blank.
type line struct {
	n, in int
	text  string
}

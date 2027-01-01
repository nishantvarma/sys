// Edge is what the hand sizes by, a letter or a row, at the middle of the gap
// between two that a shape pours, or beside a group placed by hand, or under
// it. Op is how it parts them, | or /. Size moves it by so many letters, or
// rows, in the text that was laid.
type Edge struct {
	At   Place
	Op   string
	Size func(n int)
}

package p

// Reflow refills a paragraph, its lines
// run short,
// and keeps the lines its parts start on.
//
//	code in a doc stays, as gofmt writes it
//
// A second paragraph is the comment's own.
func Reflow() {
	// a comment in code fills short of the measure,
	// for its indent and its mark take room, and the line's limit,
	// 79, holds
	x := 1 // a comment after code is none
}

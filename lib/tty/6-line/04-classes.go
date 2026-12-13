// A rune's class, to a word: a word is a run of one class, Letter or Mark,
// and blanks lie between words.
const (
	Blank  = iota // a space, a tab or a line's break
	Letter        // a letter, a digit or _
	Mark          // any other rune
)

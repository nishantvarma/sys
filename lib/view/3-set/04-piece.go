// piece is some of a word, in its look: an address and the text around it are
// pieces of one word.
type piece struct {
	text, fg    string
	bold, under bool
	to          string
}

// sel runs from anchor to head, and the head is the cursor. Where the two meet
// it is the caret, or the one letter a key took, as w does a word of one and x
// a blank line: took tells these apart (bare).
type sel struct {
	anchor, head pos
	took         bool
}

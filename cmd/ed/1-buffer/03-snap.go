// snap is one state in history: the text and its caret. Restored alone,
// the text would leave the cursor, often a line off. The spine is the
// snap's own, but the rows are shared with other snaps, so they are
// read-only.
type snap struct {
	lines [][]rune
	caret sel
}

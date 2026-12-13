// selHere is a double click: what the bracket or the quote at the cursor holds
// (within), or else the word there. On a blank there is none, and the cursor
// stays.
func (e *editor) selHere() {
	at, ok := within(e.b, e.head())
	if !ok {
		at, ok = wordAt(e.b, e.head())
	}
	if ok {
		e.recall(at)
	}
}

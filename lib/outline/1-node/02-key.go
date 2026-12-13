// Key is what the person did. Name is a letter or a name as tty spells it.
// Node is the id of the node it was said on, as a click names one, or
// empty for the cursor's; At is the rune of that node's text the click
// fell on, counted from 1, or 0. Text is what came with it: a paste, or
// the word a click in a doc fell on.
type Key struct {
	Name string `json:"name"`
	Node string `json:"node,omitempty"`
	At   int    `json:"at,omitempty"`
	Text string `json:"text,omitempty"`
}

// Key is what the person did. Name is a letter or a name as tty spells it.
// Node is the id of the node it was said on, as a click names one, or
// empty for the cursor's; At is the rune of that node's text the click
// fell on, counted from 1, or 0. Text is what came with it: a paste, or
// the word a click in a doc fell on. A program that speaks for a person says
// the Verb in place of a key's name, copy say, and it holds whatever key has
// it: a program's table gives each act both. Text is then the first line the
// verb would ask for, and what it still lacks is asked.
type Key struct {
	Name string `json:"name,omitempty"`
	Verb string `json:"verb,omitempty"`
	Node string `json:"node,omitempty"`
	At   int    `json:"at,omitempty"`
	Text string `json:"text,omitempty"`
}

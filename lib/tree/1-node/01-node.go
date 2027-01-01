// Node is one thing to show: its kind, its text, and the nodes under it.
// ID is how its program knows it, so a key can name it. Runs are its text
// again in pieces, where a piece says more than the rest: an address, of
// kind addr, whose To is where a link points; the name a declaration
// names, of kind name; or the selection or the cursor in a line of a text.
// A view that knows no runs draws Text, and Kids holds the parts alone,
// never the runs.
type Node struct {
	ID   string   `json:"id,omitempty"`
	Kind string   `json:"kind,omitempty"`
	Text string   `json:"text,omitempty"`
	Runs []*Node  `json:"runs,omitempty"`
	To   string   `json:"to,omitempty"`
	Tags []string `json:"tags,omitempty"` // short words beside it: [2]
	Cur  bool     `json:"cur,omitempty"`
	Sel  bool     `json:"sel,omitempty"`
	Gap  bool     `json:"gap,omitempty"` // a blank line stands before it
	Kids []*Node  `json:"kids,omitempty"`
}

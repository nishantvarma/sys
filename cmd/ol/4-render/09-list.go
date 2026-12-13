// list is the reader for a list of sys's own, marks or these
// (`doc/design/state.md`): a row a line, named by the address it starts with
// where that is whole, so that a move on the row is a move there. A place said
// twice names its first row alone, for a cursor could not leave the second.
var list = reader{thing: "a list", by: "its addresses",
	read: func(r io.Reader, id string) ([]*outline.Node, error) {
		rows, had := outline.Text(r, id), map[string]bool{}
		for _, n := range rows {
			at := n.Text
			if m := hit.FindStringSubmatch(at); m != nil {
				at = m[1] // less what a search says after it
			}
			if outline.Placed(at) && !had[at] {
				n.ID, had[at] = at, true
			}
		}
		return rows, nil
	}}

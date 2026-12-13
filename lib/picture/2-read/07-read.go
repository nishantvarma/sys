// read is the picture a note's items make. The head, the first item and
// the items under it, is the title and lead (outline.Head). Each other
// item is a box (split), and the items under it are the boxes inside it;
// an item that starts with → is instead a message from the box it is
// under to the box it names, carrying its note. A message that names no
// one box is an error at its line.
func read(items []*outline.Node) (*Picture, error) {
	if len(items) == 0 {
		return nil, errors.New("nothing to draw")
	}
	title, lead := outline.Head(items)
	f := &Picture{Title: title, Lead: lead}
	named := map[string][]*box{}
	type message struct {
		from      *box
		to, label string
		at        string
	}
	var messages []message
	var walk func(n *outline.Node, up *box) *box
	walk = func(n *outline.Node, up *box) *box {
		label, note := split(n.Text)
		if to, ok := target(label); ok {
			m := message{up, to, note, n.ID}
			messages = append(messages, m)
			return nil
		}
		b := &box{label: label, note: note, at: n.ID}
		named[label] = append(named[label], b)
		for _, k := range n.Kids {
			if kb := walk(k, b); kb != nil {
				b.kids = append(b.kids, kb)
			}
		}
		return b
	}
	for _, n := range items[1:] {
		if b := walk(n, nil); b != nil {
			f.lanes = append(f.lanes, b)
		}
	}
	for _, m := range messages {
		to := named[m.to]
		why := ""
		switch {
		case m.from == nil:
			why = "under no box"
		case len(to) == 0:
			why = "no box by that name"
		case len(to) > 1:
			why = fmt.Sprintf("%d boxes by that name", len(to))
		}
		if why != "" {
			return nil, fmt.Errorf("%s: → %s: %s", m.at, m.to, why)
		}
		a := &arrow{from: m.from, to: to[0], label: m.label, at: m.at}
		f.arrows = append(f.arrows, a)
	}
	return f, nil
}

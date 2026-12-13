func read(note string, items []*outline.Node) (*frame, error) {
	if len(items) < 2 {
		return nil, fmt.Errorf("%s: a frame is a title and slots",
			note)
	}
	title, lead := outline.Head(items)
	f := &frame{title: title, lead: lead}
	named := map[string]bool{}
	var slots []*slot
	wrote := ""
	for _, n := range items[1:] {
		s, err := slotOf(n, named)
		if err != nil {
			return nil, err
		}
		if s.share > 0 && wrote != "" {
			return nil, fmt.Errorf("%s: %s: %s writes a share"+
				" already, and one slot may", n.ID, s.name,
				wrote)
		}
		if s.share > 0 {
			wrote = s.name
		}
		slots = append(slots, s)
	}
	f.slots, f.panel = layout(slots)
	return f, nil
}

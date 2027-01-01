// fill pours what a group has into its shape, or where it says none a kind's,
// in a room. A word has the name that it says. Each _ takes the next of the
// names under the group, and the last _, or else the last word, all that are
// left; but a + all but one for each _ after it. A place shows the first of
// its names that has a turn, and a + as many as fit. Where none has a group
// shows its first, and so does one that has no shape and runs something.
func (d *Desk) fill(s *Spot, turn []*Spot, room Place) (*Part, error) {
	by, own := s.Line.shaped(), s.Run.Text != ""
	for _, k := range d.kinds(s.Line) {
		if by.Shape == "" && !own {
			by = k.shaped()
		}
	}
	p, err := d.shape(by, s)
	if err != nil {
		return nil, err
	}
	words, rest := p.words(), slices.Clone(s.Kids)
	last, more := len(words)-1, 0 // the last _, and how many are to come
	for i, w := range words {
		if w.Word == "_" {
			last, more = i, more+1
			continue
		}
		k := s.kid(w.Word)
		j := slices.Index(rest, k)
		switch {
		case j >= 0:
			w.Turn = []*Spot{k}
			rest = slices.Delete(rest, j, j+1)
		case strings.HasSuffix(w.Word, "+"):
			return nil, fmt.Errorf("%s: %q is no place", by.said,
				w)
		case k != nil:
			return nil, fmt.Errorf("%s: %s stands there twice",
				by.said, w.Word)
		default:
			return nil, fmt.Errorf("%s: %s names nothing", by.said,
				w.Word)
		}
	}
	rest = slices.DeleteFunc(rest, func(k *Spot) bool {
		return own && by.Shape == "" || !k.written()
	})
	shows := false
	for i, w := range words {
		n := 0
		if w.Word == "_" {
			more--
			n = min(1, len(rest))
		}
		if w.many() {
			n = max(0, len(rest)-more)
		}
		if i == last {
			n = len(rest)
		}
		w.Turn, rest = append(w.Turn, rest[:n]...), rest[n:]
		for _, k := range w.Turn {
			if slices.Contains(turn, k) &&
				(w.many() || w.Show == nil) {
				w.Show, shows = append(w.Show, k), true
			}
		}
	}
	if !shows && s.In != nil {
		words[last].Show = s.Kids[:1]
	}
	gap := Place{W: 3, H: 1}
	if d.Flat {
		gap = Place{W: 1}
	}
	// a + may stand alone, and has its places in a row
	alone := &Part{Op: "|", Kids: []*Part{p}}
	if err := alone.place(room, gap); err != nil {
		return nil, fmt.Errorf("%s: %w", by.said, err)
	}
	return p, nil
}

// route lays each message's line between its two boxes: down when one is
// above the other, across when they stand side by side. Messages between
// the same two boxes share the room between them evenly. A box cannot
// send to one it holds or is held by: that is an error at the message.
func (f *Picture) route() error {
	type pair struct{ a, b *box }
	var pairs []pair
	along := map[pair][]*arrow{}
	for _, m := range f.arrows {
		p := pair{m.from, m.to}
		if _, ok := along[pair{m.to, m.from}]; ok {
			p = pair{m.to, m.from}
		}
		if _, ok := along[p]; !ok {
			pairs = append(pairs, p)
		}
		along[p] = append(along[p], m)
	}
	for _, p := range pairs {
		a, b, ms := p.a, p.b, along[p]
		switch {
		case a.y+a.h <= b.y || b.y+b.h <= a.y:
			down(a, b, ms)
		case a.x+a.w <= b.x || b.x+b.w <= a.x:
			across(a, b, ms)
		default:
			return fmt.Errorf("%s: → %s: one box holds the other",
				ms[0].at, ms[0].to.label)
		}
	}
	return nil
}

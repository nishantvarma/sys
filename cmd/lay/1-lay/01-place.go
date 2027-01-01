// place writes on the line of each group its place, or - where it has none.
func place(s *desk.Spot) {
	for _, k := range s.Kids {
		if k.Shows() {
			k.Line.At = &k.At
		} else {
			k.Line.Mark = "-"
		}
	}
}

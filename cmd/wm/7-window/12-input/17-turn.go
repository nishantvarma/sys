// turn is a key that gives the eye to a tab beside the one that has it, by
// places on, round its group: of those with a line, run yet or not, and those
// of the kind's that have run, for its signs are names too. It is o %] and
// o %[, which find only what has run (`sh/running`).
func turn(by int) func(*window) {
	return func(v *window) {
		on := v.s.screen.For(v.s.eye.run)
		if on.In == nil || on.In.In == nil {
			return
		}
		var tabs []*desk.Spot
		for _, k := range on.In.Kids {
			if k.Kids == nil && (v.s.program(k.Run) != nil ||
				slices.Contains(on.In.Line.Kids, k.Line)) {
				tabs = append(tabs, k)
			}
		}
		if i := slices.Index(tabs, on); i >= 0 && len(tabs) > 1 {
			to := tabs[(i+by+len(tabs))%len(tabs)]
			v.s.word("go", "", to.Run)
		}
	}
}

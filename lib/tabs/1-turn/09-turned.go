// turned is what a word that says no tab asks of the slot it is said in, by
// the tab shown there.
func (s Slot) turned(do Do, word string) (Act, error) {
	n := len(s.Tabs)
	switch {
	case n == 0:
		return Act{}, nil
	case s.Hidden:
		return s.on(Go, s.Shown)
	case n == 1 && do != Close:
		return Act{}, nil // nothing to turn to, or to part
	case do != Go:
		return s.on(do, s.Shown)
	case word == "last" && s.Last >= 0 && s.Last < n && s.Last != s.Shown:
		return s.on(Go, s.Last)
	case word == "prev":
		return s.on(Go, (s.Shown+n-1)%n)
	}
	return s.on(Go, (s.Shown+1)%n)
}

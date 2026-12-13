// on is do to the tab at i of s, counted from 0, if it has one there. A slot's
// only tab is not closed, for it is the slot.
func (s Slot) on(do Do, i int) (Act, error) {
	switch n := len(s.Tabs); {
	case i < 0 || i >= n:
		return Act{}, fmt.Errorf("no tab %d of %s: it has %d", i+1,
			s.Name, n)
	case do == Close && n == 1:
		return Act{}, fmt.Errorf("%s keeps its last tab: "+
			"it is the slot", s.Name)
	}
	return Act{Do: do, Slot: s.Name, Tabs: []int{i}}, nil
}

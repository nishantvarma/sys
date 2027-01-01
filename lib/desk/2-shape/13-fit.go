// fit shares n among the open parts of p (divide). A + is in all as often as
// it has names to show, or as fit.
func (p *Part) fit(n, gap int) (all []*Part, ends []int, err error) {
	most, open := 1, p.open()
	for _, k := range open {
		most = max(most, len(k.Show))
	}
	for ; most > 0; most-- {
		all = nil
		for _, k := range open {
			for range max(1, min(most, len(k.Show))) {
				all = append(all, k)
			}
		}
		ends, err = divide(n, gap, p.Op, all)
		if err == nil {
			break
		}
	}
	return all, ends, err
}

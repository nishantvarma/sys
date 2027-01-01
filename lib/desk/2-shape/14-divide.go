// divide shares n among parts, less the gap between each two, and says where
// each ends. They share by their pulls; but one that would so get less than
// its least has that, and the others share what is left. Where nothing pulls,
// or the leasts do not fit, each pulls by its least. One that is there again,
// for a +, has its least by its own share, or there is no room for it.
func divide(n, gap int, op string, parts []*Part) (ends []int, err error) {
	least := func(p *Part) int { return max(p.Least, p.floor(op)) }
	left := n - gap*(len(parts)-1)
	pulls, leasts, floors, again := 0, 0, 0, map[*Part]int{}
	for _, p := range parts {
		pulls += p.Pull
		leasts += least(p)
		floors += p.floor(op)
		again[p]++
	}
	switch {
	case floors > left, leasts > left && len(again) < len(parts):
		return nil, errRoom
	case leasts > left, leasts > 0 && pulls == 0:
		var as []*Part
		for _, p := range parts {
			by := *p
			by.Pull, by.Least = p.Least, 1
			as = append(as, &by)
		}
		return divide(n, gap, op, as)
	}
	held := make([]int, len(parts)) // the least, of one that has just that
	for i := 0; i < len(parts); i++ {
		p, m := parts[i], least(parts[i])
		if held[i] == 0 && left*p.Pull < m*pulls &&
			(again[p] == 1 || p.Pull == 0) {
			held[i], left, pulls = m, left-m, pulls-p.Pull
			i = -1 // there is less for the others now
		}
	}
	from, at, pulled := 0, 0, 0
	for i, p := range parts {
		if at += held[i]; held[i] == 0 {
			pulled += p.Pull
		}
		end := at + left*pulled/pulls
		if end-from < least(p) {
			return nil, errRoom
		}
		at += gap
		ends, from = append(ends, end), end+gap
	}
	return ends, nil
}

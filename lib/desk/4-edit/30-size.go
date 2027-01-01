// size moves the edge after open part i of p by n. Of the two that meet there,
// one with a size gets its new one; and where two or more pull, each pulls by
// what it has now, and one that is not open keeps its share of that. But
// beside a + each has a size then, for what is left is the +'s.
func (p *Part) size(i, n int) {
	kids, has := p.open(), []int(nil)
	pulling, pulls, all := 0, 0, 0
	for _, k := range kids {
		_, now := k.At.along(p.Op)
		has = append(has, *now)
		if k.Pull > 0 {
			pulling, pulls, all = pulling+1, pulls+k.Pull, all+*now
		}
	}
	if slices.ContainsFunc(kids, (*Part).many) {
		pulling = 0
	}
	for _, k := range p.Kids {
		if pulling > 1 && k.Pull > 0 && !slices.Contains(kids, k) {
			k.Mark = "*" + strconv.Itoa(max(1, k.Pull*all/pulls))
		}
	}
	n = max(kids[i].floor(p.Op)-has[i],
		min(n, has[i+1]-kids[i+1].floor(p.Op)))
	has[i], has[i+1] = has[i]+n, has[i+1]-n
	for j, k := range kids {
		switch {
		case k.many():
		case pulling == 0, k.Pull == 0 && (j == i || j == i+1):
			k.Mark = ":" + strconv.Itoa(has[j])
		case k.Pull > 0 && pulling > 1:
			k.Mark = "*" + strconv.Itoa(has[j])
		}
	}
}

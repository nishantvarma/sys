// within is what the bracket or the quote at p and its match hold, without the
// two, and none where they hold nothing. Over lines it is whole lines where a
// { ends its own and the } starts its own (inward). The head is the end by p,
// so the cursor stays in sight.
func within(b *buffer, p pos) (sel, bool) {
	q := match(b, p)
	if q == p {
		return sel{}, false
	}
	a, z := order(p, q)
	a, z = inward(b, a, fwd), inward(b, z, back)
	if z.less(a) {
		return sel{}, false
	}
	if p.less(q) {
		a, z = z, a
	}
	return taken(a, z), true
}

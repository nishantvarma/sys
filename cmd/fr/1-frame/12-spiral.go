// spiral is slots as one: a lone slot itself, else a split where the first has
// the golden part, and the rest spiral the other way in what remains. Across,
// the first goes at the right, so a side bar stands at the left.
func spiral(slots []*slot, across bool) *slot {
	first := slots[0]
	if len(slots) == 1 {
		return first
	}
	rest := spiral(slots[1:], !across)
	shared(first, rest)
	if across {
		return &slot{kids: []*slot{rest, first}}
	}
	return &slot{kids: []*slot{first, rest}}
}

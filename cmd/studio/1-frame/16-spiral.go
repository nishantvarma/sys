// spiral gives the first slot the golden part, and the rest spiral the
// other way in what remains. Across, the first goes at the right, so a
// side bar stands at the left.
func spiral(slots []*slot, across bool) []*slot {
	first, rest := slots[0], slots[1:]
	other := rest[0]
	if len(rest) > 1 {
		other = &slot{kids: spiral(rest, !across)}
	}
	shared(first, other)
	if across {
		return []*slot{other, first}
	}
	return []*slot{first, other}
}

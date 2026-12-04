// spiral is slots laid out across, when across, else down: the first takes
// the golden part, at the right or at the top, and the rest go on the
// other way in what remains, at the left or at the bottom, so that a side
// bar, fm's, stands at the left; a share written in the frame is kept
// (shared).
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

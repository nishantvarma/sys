// leaves are the frame's slots that hold a pane, as the frame reads
func leaves(slots []slot) []slot {
	var out []slot
	for _, s := range slots {
		if len(s.Kids) == 0 {
			out = append(out, s)
		}
		out = append(out, leaves(s.Kids)...)
	}
	return out
}

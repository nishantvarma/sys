// leaves are the slots at any depth that hold a pane, in reading order.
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
